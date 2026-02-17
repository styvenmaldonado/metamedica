package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type CreateGroupParams struct {
	TenantID    uuid.UUID
	Name        string
	Description string
}

type UpdateGroupParams struct {
	GroupID     uuid.UUID
	TenantID    uuid.UUID
	Name        string
	Description string
}

type GroupService interface {
	CreateGroup(ctx context.Context, params CreateGroupParams) (*model.Group, error)
	GetGroup(ctx context.Context, tenantID, groupID uuid.UUID) (*model.Group, error)
	ListGroups(ctx context.Context, tenantID uuid.UUID) ([]*model.Group, error)
	UpdateGroup(ctx context.Context, params UpdateGroupParams) (*model.Group, error)
	DeleteGroup(ctx context.Context, tenantID, groupID uuid.UUID) error
}
