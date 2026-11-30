package echoauth

import (
	"net/http"

	"github.com/ankorstore/yokai/log"
	"github.com/labstack/echo/v4"
)

// AuthMiddleware resolves the caller identity via an injected Authenticator
// and stores it in the Echo context for downstream handlers.
//
// Whether a request is checked is a property of which Authenticator was wired
// in, not of the request. Strict by default: a nil identity 401s. The optional
// variant passes it through and must only guard routes whose downstream
// authorization fails closed.
type AuthMiddleware struct {
	authenticator Authenticator
	optional      bool
}

// NewAuthMiddleware creates a strict middleware: a nil identity returns 401.
func NewAuthMiddleware(a Authenticator) *AuthMiddleware {
	return &AuthMiddleware{authenticator: a}
}

// NewOptionalAuthMiddleware creates a middleware that lets a nil identity
// through with the context unset. Authorization downstream must fail closed.
func NewOptionalAuthMiddleware(a Authenticator) *AuthMiddleware {
	return &AuthMiddleware{authenticator: a, optional: true}
}

// Handle returns the middleware handler function.
func (m *AuthMiddleware) Handle() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip authentication for health check
			if c.Path() == "/healthz" {
				return next(c)
			}

			identity, err := m.authenticator.Authenticate(c)
			if err != nil {
				return err
			}

			if identity == nil {
				if m.optional {
					log.CtxLogger(c.Request().Context()).Debug().Msg("no identity resolved for request")

					return next(c)
				}

				log.CtxLogger(c.Request().Context()).Warn().Msg("no identity resolved for request")

				return echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
			}

			c.Set(ContextKeyUID, identity.UID)
			c.Set(ContextKeyAuthMethod, identity.Method)

			if identity.Email != "" {
				c.Set(ContextKeyEmail, identity.Email)
			}

			return next(c)
		}
	}
}

// FirebaseAuthMiddleware enforces Firebase-token authentication.
type FirebaseAuthMiddleware struct{ *AuthMiddleware }

// NewFirebaseAuthMiddleware creates a strict Firebase middleware from the
// environment (see NewFirebaseAuthenticatorFromEnv).
func NewFirebaseAuthMiddleware() (*FirebaseAuthMiddleware, error) {
	authenticator, err := NewFirebaseAuthenticatorFromEnv()
	if err != nil {
		return nil, err
	}

	return &FirebaseAuthMiddleware{NewAuthMiddleware(RequireCredentials(authenticator, MessageMissingAuthorization))}, nil
}

// APIKeyMiddleware enforces API-key authentication for service-to-service calls.
type APIKeyMiddleware struct{ *AuthMiddleware }

// NewAPIKeyMiddleware creates a strict API-key middleware from the environment
// (see NewAPIKeyAuthenticatorFromEnv).
func NewAPIKeyMiddleware() (*APIKeyMiddleware, error) {
	authenticator, err := NewAPIKeyAuthenticatorFromEnv()
	if err != nil {
		return nil, err
	}

	return &APIKeyMiddleware{NewAuthMiddleware(authenticator)}, nil
}

// DualAuthMiddleware accepts either a valid API key or a valid Firebase token.
// The API key is tried first.
type DualAuthMiddleware struct{ *AuthMiddleware }

// NewDualAuthMiddleware creates a strict dual middleware from the environment.
func NewDualAuthMiddleware() (*DualAuthMiddleware, error) {
	apiKey, err := NewAPIKeyAuthenticatorFromEnv()
	if err != nil {
		return nil, err
	}

	firebaseAuth, err := NewFirebaseAuthenticatorFromEnv()
	if err != nil {
		return nil, err
	}

	return &DualAuthMiddleware{NewAuthMiddleware(RequireCredentials(
		NewChainAuthenticator(apiKey, firebaseAuth),
		MessageMissingAuthorization,
	))}, nil
}

// NewDualAuthMiddlewareWith creates a strict dual middleware from explicit
// authenticators, API key first. A request with neither credential gets 401
// "authentication required".
func NewDualAuthMiddlewareWith(apiKey, firebase Authenticator) *DualAuthMiddleware {
	return &DualAuthMiddleware{NewAuthMiddleware(NewChainAuthenticator(apiKey, firebase))}
}
