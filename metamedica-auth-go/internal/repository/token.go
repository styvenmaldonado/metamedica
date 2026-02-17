package repository

import (
	"context"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/domain/model"

	"github.com/google/uuid"
)

// TokenReferenceStore defines the interface for storing and retrieving token references.
// This is typically implemented using a key-value store like Redis for performance.
type TokenReferenceStore interface {
	// Save stores a token reference with a specific TTL.
	Save(ctx context.Context, ref *model.TokenReference) error
	// GetByID retrieves a token reference by its ID.
	GetByID(ctx context.Context, id string) (*model.TokenReference, error)
	// Delete removes a token reference by its type and ID.
	Delete(ctx context.Context, tokenType string, id string) error
	// RevokeSession revokes all session references for a specific user and client.
	RevokeSession(ctx context.Context, userID, clientID uuid.UUID) error
	// BlacklistJTI adds a JWT ID (JTI) to a blacklist with a specified TTL.
	// This is used for stateless access token revocation.
	BlacklistJTI(ctx context.Context, jti string, ttl time.Duration) error

	// BlacklistUser adds a UserID to a blacklist to revoke all current access tokens.
	BlacklistUser(ctx context.Context, userID uuid.UUID, ttl time.Duration) error
	// IsUserBlacklisted checks if a UserID is currently blacklisted.
	IsUserBlacklisted(ctx context.Context, userID uuid.UUID) (bool, error)

	// BlacklistClient adds a ClientID to a blacklist to revoke all current access tokens.
	BlacklistClient(ctx context.Context, clientID uuid.UUID, ttl time.Duration) error
	// IsClientBlacklisted checks if a ClientID is currently blacklisted.
	IsClientBlacklisted(ctx context.Context, clientID uuid.UUID) (bool, error)
}
