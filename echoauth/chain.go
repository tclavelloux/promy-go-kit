package echoauth

import "github.com/labstack/echo/v4"

// ChainAuthenticator tries a list of authenticators in order.
//
// The first non-nil Identity wins. A hard error from any member short-circuits
// the chain: it does not fall through to the next scheme. Returns (nil, nil)
// only when every member declined.
type ChainAuthenticator struct {
	authenticators []Authenticator
}

// NewChainAuthenticator creates a ChainAuthenticator trying the given
// authenticators in order.
func NewChainAuthenticator(authenticators ...Authenticator) *ChainAuthenticator {
	return &ChainAuthenticator{authenticators: authenticators}
}

// Authenticate tries each authenticator in order until one resolves an
// identity or errors.
//
//nolint:nilnil // (nil, nil) is the Authenticator contract for "no identity resolved".
func (a *ChainAuthenticator) Authenticate(c echo.Context) (*Identity, error) {
	for _, authenticator := range a.authenticators {
		identity, err := authenticator.Authenticate(c)
		if err != nil {
			return nil, err
		}

		if identity != nil {
			return identity, nil
		}
	}

	return nil, nil
}
