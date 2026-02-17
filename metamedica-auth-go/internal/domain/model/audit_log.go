package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/domain"
)

// AuditAction representa el tipo de acción que se está auditando.
type AuditAction string

// Enumeración de acciones de auditoría para consistencia.
const (
	// Acciones de Usuario
	UserLoginSuccess           AuditAction = "USER_LOGIN_SUCCESS"
	UserLoginFailure           AuditAction = "USER_LOGIN_FAILURE"
	UserCreated                AuditAction = "USER_CREATED"
	UserStatusChanged          AuditAction = "USER_STATUS_CHANGED"
	UserAbacReferenceUpdated   AuditAction = "USER_ABAC_REFERENCE_UPDATED"
	UserMfaEnrolled            AuditAction = "USER_MFA_ENROLLED"
	UserMfaDeregistered        AuditAction = "USER_MFA_DEREGISTERED"
	UserDeleted                AuditAction = "USER_DELETED"
	UserPasswordChanged        AuditAction = "USER_PASSWORD_CHANGED"
	UserMfaChallenge           AuditAction = "USER_MFA_CHALLENGE"
	UserEmailChanged           AuditAction = "USER_EMAIL_CHANGED"
	UserPersonalInfoUpdated    AuditAction = "USER_PERSONAL_INFO_UPDATED"
	UserPasswordResetRequested AuditAction = "USER_PASSWORD_RESET_REQUESTED"

	// Acciones de Token
	TokenIssued        AuditAction = "TOKEN_ISSUED"
	TokenRefreshed     AuditAction = "TOKEN_REFRESHED"
	TokenIntrospection AuditAction = "TOKEN_INTROSPECTION"
	TokenRevoked       AuditAction = "TOKEN_REVOKED"

	// Acciones de Tenant
	TenantCreated          AuditAction = "TENANT_CREATED"
	TenantPolicyUpdated    AuditAction = "TENANT_POLICY_UPDATED"
	TenantMfaPolicyUpdated AuditAction = "TENANT_MFA_POLICY_UPDATED"
	TenantStatusChanged    AuditAction = "TENANT_STATUS_CHANGED"
	TenantDeleted          AuditAction = "TENANT_DELETED"

	// Acciones de Cliente y Alcance
	ClientCreated       AuditAction = "CLIENT_CREATED"
	ClientUpdated       AuditAction = "CLIENT_UPDATED"
	ClientDeleted       AuditAction = "CLIENT_DELETED"
	ClientSecretChanged AuditAction = "CLIENT_SECRET_CHANGED"
	ClientStatusChanged AuditAction = "CLIENT_SECRET_CHANGED"
	ConsentGranted      AuditAction = "CONSENT_GRANTED"

	// Acciones administrativas
	RoleAssignedToUser   AuditAction = "ROLE_ASSIGNED_TO_USER"
	RoleRemovedFromUser  AuditAction = "ROLE_REMOVED_FROM_USER"
	GroupAssignedToUser  AuditAction = "GROUP_ASSIGNED_TO_USER"
	GroupRemovedFromUser AuditAction = "GROUP_REMOVED_FROM_USER"
)

// AuditLog es la estructura inmutable que representa una entrada en el log de auditoría.
// It includes a custom MarshalJSON method to enforce security policies.
type AuditLog struct {
	ID         string                 `json:"id" dynamodbav:"ID"`
	TenantID   string                 `json:"tenant_id" dynamodbav:"TenantID"`
	Timestamp  time.Time              `json:"timestamp" dynamodbav:"Timestamp"`
	ActorID    string                 `json:"actor_id" dynamodbav:"ActorID"`
	ActorType  domain.ActorType       `json:"actor_type" dynamodbav:"ActorType"`
	Action     AuditAction            `json:"action" dynamodbav:"Action"`
	TargetID   string                 `json:"target_id,omitempty" dynamodbav:"TargetID,omitempty"`
	TargetType string                 `json:"target_type,omitempty" dynamodbav:"TargetType,omitempty"`
	SourceIP   string                 `json:"source_ip,omitempty" dynamodbav:"SourceIP,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty" dynamodbav:"Details,omitempty"`
	Signature  string                 `json:"signature,omitempty" dynamodbav:"Signature,omitempty"`
}

// CanonicalString returns a stable, ordered string representation of the log's core fields for signing.
// The signature field itself is excluded from the canonical string.
func (a *AuditLog) CanonicalString() string {
	// The format must be stable. Fields are explicitly chosen and ordered.
	// Timestamp is formatted to RFC3339Nano for consistent representation.
	return fmt.Sprintf(
		"%s|%s|%s|%s|%s|%s|%s|%s|%s",
		a.ID,
		a.TenantID,
		a.Timestamp.Format(time.RFC3339Nano),
		a.ActorID,
		a.ActorType,
		a.Action,
		a.TargetID,
		a.TargetType,
		a.SourceIP,
	)
}

var sensitiveKeys = []string{"password", "token", "secret", "apikey", "authorization"}

// MarshalJSON implements a custom JSON marshaller for the AuditLog struct.
// It automatically removes sensitive keys from the 'Details' map to prevent
// accidental logging of credentials or other secrets.
func (a *AuditLog) MarshalJSON() ([]byte, error) {
	// Create a copy of the details map to filter.
	filteredDetails := make(map[string]interface{}, len(a.Details))
	for k, v := range a.Details {
		filteredDetails[k] = v
	}

	// Remove sensitive keys, checking in a case-insensitive manner.
	for k := range filteredDetails {
		lowerKey := strings.ToLower(k)
		for _, sensitiveKey := range sensitiveKeys {
			if strings.Contains(lowerKey, sensitiveKey) {
				delete(filteredDetails, k)
				break // Move to the next key in details
			}
		}
	}

	// Use an alias type to avoid an infinite recursion loop with json.Marshal.
	type Alias AuditLog
	return json.Marshal(&struct {
		*Alias
		Details map[string]interface{} `json:"details,omitempty"`
	}{
		Alias:   (*Alias)(a),
		Details: filteredDetails,
	})
}
