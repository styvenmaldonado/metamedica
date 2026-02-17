package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// ClientRepository defines the persistence interface for Client entities.
type ClientRepository interface {
	Save(ctx context.Context, client *model.Client) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Client, error)
	FindByClientID(ctx context.Context, clientID string) (*model.Client, error)
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Client, error)
	Update(ctx context.Context, client *model.Client) error
	Delete(ctx context.Context, id uuid.UUID) error
}
