package echoauth_test

import (
	"net/http"
	"testing"

	"github.com/ankorstore/yokai/config"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

func TestNewAPIKeyAuthenticatorFromEnv_EmptyKeyErrorsOutsideDevAndTest(t *testing.T) {
	for _, env := range []string{"prod", ""} {
		t.Run("APP_ENV="+env, func(t *testing.T) {
			t.Setenv("API_KEY", "")
			t.Setenv("APP_ENV", env)

			_, err := echoauth.NewAPIKeyAuthenticatorFromEnv()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "API_KEY must be set outside dev/test environments")
		})
	}
}

func TestNewAPIKeyAuthenticatorFromEnv_EmptyKeyAllowedInDevAndTest(t *testing.T) {
	for _, env := range []string{config.AppEnvDev, config.AppEnvTest} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("API_KEY", "")
			t.Setenv("APP_ENV", env)

			_, err := echoauth.NewAPIKeyAuthenticatorFromEnv()

			require.NoError(t, err)
		})
	}
}

func apiKeyFromEnv(t *testing.T) echoauth.Authenticator {
	t.Helper()
	t.Setenv("API_KEY", "secret")
	t.Setenv("APP_ENV", "prod")

	a, err := echoauth.NewAPIKeyAuthenticatorFromEnv()
	require.NoError(t, err)

	return a
}

func TestAPIKeyAuthenticator_NoHeaderDeclines(t *testing.T) {
	identity, err := apiKeyFromEnv(t).Authenticate(newContext("/x"))

	require.NoError(t, err)
	assert.Nil(t, identity)
}

func TestAPIKeyAuthenticator_WrongKeyErrors(t *testing.T) {
	identity, err := apiKeyFromEnv(t).Authenticate(newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "wrong"}))

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Equal(t, "invalid api key", httpErr.Message)
	assert.Nil(t, identity)
}

func TestAPIKeyAuthenticator_CorrectKeyAuthenticates(t *testing.T) {
	identity, err := apiKeyFromEnv(t).Authenticate(newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "secret"}))

	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, echoauth.MethodAPIKey, identity.Method)
}

func TestAPIKeyAuthenticator_EmptyConfiguredKeyNeverMatches(t *testing.T) {
	a := echoauth.NewAPIKeyAuthenticator("")

	identity, err := a.Authenticate(newContextWithHeaders("/x", map[string]string{echoauth.APIKeyHeader: "anything"}))

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
	assert.Nil(t, identity)
}
