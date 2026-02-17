package repository

import (
	"context"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/domain"
)

// AuthorizationCodeStore defines the interface for storing and retrieving authorization codes.
type AuthorizationCodeStore interface {
	Save(ctx context.Context, code *domain.AuthorizationCode, ttl time.Duration) error
	Get(ctx context.Context, codeValue string) (*domain.AuthorizationCode, error)
	Delete(ctx context.Context, codeValue string) error
}
