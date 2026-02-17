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
	"github.com/redis/go-redis/v9"
)

type accessTokenRepository struct {
	client *valkey.Client
}

func NewAccessTokenRepository(client *valkey.Client) repository.AccessTokenRepository {
	return &accessTokenRepository{client: client}
}

func (r *accessTokenRepository) Save(ctx context.Context, token *model.TokenReference) error {
	key := r.formatKey(token.ID)
	ttl := time.Until(token.ExpiresAt)

	if ttl <= 0 {
		return errors.New("token has already expired")
	}

	value, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("failed to marshal access token: %w", err)
	}

	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *accessTokenRepository) Get(ctx context.Context, token string) (*model.TokenReference, error) {
	key := r.formatKey(token)
	value, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, repository.ErrTokenNotFound
		}
		return nil, fmt.Errorf("failed to get access token from valkey: %w", err)
	}

	var t model.TokenReference
	if err := json.Unmarshal(value, &t); err != nil {
		return nil, fmt.Errorf("failed to unmarshal access token: %w", err)
	}

	return &t, nil
}

func (r *accessTokenRepository) Delete(ctx context.Context, token string) error {
	key := r.formatKey(token)
	return r.client.Del(ctx, key).Err()
}

func (r *accessTokenRepository) formatKey(token string) string {
	return fmt.Sprintf("access_token:%s", token)
}
