package echoauth_test

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

func run(t *testing.T, m *echoauth.AuthMiddleware, c echo.Context) (called bool, err error) {
	t.Helper()

	err = m.Handle()(func(echo.Context) error {
		called = true

		return nil
	})(c)

	return called, err
}

func TestAuthMiddleware_SkipsHealthz(t *testing.T) {
	for name, m := range map[string]*echoauth.AuthMiddleware{
		"strict":   echoauth.NewAuthMiddleware(stubAuthenticator{err: echo.NewHTTPError(http.StatusUnauthorized)}),
		"optional": echoauth.NewOptionalAuthMiddleware(stubAuthenticator{err: echo.NewHTTPError(http.StatusUnauthorized)}),
	} {
		t.Run(name, func(t *testing.T) {
			called, err := run(t, m, newContext("/healthz"))

			require.NoError(t, err)
			assert.True(t, called, "next should be called for /healthz regardless of the authenticator")
		})
	}
}

func TestAuthMiddleware_PropagatesAuthenticatorError(t *testing.T) {
	for name, m := range map[string]*echoauth.AuthMiddleware{
		"strict":   echoauth.NewAuthMiddleware(stubAuthenticator{err: echo.NewHTTPError(http.StatusUnauthorized, "nope")}),
		"optional": echoauth.NewOptionalAuthMiddleware(stubAuthenticator{err: echo.NewHTTPError(http.StatusUnauthorized, "nope")}),
	} {
		t.Run(name, func(t *testing.T) {
			called, err := run(t, m, newContext("/api/x"))

			require.Error(t, err)
			assert.False(t, called, "next must not run when the authenticator errors")
		})
	}
}

// A nil identity must 401 on the strict middleware: unconfigured Firebase or an
// all-declining chain must never pass a request through.
func TestAuthMiddleware_Strict_NilIdentityIs401(t *testing.T) {
	m := echoauth.NewAuthMiddleware(stubAuthenticator{})

	called, err := run(t, m, newContext("/api/x"))

	require.Error(t, err)
	assert.False(t, called, "next must not run when no identity is resolved")

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Equal(t, "authentication required", httpErr.Message)
}

func TestAuthMiddleware_Optional_NilIdentityLeavesContextUnset(t *testing.T) {
	m := echoauth.NewOptionalAuthMiddleware(stubAuthenticator{})
	c := newContext("/api/x")

	called, err := run(t, m, c)

	require.NoError(t, err)
	assert.True(t, called)
	assert.Nil(t, c.Get(echoauth.ContextKeyUID))
	assert.Nil(t, c.Get(echoauth.ContextKeyEmail))
	assert.Nil(t, c.Get(echoauth.ContextKeyAuthMethod))
}

func TestAuthMiddleware_SetsIdentity(t *testing.T) {
	for name, m := range map[string]*echoauth.AuthMiddleware{
		"strict":   echoauth.NewAuthMiddleware(stubAuthenticator{identity: &echoauth.Identity{UID: "u1", Email: "u1@example.com", Method: echoauth.MethodFirebase}}),
		"optional": echoauth.NewOptionalAuthMiddleware(stubAuthenticator{identity: &echoauth.Identity{UID: "u1", Email: "u1@example.com", Method: echoauth.MethodFirebase}}),
	} {
		t.Run(name, func(t *testing.T) {
			c := newContext("/api/x")

			called, err := run(t, m, c)

			require.NoError(t, err)
			assert.True(t, called)
			assert.Equal(t, "u1", c.Get("firebase_uid"))
			assert.Equal(t, "u1@example.com", c.Get("user_email"))
			assert.Equal(t, "firebase", c.Get("auth_method"))
		})
	}
}

