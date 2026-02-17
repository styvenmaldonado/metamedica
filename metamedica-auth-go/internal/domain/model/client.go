package model

import (
	"fmt"
	"github.com/google/uuid"
)

// ApplicationType defines the type of the application (e.g., SPA, M2M).
type ApplicationType string

const (
	// SPA is for single-page applications (browser-based).
	SPA ApplicationType = "spa"
	// M2M is for machine-to-machine applications (backend services).
	M2M ApplicationType = "m2m"
)

func (at ApplicationType) IsValid() bool {
	switch at {
	case SPA, M2M:
		return true
	default:
		return false
	}
}

// Client represents an OAuth2 client application.
// It was previously named Application, but renamed to Client to align with OAuth2 terminology.
type Client struct {
	ID                  uuid.UUID
	Name                string
	ClientID            string
	ClientSecretHash    string
	ClientSecret        string `dynamodbav:"-"` // Not stored in DB, only for responses.
	TenantID            uuid.UUID
	Type                ApplicationType
	AllowedCallbackURLs []string
	AllowedOrigins      []string
	IsActive            bool
	Trusted             bool
}

func NewClient(name string, tenantID uuid.UUID, appType ApplicationType, clientID string, clientSecretHash string, trusted bool) (*Client, error) {
	if name == "" {
		return nil, fmt.Errorf("client name cannot be empty")
	}
	if !appType.IsValid() {
		return nil, fmt.Errorf("invalid application type: %s", appType)
	}
	return &Client{
		ID:               uuid.New(),
		Name:             name,
		TenantID:         tenantID,
		Type:             appType,
		ClientID:         clientID,
		ClientSecretHash: clientSecretHash,
		IsActive:         true,
		Trusted:          trusted,
	}, nil
}

// SetIsActive sets the active status of the client.
func (c *Client) SetIsActive(active bool) {
	c.IsActive = active
}

// UpdateSecret updates the client's secret and its hash.
func (c *Client) UpdateSecret(newSecret string, newSecretHash string) {
	c.ClientSecret = newSecret
	c.ClientSecretHash = newSecretHash
}
