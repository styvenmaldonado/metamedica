package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// OutboxEventPublisher implements the EventPublisher interface using the Outbox pattern.
type OutboxEventPublisher struct{}

// NewOutboxEventPublisher creates a new instance of OutboxEventPublisher.
func NewOutboxEventPublisher() EventPublisher {
	return &OutboxEventPublisher{}
}

// Publish encapsulates the creation and saving of an OutboxEntry.
func (p *OutboxEventPublisher) Publish(
	ctx context.Context,
	uow repository.UnitOfWork,
	aggregateID uuid.UUID,
	aggregateType string,
	eventType string,
	payloadData interface{},
) *apperror.AppError {

	payload, err := json.Marshal(payloadData)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeJSONMarshal)
	}

	outboxEntry := &model.OutboxEntry{
		ID:            uuid.New(),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		Payload:       payload,
		OccurredAt:    time.Now().UTC(),
	}

	if eventErr := uow.Outbox().Save(ctx, outboxEntry); eventErr != nil {
		return apperror.NewAppError(eventErr, apperror.ErrCodeOutboxSave)
	}
	return nil
}
