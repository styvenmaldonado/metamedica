package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type ClientEventHandler struct {
	client *typesense.Client
}

func NewClientEventHandler(client *typesense.Client) *ClientEventHandler {
	return &ClientEventHandler{client: client}
}

func (h *ClientEventHandler) CanHandle(eventType string) bool {
	switch eventType {
	case "ClientCreated", "ClientUpdated", "ClientStatusChanged", "ClientDeleted":
		return true
	// "ClientSecretChanged" is ignored for indexing as per plan
	default:
		return false
	}
}

func (h *ClientEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	switch envelope.DetailType {
	case "ClientCreated", "ClientUpdated", "ClientStatusChanged":
		log.Printf("Event Received: %s", envelope.DetailType)
		log.Printf("DEBUG: Raw Detail: %s", string(envelope.Detail))
		var detail domain.ClientEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal %s detail: %w", envelope.DetailType, err)
		}

		// Fallback for Flat PascalCase events
		if detail.Client.ID == "" {
			var flatClient struct {
				ID       string `json:"ID"`
				ClientID string `json:"ClientID"`
				Name     string `json:"Name"`
				/* Description removed from domain */
				TenantID string `json:"TenantID"`
				IsActive bool   `json:"IsActive"`
			}
			if err := json.Unmarshal(envelope.Detail, &flatClient); err == nil && flatClient.ID != "" {
				log.Printf("Detected Flat/PascalCase Format for client %s", flatClient.ID)
				detail.Client.ID = flatClient.ID
				detail.Client.ClientID = flatClient.ClientID
				detail.Client.Name = flatClient.Name
				detail.Client.TenantID = flatClient.TenantID
				detail.Client.IsActive = flatClient.IsActive
			}
		}

		return h.upsertClient(ctx, detail.Client)

	case "ClientDeleted":
		log.Printf("Event Received: %s", envelope.DetailType)
		var detail domain.ClientDeletedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal ClientDeleted detail: %w", err)
		}
		return h.deleteClient(ctx, detail.ClientID)

	default:
		return fmt.Errorf("unexpected event type for ClientEventHandler: %s", envelope.DetailType)
	}
}

func (h *ClientEventHandler) upsertClient(ctx context.Context, client domain.Client) error {
	clientMap := map[string]interface{}{
		"id":                    client.ID,
		"client_id":             client.ClientID,
		"name":                  client.Name,
		"tenant_id":             client.TenantID,
		"type":                  client.Type,
		"allowed_callback_urls": client.AllowedCallbackURLs,
		"allowed_origins":       client.AllowedOrigins,
		"is_active":             client.IsActive,
		"trusted":               client.Trusted,
	}

	_, err := h.client.Collection("clients").Documents().Upsert(ctx, clientMap)
	if err != nil {
		log.Printf("Failed to save Client %s to Typesense: %v", client.ID, err)
		return fmt.Errorf("failed to upsert client to typesense: %w", err)
	}
	log.Printf("CONFIRMATION: Client %s saved to Typesense successfully.", client.ID)
	return nil
}

func (h *ClientEventHandler) deleteClient(ctx context.Context, clientID string) error {
	_, err := h.client.Collection("clients").Document(clientID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete client %s from typesense: %w", clientID, err)
	}
	log.Printf("Successfully deleted client %s", clientID)
	return nil
}
