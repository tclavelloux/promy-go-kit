package echoauth

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// MessageMissingAuthorization is the 401 message for a request that carries no
// Authorization header where one is required.
const MessageMissingAuthorization = "missing authorization header"

// requiredAuthenticator turns a declined request into a 401.
type requiredAuthenticator struct {
	next    Authenticator
	message string
}

// RequireCredentials wraps a so that a request it declines (nil, nil) fails
// with 401 and message, instead of reaching a nil-identity policy.
//
// Use it under an optional middleware whose routes still require a credential
// in production, or to keep a scheme-specific 401 message on a strict route.
func RequireCredentials(a Authenticator, message string) Authenticator {
	return &requiredAuthenticator{next: a, message: message}
}

// Authenticate delegates, and rejects a declined request with 401.
func (r *requiredAuthenticator) Authenticate(c echo.Context) (*Identity, error) {
	identity, err := r.next.Authenticate(c)
	if err != nil {
		return nil, err
	}

	if identity == nil {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, r.message)
	}

	return identity, nil
}