func TestAuthMiddleware_IdentityWithoutEmailLeavesEmailUnset(t *testing.T) {
	m := echoauth.NewAuthMiddleware(stubAuthenticator{identity: &echoauth.Identity{UID: "u1"}})
	c := newContext("/api/x")

	_, err := run(t, m, c)

	require.NoError(t, err)
	assert.Equal(t, "u1", c.Get("firebase_uid"))
	assert.Nil(t, c.Get("user_email"))
}

func TestDualAuthMiddlewareWith(t *testing.T) {
	apiKey := echoauth.NewAPIKeyAuthenticator("secret")
	fb := stubAuthenticator{identity: &echoauth.Identity{UID: "fb-user", Method: echoauth.MethodFirebase}}
	m := echoauth.NewDualAuthMiddlewareWith(apiKey, fb)

	t.Run("api key wins", func(t *testing.T) {
		c := newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "secret"})

		_, err := run(t, m.AuthMiddleware, c)

		require.NoError(t, err)
		assert.Equal(t, echoauth.MethodAPIKey, c.Get("auth_method"))
	})

	t.Run("wrong api key short-circuits", func(t *testing.T) {
		c := newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "wrong"})

		called, err := run(t, m.AuthMiddleware, c)

		require.Error(t, err)
		assert.False(t, called)
	})

	t.Run("no api key falls through to firebase", func(t *testing.T) {
		c := newContext("/x")

		_, err := run(t, m.AuthMiddleware, c)

		require.NoError(t, err)
		assert.Equal(t, "fb-user", c.Get("firebase_uid"))
		assert.Equal(t, echoauth.MethodFirebase, c.Get("auth_method"))
	})

	t.Run("all decline is 401", func(t *testing.T) {
		m := echoauth.NewDualAuthMiddlewareWith(apiKey, echoauth.NewNoopAuthenticator())

		called, err := run(t, m.AuthMiddleware, newContext("/x"))

		var httpErr *echo.HTTPError
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
		assert.False(t, called)
	})
}

func TestEnvMiddlewareConstructors(t *testing.T) {
	t.Run("firebase unconfigured in dev fails closed", func(t *testing.T) {
		t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
		t.Setenv("APP_ENV", "dev")

		m, err := echoauth.NewFirebaseAuthMiddleware()
		require.NoError(t, err)

		called, err := run(t, m.AuthMiddleware, newContext("/x"))
		require.Error(t, err)
		assert.False(t, called)
	})

	t.Run("firebase unconfigured in prod errors", func(t *testing.T) {
		t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
		t.Setenv("APP_ENV", "prod")

		_, err := echoauth.NewFirebaseAuthMiddleware()
		require.Error(t, err)
	})

	t.Run("api key", func(t *testing.T) {
		t.Setenv("API_KEY", "secret")
		t.Setenv("APP_ENV", "prod")

		m, err := echoauth.NewAPIKeyMiddleware()
		require.NoError(t, err)

		called, err := run(t, m.AuthMiddleware, newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "secret"}))
		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("api key unset in prod errors", func(t *testing.T) {
		t.Setenv("API_KEY", "")
		t.Setenv("APP_ENV", "prod")

		_, err := echoauth.NewAPIKeyMiddleware()
		require.Error(t, err)
	})

	t.Run("dual", func(t *testing.T) {
		t.Setenv("API_KEY", "secret")
		t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
		t.Setenv("APP_ENV", "test")

		m, err := echoauth.NewDualAuthMiddleware()
		require.NoError(t, err)

		called, err := run(t, m.AuthMiddleware, newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "secret"}))
		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("dual with unset api key in prod errors", func(t *testing.T) {
		t.Setenv("API_KEY", "")
		t.Setenv("APP_ENV", "prod")

		_, err := echoauth.NewDualAuthMiddleware()
		require.Error(t, err)
	})

	t.Run("dual with unset firebase in prod errors", func(t *testing.T) {
		t.Setenv("API_KEY", "secret")
		t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
		t.Setenv("APP_ENV", "prod")

		_, err := echoauth.NewDualAuthMiddleware()
		require.Error(t, err)
	})
}
