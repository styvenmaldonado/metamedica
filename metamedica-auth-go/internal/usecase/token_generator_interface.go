package usecase

import (
	"context"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// TokenGenerator defines the interface for generating access tokens.
type TokenGenerator interface {
	Generate(ctx context.Context, claims *model.AccessTokenClaims) (string, error)
}

