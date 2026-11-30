// Package echoauth provides shared Echo authentication for Promy services:
// Firebase ID-token and API-key authenticators, a chain, and the middlewares
// that resolve a caller identity into the Echo context.
package echoauth

import "github.com/labstack/echo/v4"

// Authentication methods reported in Identity.Method.
const (
	MethodFirebase = "firebase"
	MethodAPIKey   = "api_key"
	MethodTest     = "test"
)

// Echo context keys set by the middlewares.
const (
	ContextKeyUID        = "firebase_uid"
	ContextKeyAuthMethod = "auth_method"
	ContextKeyEmail      = "user_email"
)

// Identity is the caller identity resolved from a request.
type Identity struct {
	UID    string
	Email  string
	Method string // MethodFirebase | MethodAPIKey | MethodTest
}

// Authenticator resolves the caller identity from an incoming request.
//
// Returns (nil, nil) when the request carries no credentials this
// authenticator can act on, so a chain can try the next scheme and a lone
// authenticator fails closed. Never returns a non-nil Identity for an
// unverified request.
type Authenticator interface {
	Authenticate(c echo.Context) (*Identity, error)
}
