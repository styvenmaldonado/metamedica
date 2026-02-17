package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type GroupEventHandler struct {
	client *typesense.Client
}

func NewGroupEventHandler(client *typesense.Client) *GroupEventHandler {
	return &GroupEventHandler{client: client}
}

func (h *GroupEventHandler) CanHandle(eventType string) bool {
	switch eventType {
	case "GroupCreated", "GroupUpdated", "GroupDeleted":
		return true
	default:
		return false
	}
}

func (h *GroupEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	switch envelope.DetailType {
	case "GroupCreated", "GroupUpdated":
		log.Printf("Event Received: %s", envelope.DetailType)
		var detail domain.GroupEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal %s detail: %w", envelope.DetailType, err)
		}

		// Fallback for Flat PascalCase events
		if detail.Group.ID == "" {
			var flatGroup struct {
				ID          string   `json:"ID"`
				Name        string   `json:"Name"`
				Description string   `json:"Description"`
				TenantID    string   `json:"TenantID"`
				UserIDs     []string `json:"UserIDs"`
			}
			if err := json.Unmarshal(envelope.Detail, &flatGroup); err == nil && flatGroup.ID != "" {
				log.Printf("Detected Flat/PascalCase Format for group %s", flatGroup.ID)
				detail.Group.ID = flatGroup.ID
				detail.Group.Name = flatGroup.Name
				detail.Group.Description = flatGroup.Description
				detail.Group.TenantID = flatGroup.TenantID
				detail.Group.UserIDs = flatGroup.UserIDs
			}
		}

		return h.upsertGroup(ctx, detail.Group)

	case "GroupDeleted":
		log.Printf("Event Received: %s", envelope.DetailType)
		var detail domain.GroupDeletedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal GroupDeleted detail: %w", err)
		}
		return h.deleteGroup(ctx, detail.GroupID)

	default:
		return fmt.Errorf("unexpected event type for GroupEventHandler: %s", envelope.DetailType)
	}
}

func (h *GroupEventHandler) upsertGroup(ctx context.Context, group domain.Group) error {
	groupMap := map[string]interface{}{
		"id":          group.ID,
		"name":        group.Name,
		"description": group.Description,
		"tenant_id":   group.TenantID,
		"user_ids":    group.UserIDs,
	}

	_, err := h.client.Collection("groups").Documents().Upsert(ctx, groupMap)
	if err != nil {
		log.Printf("Failed to save Group %s to Typesense: %v", group.ID, err)
		return fmt.Errorf("failed to upsert group to typesense: %w", err)
	}
	log.Printf("CONFIRMATION: Group %s saved to Typesense successfully.", group.ID)
	return nil
}

func (h *GroupEventHandler) deleteGroup(ctx context.Context, groupID string) error {
	_, err := h.client.Collection("groups").Document(groupID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete group %s from typesense: %w", groupID, err)
	}
	log.Printf("Successfully deleted group %s", groupID)
	return nil
}
