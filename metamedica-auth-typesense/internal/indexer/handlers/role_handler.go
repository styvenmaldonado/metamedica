package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type RoleEventHandler struct {
	client *typesense.Client
}

func NewRoleEventHandler(client *typesense.Client) *RoleEventHandler {
	return &RoleEventHandler{client: client}
}

func (h *RoleEventHandler) CanHandle(eventType string) bool {
	switch eventType {
	case "RoleCreated", "RoleUpdated", "RoleDeleted":
		return true
	default:
		return false
	}
}

func (h *RoleEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	switch envelope.DetailType {
	case "RoleCreated", "RoleUpdated":
		log.Printf("Event Received: %s", envelope.DetailType)
		log.Printf("DEBUG: Raw Detail: %s", string(envelope.Detail))
		var detail domain.RoleEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal %s detail: %w", envelope.DetailType, err)
		}

		// Fallback for Flat PascalCase events (Legacy/External Producer)
		if detail.Role.ID == "" {
			var flatRole struct {
				ID          string   `json:"ID"`
				Name        string   `json:"Name"`
				Description string   `json:"Description"`
				TenantID    string   `json:"TenantID"`
				Permissions []string `json:"Permissions"`
			}
			if err := json.Unmarshal(envelope.Detail, &flatRole); err == nil && flatRole.ID != "" {
				log.Printf("Detected Flat/PascalCase Format for role %s", flatRole.ID)
				detail.Role.ID = flatRole.ID
				detail.Role.Name = flatRole.Name
				detail.Role.Description = flatRole.Description
				detail.Role.TenantID = flatRole.TenantID
				detail.Role.Permissions = flatRole.Permissions
			}
		}

		return h.upsertRole(ctx, detail.Role)

	case "RoleDeleted":
		log.Printf("Event Received: %s", envelope.DetailType)
		var detail domain.RoleDeletedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal RoleDeleted detail: %w", err)
		}
		return h.deleteRole(ctx, detail.RoleID)

	default:
		return fmt.Errorf("unexpected event type for RoleEventHandler: %s", envelope.DetailType)
	}
}

func (h *RoleEventHandler) upsertRole(ctx context.Context, role domain.Role) error {
	tenantID := role.TenantID
	if tenantID == "" {
		tenantID = "global"
	}

	roleMap := map[string]interface{}{
		"id":          role.ID,
		"name":        role.Name,
		"description": role.Description,
		"tenant_id":   tenantID,
		"permissions": role.Permissions,
	}

	_, err := h.client.Collection("roles").Documents().Upsert(ctx, roleMap)
	if err != nil {
		log.Printf("Failed to save Role %s to Typesense: %v", role.ID, err)
		return fmt.Errorf("failed to upsert role to typesense: %w", err)
	}
	log.Printf("CONFIRMATION: Role %s saved to Typesense successfully.", role.ID)
	return nil
}

func (h *RoleEventHandler) deleteRole(ctx context.Context, roleID string) error {
	_, err := h.client.Collection("roles").Document(roleID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete role %s from typesense: %w", roleID, err)
	}
	log.Printf("Successfully deleted role %s", roleID)
	return nil
}
