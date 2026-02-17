package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type GroupRepository interface {
	Create(ctx context.Context, group *model.Group) error
	FindByID(ctx context.Context, tenantID, groupID uuid.UUID) (*model.Group, error)
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Group, error)
	Update(ctx context.Context, group *model.Group) error
	Delete(ctx context.Context, tenantID, groupID uuid.UUID) error
}
