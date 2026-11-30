package echoauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"

	"github.com/ankorstore/yokai/config"
	"github.com/ankorstore/yokai/log"
	"github.com/labstack/echo/v4"
)

// APIKeyHeader is the request header carrying the API key.
const APIKeyHeader = "X-API-Key" //nolint:gosec // header name, not a credential

// APIKeyAuthenticator validates the X-API-Key header against a shared secret.
type APIKeyAuthenticator struct {
	apiKey string
}

// NewAPIKeyAuthenticator creates an API key authenticator for an explicit key.
// An empty key never matches: any presented key is rejected.
func NewAPIKeyAuthenticator(key string) Authenticator {
	return &APIKeyAuthenticator{apiKey: key}
}

// NewAPIKeyAuthenticatorFromEnv creates an API key authenticator from API_KEY.
//
// Errors if API_KEY is empty outside dev/test: an empty secret must never
// silently become "any key matches".
func NewAPIKeyAuthenticatorFromEnv() (Authenticator, error) {
	apiKey := os.Getenv("API_KEY")
	appEnv := os.Getenv("APP_ENV")

	if apiKey == "" && appEnv != config.AppEnvDev && appEnv != config.AppEnvTest {
		return nil, errors.New("API_KEY must be set outside dev/test environments")
	}

	return NewAPIKeyAuthenticator(apiKey), nil
}

// Authenticate resolves the caller identity from the request's X-API-Key header.
//
//nolint:nilnil // (nil, nil) is the Authenticator contract for "no identity resolved".
func (a *APIKeyAuthenticator) Authenticate(c echo.Context) (*Identity, error) {
	logger := log.CtxLogger(c.Request().Context())

	providedKey := c.Request().Header.Get(APIKeyHeader)
	if providedKey == "" {
		return nil, nil
	}

	if a.apiKey == "" || !equalKeys(providedKey, a.apiKey) {
		logger.Warn().Msg("invalid api key")

		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid api key")
	}

	logger.Debug().Msg("api key validated")

	return &Identity{Method: MethodAPIKey}, nil
}

// equalKeys compares keys in constant time, hashing first so length does not leak.
func equalKeys(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))

	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}
