package repository

import "context"

// UnitOfWorkFactory defines the interface for creating new UnitOfWork instances.
type UnitOfWorkFactory interface {
	New(ctx context.Context) (UnitOfWork, error)
}
