package valkey

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	valkeyclient "github.com/metamedica/metamedica-auth-go/internal/client/valkey"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/redis/go-redis/v9"
)

// AuthCodeValkeyRepository implements AuthorizationCodeStore using Valkey.
type AuthCodeValkeyRepository struct {
	client *valkeyclient.Client
}

// NewAuthCodeValkeyRepository creates a new AuthCodeValkeyRepository.
func NewAuthCodeValkeyRepository(client *valkeyclient.Client) repository.AuthorizationCodeStore {
	return &AuthCodeValkeyRepository{client: client}
}

// Save saves an AuthorizationCode to Valkey with a TTL.
func (r *AuthCodeValkeyRepository) Save(ctx context.Context, code *domain.AuthorizationCode, ttl time.Duration) error {
	key := fmt.Sprintf("auth_code:%s", code.Code)
	data, err := json.Marshal(code)
	if err != nil {
		return fmt.Errorf("failed to marshal authorization code: %w", err)
	}

	cmd := r.client.Set(ctx, key, data, ttl)
	if cmd.Err() != nil {
		return fmt.Errorf("failed to save authorization code to valkey: %w", cmd.Err())
	}
	return nil
}

// Get retrieves an AuthorizationCode from Valkey.
func (r *AuthCodeValkeyRepository) Get(ctx context.Context, code string) (*domain.AuthorizationCode, error) {
	key := fmt.Sprintf("auth_code:%s", code)
	cmd := r.client.Get(ctx, key)
	if cmd.Err() != nil {
		if cmd.Err() == redis.Nil {
			return nil, fmt.Errorf("authorization code not found") // Or a specific "not found" error type
		}
		return nil, fmt.Errorf("failed to get authorization code from valkey: %w", cmd.Err())
	}

	data, err := cmd.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to read authorization code bytes from valkey: %w", err)
	}

	var authCode domain.AuthorizationCode
	if err := json.Unmarshal(data, &authCode); err != nil {
		return nil, fmt.Errorf("failed to unmarshal authorization code: %w", err)
	}
	return &authCode, nil
}

// Delete removes an AuthorizationCode from Valkey.
func (r *AuthCodeValkeyRepository) Delete(ctx context.Context, code string) error {
	key := fmt.Sprintf("auth_code:%s", code)
	cmd := r.client.Del(ctx, key)
	if cmd.Err() != nil {
		return fmt.Errorf("failed to delete authorization code from valkey: %w", cmd.Err())
	}
	return nil
}