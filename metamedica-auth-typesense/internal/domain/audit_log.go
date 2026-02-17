package domain

import (
	"time"
)

// AuditLog represents the audit log structure synced from Auth service
type AuditLog struct {
	ID         string                 `json:"id"`
	TenantID   string                 `json:"tenant_id"`
	Timestamp  time.Time              `json:"timestamp"`
	ActorID    string                 `json:"actor_id"`
	ActorType  string                 `json:"actor_type"`
	Action     string                 `json:"action"`
	TargetID   string                 `json:"target_id,omitempty"`
	TargetType string                 `json:"target_type,omitempty"`
	SourceIP   string                 `json:"source_ip,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

type AuditLogCreatedEventDetail struct {
	AuditLog AuditLog `json:"audit_log"`
}

// UnmarshalJSON for AuditLog to handle potential timestamp format issues if needed,
// but standard unmarshal should work if RFC3339 is used.
