package domain

import (
	"time"

	"github.com/google/uuid"
)

// AuthorizationCode represents the data structure for an OAuth 2.0 authorization code
// including PKCE parameters.
type AuthorizationCode struct {
	Code                string    `json:"code"`
	UserID              uuid.UUID `json:"user_id"`
	ClientID            uuid.UUID `json:"client_id"`
	RedirectURI         string    `json:"redirect_uri"`
	ExpiresAt           time.Time `json:"expires_at"`
	Scope               string    `json:"scope"`
	CodeChallenge       string    `json:"code_challenge"`
	CodeChallengeMethod string    `json:"code_challenge_method"`
	LaunchID            string    `json:"launch_id,omitempty"`
}