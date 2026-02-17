package valkey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/client/valkey"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type tokenReferenceStore struct {
	client *valkey.Client
}

// NewTokenReferenceStore creates a new Valkey-backed TokenReferenceStore.
func NewTokenReferenceStore(client *valkey.Client) repository.TokenReferenceStore {
	return &tokenReferenceStore{client: client}
}

// Save stores a token reference in Valkey with a TTL based on its ExpiresAt field.
func (s *tokenReferenceStore) Save(ctx context.Context, ref *model.TokenReference) error {
	key := s.formatKey(ref.TokenType, ref.ID)
	ttl := time.Until(ref.ExpiresAt)
	if ttl <= 0 {
		return errors.New("token reference has already expired")
	}

	value, err := json.Marshal(ref)
	if err != nil {
		return fmt.Errorf("failed to marshal token reference: %w", err)
	}

	return s.client.Set(ctx, key, value, ttl).Err()
}

// GetByID retrieves a token reference from Valkey.
func (s *tokenReferenceStore) GetByID(ctx context.Context, id string) (*model.TokenReference, error) {
	// Note: This assumes the ID is the prefixed key.
	// The service layer is responsible for formatting the key before calling this.
	value, err := s.client.Get(ctx, id).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, errors.New("token reference not found") // Or a specific domain error
		}
		return nil, fmt.Errorf("failed to get token reference from valkey: %w", err)
	}

	var ref model.TokenReference
	if err := json.Unmarshal(value, &ref); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token reference: %w", err)
	}

	return &ref, nil
}

// Delete removes a token reference from Valkey by its type and ID.
func (s *tokenReferenceStore) Delete(ctx context.Context, tokenType string, id string) error {
	key := s.formatKey(tokenType, id)
	return s.client.Del(ctx, key).Err()
}

// RevokeSession is a complex operation and would typically be handled by tracking all tokens
// for a user, for example, in a Redis SET. This is a simplified implementation.
func (s *tokenReferenceStore) RevokeSession(ctx context.Context, userID, clientID uuid.UUID) error {
	// This is a placeholder. A real implementation would need to iterate through
	// a list of tokens associated with the user/client and delete them.
	// e.g., using SCAN or a dedicated index (SET).
	// For now, we will log that this is not implemented.
	fmt.Printf("WARNING: RevokeSession for UserID %s and ClientID %s is not fully implemented.\n", userID, clientID)
	return nil
}

// BlacklistJTI adds a JTI to a blacklist with a given TTL.
func (s *tokenReferenceStore) BlacklistJTI(ctx context.Context, jti string, ttl time.Duration) error {
	key := s.formatKey("jti_blacklist", jti)
	return s.client.Set(ctx, key, "revoked", ttl).Err()
}

// BlacklistUser adds a UserID to a blacklist to revoke all current access tokens.
func (s *tokenReferenceStore) BlacklistUser(ctx context.Context, userID uuid.UUID, ttl time.Duration) error {
	key := s.formatKey("user_blacklist", userID.String())
	return s.client.Set(ctx, key, "revoked", ttl).Err()
}

// IsUserBlacklisted checks if a UserID is currently blacklisted.
func (s *tokenReferenceStore) IsUserBlacklisted(ctx context.Context, userID uuid.UUID) (bool, error) {
	key := s.formatKey("user_blacklist", userID.String())
	val, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return val == "revoked", nil
}

// BlacklistClient adds a ClientID to a blacklist to revoke all current access tokens.
func (s *tokenReferenceStore) BlacklistClient(ctx context.Context, clientID uuid.UUID, ttl time.Duration) error {
	key := s.formatKey("client_blacklist", clientID.String())
	return s.client.Set(ctx, key, "revoked", ttl).Err()
}

// IsClientBlacklisted checks if a ClientID is currently blacklisted.
func (s *tokenReferenceStore) IsClientBlacklisted(ctx context.Context, clientID uuid.UUID) (bool, error) {
	key := s.formatKey("client_blacklist", clientID.String())
	val, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return val == "revoked", nil
}

// formatKey creates a namespaced key for Redis.
func (s *tokenReferenceStore) formatKey(tokenType, id string) string {
	return fmt.Sprintf("token:%s:%s", tokenType, id)
}
