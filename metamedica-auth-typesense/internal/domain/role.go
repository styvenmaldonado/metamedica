package domain

type Role struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
	TenantID    string   `json:"tenant_id"`
}

type RoleEventDetail struct {
	Role Role `json:"role"`
}

type RoleDeletedEventDetail struct {
	RoleID   string `json:"role_id"`
	TenantID string `json:"tenant_id"`
}
