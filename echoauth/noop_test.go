package echoauth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

func TestNoopAuthenticator_AlwaysDeclines(t *testing.T) {
	identity, err := echoauth.NewNoopAuthenticator().Authenticate(newContext("/x"))

	require.NoError(t, err)
	assert.Nil(t, identity)
}
