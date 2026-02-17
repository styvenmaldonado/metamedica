package dto

import (
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type CreateClientRequest struct {
	Name                string                `json:"name" binding:"required"`
	TenantID            uuid.UUID             `json:"tenantId" binding:"required"`
	Type                model.ApplicationType `json:"type" binding:"required,oneof=spa m2m"`
	AllowedCallbackURLs []string              `json:"allowedCallbackUrls,omitempty"`
	Trusted             bool                  `json:"trusted,omitempty"`
}

type UpdateClientRequest struct {
	Name                *string   `json:"name,omitempty"`
	AllowedCallbackURLs *[]string `json:"allowedCallbackUrls,omitempty"`
	AllowedOrigins      *[]string `json:"allowedOrigins,omitempty"`
	IsActive            *bool     `json:"isActive,omitempty"`
	Trusted             *bool     `json:"trusted,omitempty"`
	NewClientSecret     *string   `json:"newClientSecret,omitempty"` // For rotating client secret
}

type ClientResponse struct {
	ID                  uuid.UUID             `json:"id"`
	Name                string                `json:"name"`
	TenantID            uuid.UUID             `json:"tenantId"`
	Type                model.ApplicationType `json:"type"`
	ClientID            string                `json:"clientId"`
	ClientSecret        string                `json:"clientSecret,omitempty"`
	AllowedCallbackURLs []string              `json:"allowedCallbackUrls"`
	AllowedOrigins      []string              `json:"allowedOrigins"`
	Trusted             bool                  `json:"trusted"`
}

func ToClientResponse(client *model.Client) *ClientResponse {
	return &ClientResponse{
		ID:                  client.ID,
		Name:                client.Name,
		TenantID:            client.TenantID,
		Type:                client.Type,
		ClientID:            client.ClientID,
		ClientSecret:        client.ClientSecret, // Only populated on creation
		AllowedCallbackURLs: client.AllowedCallbackURLs,
		AllowedOrigins:      client.AllowedOrigins,
		Trusted:             client.Trusted,
	}
}

func ToClientResponseList(clients []*model.Client) []*ClientResponse {
	res := make([]*ClientResponse, len(clients))
	for i, client := range clients {
		res[i] = ToClientResponse(client)
	}
	return res
}
