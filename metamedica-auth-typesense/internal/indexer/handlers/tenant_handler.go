package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type TenantEventHandler struct {
	client *typesense.Client
}

func NewTenantEventHandler(client *typesense.Client) *TenantEventHandler {
	return &TenantEventHandler{client: client}
}

func (h *TenantEventHandler) CanHandle(eventType string) bool {
	switch eventType {
	case "TenantProvisioned",
		"TenantPolicyUpdated",
		"TenantStatusChanged",
		"TenantDeleted":
		return true
	default:
		return false
	}
}

func (h *TenantEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	switch envelope.DetailType {
	case "TenantProvisioned", "TenantPolicyUpdated", "TenantStatusChanged":
		log.Printf("Event Received: %s", envelope.DetailType)

		var detail domain.TenantEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			// Fallback: try unmarshaling directly to Tenant
			var tenant domain.Tenant
			if err2 := json.Unmarshal(envelope.Detail, &tenant); err2 == nil && tenant.ID != "" {
				return h.upsertTenant(ctx, tenant)
			}
			return fmt.Errorf("failed to unmarshal %s detail: %w", envelope.DetailType, err)
		}
		return h.upsertTenant(ctx, detail.Tenant)

	case "TenantDeleted":
		log.Printf("DEBUG: Raw TenantDeleted Detail: %s", string(envelope.Detail))
		var detail domain.TenantDeletedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal TenantDeleted detail: %w", err)
		}
		log.Printf("DEBUG: Unmarshaled TenantDeleted ID: '%s'", detail.TenantID)
		return h.deleteTenant(ctx, detail.TenantID)

	default:
		return fmt.Errorf("unexpected event type for TenantEventHandler: %s", envelope.DetailType)
	}
}

func (h *TenantEventHandler) upsertTenant(ctx context.Context, tenant domain.Tenant) error {
	tenantMap := map[string]interface{}{
		"id":              tenant.ID,
		"name":            tenant.Name,
		"is_active":       tenant.IsActive,
		"security_config": tenant.SecurityConfig,
		"fhir_config":     tenant.FHIRConfig,
	}

	_, err := h.client.Collection("tenants").Documents().Upsert(ctx, tenantMap)
	if err != nil {
		log.Printf("Failed to save Tenant %s to Typesense: %v", tenant.ID, err)
		return fmt.Errorf("failed to upsert tenant to typesense: %w", err)
	}
	log.Printf("CONFIRMATION: Tenant %s saved to Typesense successfully.", tenant.ID)
	return nil
}

func (h *TenantEventHandler) deleteTenant(ctx context.Context, tenantID string) error {
	if tenantID == "" {
		return fmt.Errorf("cannot delete tenant: ID is empty")
	}
	_, err := h.client.Collection("tenants").Document(tenantID).Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete tenant %s from typesense: %w", tenantID, err)
	}
	log.Printf("Successfully deleted tenant %s", tenantID)
	return nil
}
