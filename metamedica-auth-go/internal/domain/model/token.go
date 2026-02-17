package model

import (
	"time"

	"github.com/google/uuid"
)

// TokenReference represents the persistent state of a session (e.g., Refresh Token).
// It's the Aggregate Root for session and revocation.
type TokenReference struct {
	// ID is the unique identifier for the token reference (e.g., the Refresh Token value or JTI).
	ID string `json:"id"`
	// TokenType indicates the type of token (e.g., "refresh_token", "access_token_jti").
	TokenType string `json:"token_type"`
	// TenantID is the ID of the tenant to which the token belongs.
	TenantID uuid.UUID `json:"tenant_id"`
	// ClientID is the ID of the OAuth2 client.
	ClientID uuid.UUID `json:"client_id"`
	// UserID is the ID of the user.
	UserID uuid.UUID `json:"user_id"`
	// IsRevoked indicates whether the token has been revoked.
	IsRevoked bool `json:"is_revoked"`
	// ExpiresAt is the expiration time of the token.
	ExpiresAt time.Time `json:"expires_at"`
	// Scopes is a list of scopes associated with the token.
	Scopes []string `json:"scopes"`
	// FHIRContext holds SMART on FHIR context data (e.g., "patient": "Patient/123").
	FHIRContext map[string]string `json:"fhir_context"`
}

// Revoke invalidates the token reference.
func (t *TokenReference) Revoke() {
	t.IsRevoked = true
}

// AccessTokenClaims is a Value Object containing the data to be injected into a JWT.
// It is computed at runtime and not persisted directly.
type AccessTokenClaims struct {
	UserID       uuid.UUID
	TenantID     uuid.UUID
	ClientID     uuid.UUID
	SessionID    uuid.UUID
	IsSuperAdmin bool
	Scopes       []string
	FHIRContext  map[string]string
	// Other claims like 'fhir_segment_org', etc. can be added here.
}
