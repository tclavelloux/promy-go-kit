package echoauth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

func TestTestAuthenticator_ResolvesIdentityFromHeader(t *testing.T) {
	c := newContextWithHeaders("/x", map[string]string{
		"X-Test-Firebase-UID":   "u1",
		"X-Test-Firebase-Email": "u1@example.com",
	})

	identity, err := echoauth.NewTestAuthenticator().Authenticate(c)

	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, "u1", identity.UID)
	assert.Equal(t, "u1@example.com", identity.Email)
	assert.Equal(t, echoauth.MethodTest, identity.Method)
}

func TestTestAuthenticator_NoHeaderDeclines(t *testing.T) {
	identity, err := echoauth.NewTestAuthenticator().Authenticate(newContext("/x"))

	require.NoError(t, err)
	assert.Nil(t, identity)
}
