package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// TokenService defines the interface for token-related operations,
// orchestrating the logic of OAuth 2.0 and SMART on FHIR.
type TokenService interface {
	// IssueAccessToken handles the core logic for the authorization_code grant type.
	// It consumes an authorization code, resolves claims, signs a JWT, and persists the session.
	IssueAccessToken(ctx context.Context, code, codeVerifier, redirectURI string, clientID uuid.UUID) (*model.TokenResponse, error)

	// RefreshAccessToken handles the refresh_token grant type.
	// It validates the refresh token, revokes the old one, and issues a new pair of tokens.
	RefreshAccessToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error)

	// IssueM2MAccessToken handles the client_credentials grant type for machine-to-machine auth.
	IssueM2MAccessToken(ctx context.Context, clientAuth *model.ClientAuthentication) (*model.TokenResponse, error)

	// RevokeToken handles the revocation of a refresh token.
	RevokeToken(ctx context.Context, rawToken string, clientAuth *model.ClientAuthentication) error

	// RevokeAllUserTokens revokes all tokens for a specific user (Immediate Revocation).
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error

	// RevokeAllClientTokens revokes all tokens for a specific client (Immediate Revocation).
	RevokeAllClientTokens(ctx context.Context, clientID uuid.UUID) error

	// IntrospectToken validates an access token and returns its metadata.
	IntrospectToken(ctx context.Context, tokenString string) (*model.TokenReference, error)
}
