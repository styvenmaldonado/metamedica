package valkey

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/client/valkey"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/redis/go-redis/v9"
)

type permissionCacheRepository struct {
	client *valkey.Client
}

// NewPermissionCacheRepository creates a new Valkey-backed PermissionCacheRepository.
func NewPermissionCacheRepository(client *valkey.Client) repository.PermissionCacheRepository {
	return &permissionCacheRepository{client: client}
}

func (r *permissionCacheRepository) GetPermissions(ctx context.Context, userID uuid.UUID) ([]string, error) {
	key := r.formatKey(userID)
	val, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get permissions from cache: %w", err)
	}

	var permissions []string
	if err := json.Unmarshal(val, &permissions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal permissions: %w", err)
	}

	return permissions, nil
}

func (r *permissionCacheRepository) SetPermissions(ctx context.Context, userID uuid.UUID, permissions []string, ttl time.Duration) error {
	key := r.formatKey(userID)
	val, err := json.Marshal(permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	return r.client.Set(ctx, key, val, ttl).Err()
}

func (r *permissionCacheRepository) InvalidatePermissions(ctx context.Context, userID uuid.UUID) error {
	key := r.formatKey(userID)
	return r.client.Del(ctx, key).Err()
}

func (r *permissionCacheRepository) formatKey(userID uuid.UUID) string {
	return fmt.Sprintf("user:%s:permissions", userID.String())
}
