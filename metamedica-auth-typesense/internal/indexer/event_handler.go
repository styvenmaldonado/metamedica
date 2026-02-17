package indexer

import (
	"context"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
)

// EventHandler defines the contract for processing specific event types.
// Implementations should handle the business logic for a specific domain (User, Tenant, etc.).
type EventHandler interface {
	// CanHandle checks if the handler supports the given event type.
	CanHandle(eventType string) bool
	// Handle processes the event.
	Handle(ctx context.Context, envelope domain.EventEnvelope) error
}

// EventDispatcher manages the registration and delegation of events to handlers.
type EventDispatcher struct {
	handlers []EventHandler
}

// NewEventDispatcher creates a new EventDispatcher.
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		handlers: make([]EventHandler, 0),
	}
}

// RegisterHandler adds a new handler to the dispatcher.
func (d *EventDispatcher) RegisterHandler(handler EventHandler) {
	d.handlers = append(d.handlers, handler)
}

// Dispatch routes the event to the appropriate handler(s).
func (d *EventDispatcher) Dispatch(ctx context.Context, envelope domain.EventEnvelope) error {
	handled := false
	for _, handler := range d.handlers {
		if handler.CanHandle(envelope.DetailType) {
			if err := handler.Handle(ctx, envelope); err != nil {
				return fmt.Errorf("handler failed to process event %s: %w", envelope.DetailType, err)
			}
			handled = true
		}
	}

	if !handled {
		log.Printf("No handler registered for event type: %s", envelope.DetailType)
	}
	return nil
}
