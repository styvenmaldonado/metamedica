package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
)

// AuthorizationCodeService defines the interface for managing authorization codes.
type AuthorizationCodeServiceInterface interface {
	// CreateAuthorizationCode generates a new authorization code for a given user and client,
	// including PKCE parameters, and saves it to the store.
	CreateAuthorizationCode(
		ctx context.Context,
		userID, clientID uuid.UUID,
		redirectURI, scope, codeChallenge, codeChallengeMethod, launch string,
	) (*domain.AuthorizationCode, error)

	// VerifyAuthorizationCode validates a given authorization code and PKCE code verifier.
	// If valid, it returns the stored authorization code details and then deletes the code to ensure it cannot be reused.
	VerifyAuthorizationCode(
		ctx context.Context,
		code, codeVerifier, redirectURI string,
		clientID uuid.UUID,
	) (*domain.AuthorizationCode, error)
}