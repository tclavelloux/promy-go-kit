package echoauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"firebase.google.com/go/v4/auth"
	"github.com/ankorstore/yokai/config"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeVerifier struct {
	token *auth.Token
	err   error
	got   string
}

func (f *fakeVerifier) VerifyIDToken(_ context.Context, idToken string) (*auth.Token, error) {
	f.got = idToken

	return f.token, f.err
}

func newCtx(header string) echo.Context {
	req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}

	return echo.New().NewContext(req, httptest.NewRecorder())
}

func serviceAccountBase64(t *testing.T) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: mustPKCS8(t, key)})

	raw, err := json.Marshal(map[string]string{ //nolint:gosec // throwaway test key
		"type":           "service_account",
		"project_id":     "test-project",
		"private_key_id": "kid",
		"private_key":    string(pemKey),
		"client_email":   "sa@test-project.iam.gserviceaccount.com",
		"client_id":      "1",
		"token_uri":      "https://oauth2.googleapis.com/token",
	})
	require.NoError(t, err)

	return base64.StdEncoding.EncodeToString(raw)
}

func mustPKCS8(t *testing.T, key *rsa.PrivateKey) []byte {
	t.Helper()

	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	return der
}

func TestNewFirebaseAuthenticatorFromEnv_UnconfiguredReturnsNoopInDevAndTest(t *testing.T) {
	for _, env := range []string{config.AppEnvDev, config.AppEnvTest} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
			t.Setenv("APP_ENV", env)

			a, err := NewFirebaseAuthenticatorFromEnv()
			require.NoError(t, err)
			assert.IsType(t, &NoopAuthenticator{}, a)

			identity, err := a.Authenticate(newCtx(""))
			require.NoError(t, err)
			assert.Nil(t, identity)
		})
	}
}

func TestNewFirebaseAuthenticatorFromEnv_EmptyErrorsOutsideDevAndTest(t *testing.T) {
	for _, env := range []string{"prod", ""} {
		t.Run("APP_ENV="+env, func(t *testing.T) {
			t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", "")
			t.Setenv("APP_ENV", env)

			a, err := NewFirebaseAuthenticatorFromEnv()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "FIREBASE_SERVICE_ACCOUNT_JSON")
			assert.Nil(t, a)
		})
	}
}

func TestNewFirebaseAuthenticatorFromEnv_ConfiguredBuildsFirebase(t *testing.T) {
	t.Setenv("FIREBASE_SERVICE_ACCOUNT_JSON", serviceAccountBase64(t))
	t.Setenv("APP_ENV", "prod")

	a, err := NewFirebaseAuthenticatorFromEnv()

	require.NoError(t, err)
	assert.IsType(t, &FirebaseAuthenticator{}, a)
}

func TestNewFirebaseAuthenticator(t *testing.T) {
	t.Run("empty errors", func(t *testing.T) {
		a, err := NewFirebaseAuthenticator(context.Background(), "")

		require.Error(t, err)
		assert.Nil(t, a)
	})

	t.Run("invalid base64 errors", func(t *testing.T) {
		a, err := NewFirebaseAuthenticator(context.Background(), "not-valid-base64!!!")

		require.Error(t, err)
		assert.Nil(t, a)
	})

	t.Run("invalid json errors", func(t *testing.T) {
		a, err := NewFirebaseAuthenticator(context.Background(), base64.StdEncoding.EncodeToString([]byte("{not json")))

		require.Error(t, err)
		assert.Nil(t, a)
	})

	t.Run("valid credentials", func(t *testing.T) {
		a, err := NewFirebaseAuthenticator(context.Background(), serviceAccountBase64(t))

		require.NoError(t, err)
		assert.IsType(t, &FirebaseAuthenticator{}, a)
	})
}

func TestFirebaseAuthenticator_Authenticate_MissingHeader(t *testing.T) {
	a := &FirebaseAuthenticator{}

	identity, err := a.Authenticate(newCtx(""))

	assert.Nil(t, identity)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Equal(t, "missing authorization header", httpErr.Message)
}

func TestFirebaseAuthenticator_Authenticate_MalformedHeader(t *testing.T) {
	for name, header := range map[string]string{
		"wrong scheme": "NotBearer x",
		"single part":  "Bearer",
		"extra part":   "Bearer a b",
	} {
		t.Run(name, func(t *testing.T) {
			identity, err := (&FirebaseAuthenticator{}).Authenticate(newCtx(header))

			assert.Nil(t, identity)
			var httpErr *echo.HTTPError
			require.ErrorAs(t, err, &httpErr)
			assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
			assert.Equal(t, "invalid authorization header format", httpErr.Message)
		})
	}
}

func TestFirebaseAuthenticator_Authenticate_InvalidToken(t *testing.T) {
	cause := errors.New("token expired")
	a := &FirebaseAuthenticator{verifier: &fakeVerifier{err: cause}}

	identity, err := a.Authenticate(newCtx("Bearer tok"))

	assert.Nil(t, identity)
	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Equal(t, "invalid or expired token", httpErr.Message)
	assert.ErrorIs(t, httpErr.Unwrap(), cause)
}

func TestFirebaseAuthenticator_Authenticate_Success(t *testing.T) {
	v := &fakeVerifier{token: &auth.Token{UID: "u1", Claims: map[string]any{"email": "u1@example.com"}}}
	a := &FirebaseAuthenticator{verifier: v}

	identity, err := a.Authenticate(newCtx("Bearer tok"))

	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, "tok", v.got)
	assert.Equal(t, "u1", identity.UID)
	assert.Equal(t, "u1@example.com", identity.Email)
	assert.Equal(t, MethodFirebase, identity.Method)
}

func TestFirebaseAuthenticator_Authenticate_NoEmailClaim(t *testing.T) {
	a := &FirebaseAuthenticator{verifier: &fakeVerifier{token: &auth.Token{UID: "u1", Claims: map[string]any{"email": 42}}}}

	identity, err := a.Authenticate(newCtx("Bearer tok"))

	require.NoError(t, err)
	assert.Empty(t, identity.Email)
}
