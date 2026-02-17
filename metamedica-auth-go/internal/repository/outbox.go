package repository

import (
	"context"

	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// OutboxRepository defines the contract for persisting and retrieving OutboxEntry events.
type OutboxRepository interface {
	Save(ctx context.Context, entry *model.OutboxEntry) error
	GetUnpublished(ctx context.Context, limit int) ([]*model.OutboxEntry, error)
	MarkAsPublished(ctx context.Context, pk, sk string) error
	// Add other methods like DeletePublished, etc., as needed
}
