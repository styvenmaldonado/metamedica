package permission

const (
	// User Permissions
	UserRead         = "user:read"
	UserCreate       = "user:create"
	UserUpdate       = "user:update"
	UserStatusUpdate = "user:status:update"
	UserRoleManage   = "user:role:manage"
	UserGroupManage  = "user:group:manage"
	UserABACUpdate   = "user:abac:update"
	UserMFAManage    = "user:mfa:manage"

	// Role Permissions
	RoleRead  = "role:read"
	RoleWrite = "role:write"
	// Group Permissions
	GroupRead   = "group:read"
	GroupWrite  = "group:write"
	GroupManage = "group:manage" // Add/Remove users

	// Client Permissions
	ClientRead         = "client:read"
	ClientCreate       = "client:create"
	ClientUpdate       = "client:update"
	ClientDelete       = "client:delete"
	ClientSecretRotate = "client:secret:rotate"

	// Tenant Permissions
	TenantRead            = "tenant:read"
	TenantCreate          = "tenant:create"
	TenantPolicyUpdate    = "tenant:policy:update"
	TenantMFAPolicyUpdate = "tenant:mfa_policy:update"
	TenantStatusUpdate    = "tenant:status:update"
	TenantDelete          = "tenant:delete"

	// Audit Log Permissions
	// Audit Log Permissions
	AuditLogRead = "audit_log:read"
)

// AllPermissions returns a slice of all available permissions in the system.
// This is useful for introspection and wildcard expansion.
var AllPermissions = []string{
	UserRead, UserCreate, UserUpdate, UserStatusUpdate, UserRoleManage, UserGroupManage, UserABACUpdate, UserMFAManage,
	RoleRead, RoleWrite,
	GroupRead, GroupWrite, GroupManage,
	ClientRead, ClientCreate, ClientUpdate, ClientDelete, ClientSecretRotate,
	TenantRead, TenantCreate, TenantPolicyUpdate, TenantMFAPolicyUpdate, TenantStatusUpdate, TenantDelete,
	AuditLogRead,
}
