package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	// SessionAuthorizedEventType is the type for the SessionAuthorizedEvent.
	SessionAuthorizedEventType = "user.session.authorized"
)

// SessionAuthorizedEvent is a domain event published after a token is successfully issued.
type SessionAuthorizedEvent struct {
	EventID   uuid.UUID `json:"event_id"`
	UserID    uuid.UUID `json:"user_id"`
	ClientID  uuid.UUID `json:"client_id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	IssuedAt  time.Time `json:"issued_at"`
	RemoteIP  string    `json:"remote_ip"` // For audit purposes
	UserAgent string    `json:"user_agent"` // For audit purposes
}

// Type returns the event type.
func (e *SessionAuthorizedEvent) Type() string {
	return SessionAuthorizedEventType
}
