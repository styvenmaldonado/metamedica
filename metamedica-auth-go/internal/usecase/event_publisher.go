package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// EventPublisher defines the interface for publishing domain events.
type EventPublisher interface {
	Publish(
		ctx context.Context,
		uow repository.UnitOfWork,
		aggregateID uuid.UUID,
		aggregateType string,
		eventType string,
		payloadData interface{},
	) *apperror.AppError
}
