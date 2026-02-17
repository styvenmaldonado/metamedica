package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// RoleUseCase defines the interface for role-related business logic.
type RoleUseCase interface {
	CreateRole(ctx context.Context, tenantID uuid.UUID, name, description string, permissions []string) (*model.Role, *apperror.AppError)
	CreateRoleWithID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID, name, description string, permissions []string) (*model.Role, *apperror.AppError)
	GetRole(ctx context.Context, id uuid.UUID) (*model.Role, *apperror.AppError)
	UpdateRoleMetadata(ctx context.Context, id uuid.UUID, name, description string) (*model.Role, *apperror.AppError)
	UpdateRolePermissions(ctx context.Context, id uuid.UUID, permissions []string) (*model.Role, *apperror.AppError)
	UpdateRole(ctx context.Context, role *model.Role) *apperror.AppError
	DeleteRole(ctx context.Context, id uuid.UUID) *apperror.AppError
	GetRolesByTenant(ctx context.Context, tenantID uuid.UUID) ([]*model.Role, *apperror.AppError)
}
