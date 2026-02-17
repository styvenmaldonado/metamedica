package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// RoleSearchQuery defines the criteria for searching roles.
// Currently a placeholder.
type RoleSearchQuery struct {
	TenantID   *uuid.UUID
	Name       *string
	Permission *string // To search within the Permissions array
}

type RoleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error)
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*model.Role, error)
	Save(ctx context.Context, role *model.Role) error
	GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Role, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CountUsersByRoleID(ctx context.Context, roleID uuid.UUID) (int, error)
}

type PermissionCacheRepository interface {
	GetPermissions(ctx context.Context, userID uuid.UUID) ([]string, error)
	SetPermissions(ctx context.Context, userID uuid.UUID, permissions []string, ttl time.Duration) error
	InvalidatePermissions(ctx context.Context, userID uuid.UUID) error
}
