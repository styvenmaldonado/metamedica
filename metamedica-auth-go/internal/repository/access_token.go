package repository

import (
	"context"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type AccessTokenRepository interface {
	Save(ctx context.Context, token *model.TokenReference) error
	Get(ctx context.Context, token string) (*model.TokenReference, error)
	Delete(ctx context.Context, token string) error
}
