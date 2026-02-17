package repository

import "context"

// UnitOfWork defines the interface for managing transactional operations.
type UnitOfWork interface {
	// Start begins a new transactional session.
	Start(ctx context.Context) (context.Context, error)
	// Commit completes the transactional session, persisting all changes.
	Commit(ctx context.Context) error
	// Rollback aborts the transactional session, discarding all changes.
	Rollback(ctx context.Context) error

	// Repositories within this UnitOfWork
	Users() UserRepository
	Outbox() OutboxRepository
	Tenants() TenantRepository
	Roles() RoleRepository
	Clients() ClientRepository
	Consents() ConsentRepository
	Groups() GroupRepository
	AuditLogs() AuditLogRepository
}
