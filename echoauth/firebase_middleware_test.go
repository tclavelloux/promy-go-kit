package echoauth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"firebase.google.com/go/v4/auth"
	"github.com/ankorstore/yokai/config"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRequestCtx(headers map[string]string) echo.Context {
	req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return echo.New().NewContext(req, httptest.NewRecorder())
}

func serve(m *AuthMiddleware, c echo.Context) (called bool, err error) {
	err = m.Handle()(func(echo.Context) error {
		called = true

		return nil
	})(c)

	return called, err
}

func assertUnauthorized(t *testing.T, err error, message string) {
	t.Helper()

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Equal(t, message, httpErr.Message)
}

func validFirebase() *FirebaseAuthenticator {
	return &FirebaseAuthenticator{verifier: &fakeVerifier{token: &auth.Token{UID: "u1", Claims: map[string]any{}}}}
}

func TestOptionalMiddleware_FirebaseWithoutHeaderPassesThrough(t *testing.T) {
	c := newRequestCtx(nil)

	called, err := serve(NewOptionalAuthMiddleware(validFirebase()), c)

	require.NoError(t, err)
	assert.True(t, called)
	assert.Nil(t, c.Get(ContextKeyUID))
}

func TestChain_APIKeyOnlyAuthenticatesInEitherOrder(t *testing.T) {
	apiKey := NewAPIKeyAuthenticator("secret")

	for name, chain := range map[string]Authenticator{
		"firebase then api key": NewChainAuthenticator(validFirebase(), apiKey),
		"api key then firebase": NewChainAuthenticator(apiKey, validFirebase()),
	} {
		t.Run(name, func(t *testing.T) {
			c := newRequestCtx(map[string]string{APIKeyHeader: "secret"})

			called, err := serve(NewAuthMiddleware(chain), c)

			require.NoError(t, err)
			assert.True(t, called)
			assert.Equal(t, MethodAPIKey, c.Get(ContextKeyAuthMethod))
		})
	}
}

func TestStrictFirebaseMiddleware_MissingHeaderIs401(t *testing.T) {
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", serviceAccountBase64(t))

	m, err := NewFirebaseAuthMiddleware()
	require.NoError(t, err)

	called, err := serve(m.AuthMiddleware, newRequestCtx(nil))

	assert.False(t, called)
	assertUnauthorized(t, err, MessageMissingAuthorization)
}

func TestStrictFirebaseMiddleware_UnconfiguredDevIs401(t *testing.T) {
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
	t.Setenv("APP_ENV", config.AppEnvDev)

	m, err := NewFirebaseAuthMiddleware()
	require.NoError(t, err)

	called, err := serve(m.AuthMiddleware, newRequestCtx(map[string]string{"Authorization": "Bearer tok"}))

	assert.False(t, called)
	assertUnauthorized(t, err, MessageMissingAuthorization)
}

func TestDualMiddleware_NoCredentialIs401MissingHeader(t *testing.T) {
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", serviceAccountBase64(t))
	t.Setenv("API_KEY", "secret")

	m, err := NewDualAuthMiddleware()
	require.NoError(t, err)

	called, err := serve(m.AuthMiddleware, newRequestCtx(nil))

	assert.False(t, called)
	assertUnauthorized(t, err, MessageMissingAuthorization)
}

func TestDualMiddlewareWith_NoCredentialIs401AuthenticationRequired(t *testing.T) {
	m := NewDualAuthMiddlewareWith(NewAPIKeyAuthenticator("secret"), validFirebase())

	called, err := serve(m.AuthMiddleware, newRequestCtx(nil))

	assert.False(t, called)
	assertUnauthorized(t, err, "authentication required")
}

func TestRequireCredentials(t *testing.T) {
	t.Run("declined request is 401 with the message", func(t *testing.T) {
		identity, err := RequireCredentials(NewNoopAuthenticator(), "nope").Authenticate(newRequestCtx(nil))

		assert.Nil(t, identity)
		assertUnauthorized(t, err, "nope")
	})

	t.Run("identity passes", func(t *testing.T) {
		identity, err := RequireCredentials(validFirebase(), "nope").Authenticate(newRequestCtx(map[string]string{"Authorization": "Bearer tok"}))

		require.NoError(t, err)
		assert.Equal(t, "u1", identity.UID)
	})

	t.Run("error propagates", func(t *testing.T) {
		_, err := RequireCredentials(&FirebaseAuthenticator{}, "nope").Authenticate(newRequestCtx(map[string]string{"Authorization": "Basic x"}))

		assertUnauthorized(t, err, "invalid authorization header format")
	})
}
