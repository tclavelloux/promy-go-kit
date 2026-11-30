// Package echoauthtest holds the header-trusting test authenticator for
// echoauth. Import it only from test bootstrap code (a service's RunTest),
// never from production wiring.
package echoauthtest

import (
	"github.com/labstack/echo/v4"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

// Headers read by TestAuthenticator.
const (
	TestUIDHeader   = "X-Test-Firebase-UID"
	TestEmailHeader = "X-Test-Firebase-Email"
)

// TestAuthenticator trusts the X-Test-Firebase-UID header (and optional
// X-Test-Firebase-Email) instead of validating a real credential.
//
// Wire it only from test bootstrap code, never from production wiring.
type TestAuthenticator struct{}

// NewTestAuthenticator creates a TestAuthenticator.
func NewTestAuthenticator() *TestAuthenticator {
	return &TestAuthenticator{}
}

// Authenticate resolves the identity from the X-Test-Firebase-UID header, or
// returns (nil, nil) when the header is absent.
//
//nolint:nilnil // (nil, nil) is the Authenticator contract for "no identity resolved".
func (a *TestAuthenticator) Authenticate(c echo.Context) (*echoauth.Identity, error) {
	uid := c.Request().Header.Get(TestUIDHeader)
	if uid == "" {
		return nil, nil
	}

	return &echoauth.Identity{
		UID:    uid,
		Email:  c.Request().Header.Get(TestEmailHeader),
		Method: echoauth.MethodTest,
	}, nil
}
