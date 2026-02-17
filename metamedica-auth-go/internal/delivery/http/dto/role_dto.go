package dto

import "github.com/google/uuid"

// CreateRoleRequest defines the structure for creating a new role.
type CreateRoleRequest struct {
	TenantID    uuid.UUID `json:"tenantId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
}

// UpdateRoleMetadataRequest defines the structure for updating a role's metadata.
type UpdateRoleMetadataRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateRolePermissionsRequest defines the structure for updating a role's permissions.
type UpdateRolePermissionsRequest struct {
	Permissions []string `json:"permissions"`
}

// RoleResponse defines the structure for a role response.
type RoleResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenantId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
}
