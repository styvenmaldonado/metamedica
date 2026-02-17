package model

import (
	"time"

	"github.com/google/uuid"
)

// OutboxEntry represents a domain event stored in the outbox for reliable publishing.
type OutboxEntry struct {
	ID            uuid.UUID  `dynamodbav:"ID"`
	AggregateID   uuid.UUID  `dynamodbav:"AggregateID"`
	AggregateType string     `dynamodbav:"AggregateType"`
	EventType     string     `dynamodbav:"EventType"`
	Payload       []byte     `dynamodbav:"Payload"`
	OccurredAt    time.Time  `dynamodbav:"OccurredAt"`
	PublishedAt   *time.Time `dynamodbav:"PublishedAt,omitempty"`

	// SK holds the item's sort key for efficient updates. It's not persisted.
	SK string `dynamodbav:"-"`

	// GSI2 is for querying unpublished events.
	GSI2PK *string `dynamodbav:"GSI2_PK,omitempty"`
	GSI2SK *string `dynamodbav:"GSI2_SK,omitempty"`
}
