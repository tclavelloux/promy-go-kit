package echoauth_test

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

func TestChainAuthenticator_FirstNonNilWins(t *testing.T) {
	chain := echoauth.NewChainAuthenticator(
		stubAuthenticator{},
		stubAuthenticator{identity: &echoauth.Identity{UID: "u1"}},
		stubAuthenticator{identity: &echoauth.Identity{UID: "should-not-be-used"}},
	)

	identity, err := chain.Authenticate(newContext("/x"))

	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, "u1", identity.UID)
}

// A chain must return (nil, nil) when every member declines, never synthesize an identity.
func TestChainAuthenticator_AllDeclineReturnsNil(t *testing.T) {
	chain := echoauth.NewChainAuthenticator(stubAuthenticator{}, stubAuthenticator{})

	identity, err := chain.Authenticate(newContext("/x"))

	require.NoError(t, err)
	assert.Nil(t, identity)
}

func TestChainAuthenticator_HardErrorShortCircuits(t *testing.T) {
	secondCalled := false
	chain := echoauth.NewChainAuthenticator(
		stubAuthenticator{err: echo.NewHTTPError(http.StatusUnauthorized, "invalid api key")},
		callTrackingAuthenticator{called: &secondCalled},
	)

	identity, err := chain.Authenticate(newContext("/x"))

	require.Error(t, err)
	assert.Nil(t, identity)
	assert.False(t, secondCalled, "chain must not fall through to the next scheme on a hard error")
}
