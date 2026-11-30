package echoauth_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/labstack/echo/v4"
	"github.com/tclavelloux/promy-go-kit/echoauth"
)

type stubAuthenticator struct {
	identity *echoauth.Identity
	err      error
}

func (s stubAuthenticator) Authenticate(echo.Context) (*echoauth.Identity, error) {
	return s.identity, s.err
}

type callTrackingAuthenticator struct {
	called *bool
}

func (c callTrackingAuthenticator) Authenticate(echo.Context) (*echoauth.Identity, error) {
	*c.called = true

	return nil, nil //nolint:nilnil
}

func newContext(path string) echo.Context {
	return newContextWithHeaders(path, nil)
}

func newContextWithHeaders(path string, headers map[string]string) echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, path, nil)

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	c := e.NewContext(req, httptest.NewRecorder())
	c.SetPath(path)

	return c
}
