package dto

import "github.com/google/uuid"

type IntrospectionResponse struct {
	Active    bool      `json:"active"`
	Scope     string    `json:"scope,omitempty"`
	ClientID  uuid.UUID `json:"client_id,omitempty"`
	Username  uuid.UUID `json:"username,omitempty"`
	ExpiresAt int64     `json:"exp,omitempty"`
}
