package model

import (
	"time"

	"github.com/google/uuid"
)

// Consent stores a user's decision to grant scopes to a client application.
type Consent struct {
	UserID        uuid.UUID `json:"user_id"`
	ClientID      uuid.UUID `json:"client_id"`
	GrantedScopes []string  `json:"granted_scopes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
