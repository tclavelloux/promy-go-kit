package echoauth

import "github.com/labstack/echo/v4"

// NoopAuthenticator resolves no identity from any request.
//
// Used as the fail-closed fallback when a credential source is unconfigured
// in dev/test: a strict middleware 401s every request instead of passing it.
type NoopAuthenticator struct{}

// NewNoopAuthenticator creates a NoopAuthenticator.
func NewNoopAuthenticator() *NoopAuthenticator {
	return &NoopAuthenticator{}
}

// Authenticate always returns (nil, nil): no credentials are ever recognized.
//
//nolint:nilnil // (nil, nil) is the Authenticator contract for "no identity resolved".
func (a *NoopAuthenticator) Authenticate(_ echo.Context) (*Identity, error) {
	return nil, nil
}
