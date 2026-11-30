package echoauth

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/ankorstore/yokai/config"
	"github.com/ankorstore/yokai/log"
	"github.com/labstack/echo/v4"
	"google.golang.org/api/option"
)

// tokenVerifier is the subset of *auth.Client the authenticator uses.
type tokenVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*auth.Token, error)
}

// FirebaseAuthenticator validates Firebase ID tokens.
type FirebaseAuthenticator struct {
	verifier tokenVerifier
}

// NewFirebaseAuthenticator creates a Firebase authenticator from base64-encoded
// service account credentials. Empty credentials are an error: the caller
// decides any fallback.
func NewFirebaseAuthenticator(ctx context.Context, credentialsBase64 string) (Authenticator, error) {
	if credentialsBase64 == "" {
		return nil, errors.New("firebase credentials must not be empty")
	}

	credentialsJSON, err := base64.StdEncoding.DecodeString(credentialsBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode firebase credentials: invalid base64: %w", err)
	}

	app, err := firebase.NewApp(ctx, nil, option.WithAuthCredentialsJSON(option.ServiceAccount, credentialsJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to create firebase app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create firebase auth client: %w", err)
	}

	return &FirebaseAuthenticator{verifier: client}, nil
}

// NewFirebaseAuthenticatorFromEnv creates a Firebase authenticator from
// FIREBASE_SERVICE_ACCOUNT_JSON (base64-encoded service account).
//
// When it is empty, dev/test environments get a NoopAuthenticator (requests
// fail closed under a strict middleware); any other APP_ENV, including unset,
// is an error.
func NewFirebaseAuthenticatorFromEnv() (Authenticator, error) {
	credentials := os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON")
	if credentials == "" {
		appEnv := os.Getenv("APP_ENV")
		if appEnv != config.AppEnvDev && appEnv != config.AppEnvTest {
			return nil, errors.New("FIREBASE_SERVICE_ACCOUNT_JSON must be set outside dev/test environments")
		}

		return NewNoopAuthenticator(), nil
	}

	return NewFirebaseAuthenticator(context.Background(), credentials)
}

// Authenticate resolves the caller identity from the request's Firebase ID token.
// A missing Authorization header returns (nil, nil); a malformed header or an
// invalid token returns 401.
//
//nolint:nilnil // (nil, nil) is the Authenticator contract for "no identity resolved".
func (a *FirebaseAuthenticator) Authenticate(c echo.Context) (*Identity, error) {
	ctx := c.Request().Context()
	logger := log.CtxLogger(ctx)

	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		// No credentials: decline so a chain can try the next scheme. A strict
		// middleware, or RequireCredentials, turns this into a 401.
		return nil, nil
	}

	// Parse "Bearer <token>"
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		logger.Warn().Msg("invalid authorization header format")

		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
	}

	token, err := a.verifier.VerifyIDToken(ctx, parts[1])
	if err != nil {
		logger.Warn().Err(err).Msg("invalid or expired token")

		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token").SetInternal(err)
	}

	identity := &Identity{UID: token.UID, Method: MethodFirebase}
	if email, ok := token.Claims["email"].(string); ok {
		identity.Email = email
	}

	logger.Debug().Str("firebaseUID", token.UID).Msg("firebase token validated")

	return identity, nil
}
