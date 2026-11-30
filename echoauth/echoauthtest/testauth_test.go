package echoauthtest_test

import (
	"testing"

	"net/http"
	"net/http/httptest"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tclavelloux/promy-go-kit/echoauth"
	"github.com/tclavelloux/promy-go-kit/echoauth/echoauthtest"
)

func TestTestAuthenticator_ResolvesIdentityFromHeader(t *testing.T) {
	c := newContextWithHeaders(map[string]string{
		"X-Test-Firebase-UID":   "u1",
		"X-Test-Firebase-Email": "u1@example.com",
	})

	identity, err := echoauthtest.NewTestAuthenticator().Authenticate(c)

	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, "u1", identity.UID)
	assert.Equal(t, "u1@example.com", identity.Email)
	assert.Equal(t, echoauth.MethodTest, identity.Method)
}

func TestTestAuthenticator_NoHeaderDeclines(t *testing.T) {
	identity, err := echoauthtest.NewTestAuthenticator().Authenticate(newContextWithHeaders(nil))

	require.NoError(t, err)
	assert.Nil(t, identity)
}

func newContextWithHeaders(headers map[string]string) echo.Context {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return echo.New().NewContext(req, httptest.NewRecorder())
}
