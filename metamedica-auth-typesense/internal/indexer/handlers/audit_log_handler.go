package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type AuditLogEventHandler struct {
	client *typesense.Client
}

func NewAuditLogEventHandler(client *typesense.Client) *AuditLogEventHandler {
	return &AuditLogEventHandler{client: client}
}

func (h *AuditLogEventHandler) CanHandle(eventType string) bool {
	return eventType == "audit.log.created" || eventType == "AUDIT_LOG_CREATED"
}

func (h *AuditLogEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	if !h.CanHandle(envelope.DetailType) {
		return fmt.Errorf("unexpected event type: %s", envelope.DetailType)
	}

	var auditLog domain.AuditLog
	// The payload is the AuditLog struct directly, not wrapped.
	if err := json.Unmarshal(envelope.Detail, &auditLog); err != nil {
		return fmt.Errorf("failed to unmarshal audit log detail: %w", err)
	}

	return h.upsertAuditLog(ctx, auditLog)
}

func (h *AuditLogEventHandler) upsertAuditLog(ctx context.Context, logEntry domain.AuditLog) error {
	// Map to Typesense document
	// We flat-map details for searching? Or store as string?
	// Typesense supports nested objects or we can stringify.
	// For now, let's store details as a JSON string to avoid schema complexity
	// unless specific fields are needed. Or we can use auto-schema.

	detailsJSON, _ := json.Marshal(logEntry.Details)

	document := map[string]interface{}{
		"id":          logEntry.ID,
		"tenant_id":   logEntry.TenantID,
		"timestamp":   logEntry.Timestamp.Unix(), // sortable int64
		"actor_id":    logEntry.ActorID,
		"actor_type":  logEntry.ActorType,
		"action":      logEntry.Action,
		"target_id":   logEntry.TargetID,
		"target_type": logEntry.TargetType,
		"source_ip":   logEntry.SourceIP,
		"details":     string(detailsJSON),
		"created_at":  logEntry.Timestamp.Format(time.RFC3339), // readable
	}

	_, err := h.client.Collection("audit_logs").Documents().Upsert(ctx, document)
	if err != nil {
		return fmt.Errorf("failed to upsert audit log %s: %w", logEntry.ID, err)
	}
	log.Printf("Successfully upserted audit log %s", logEntry.ID)
	return nil
}
