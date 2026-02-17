package domain

import (
	"encoding/json"
	"time"
)

// MFAFactor represents an MFA factor from Auth service
type MFAFactor struct {
	Type       string `json:"type"`
	IsVerified bool   `json:"is_verified"`
}

// User represents the user structure synced from Auth service
type User struct {
	ID                      string      `json:"id"`
	TenantID                string      `json:"tenant_id"`
	LastName                string      `json:"last_name"`
	FirstName               string      `json:"first_name"`
	Email                   string      `json:"email"`
	Image                   *string     `json:"image,omitempty"`
	IsEmailVerified         bool        `json:"is_email_verified"`
	IsEnabled               bool        `json:"is_enabled"`
	IsSuperAdmin            bool        `json:"is_super_admin"`
	FHIRUserReference       string      `json:"fhir_user_reference,omitempty"`
	PrimaryOrgUnitReference string      `json:"primary_org_unit_reference,omitempty"`
	RoleIDs                 []string    `json:"role_ids"`
	GroupIDs                []string    `json:"group_ids"`
	Status                  string      `json:"status"`
	MFAFactors              []MFAFactor `json:"mfa_factors"`
	MFAEnabled              bool        `json:"mfa_enabled"` // Computed/Simplified for search
	LastLoginAt             time.Time   `json:"last_login_at"`
	CreatedAt               time.Time   `json:"created_at"`
	UpdatedAt               time.Time   `json:"updated_at"`
}

// EventEnvelope matches the EventBridge event structure
type EventEnvelope struct {
	Version    string          `json:"version"`
	ID         string          `json:"id"`
	DetailType string          `json:"detail-type"`
	Source     string          `json:"source"`
	Time       time.Time       `json:"time"`
	Detail     json.RawMessage `json:"detail"`
}

type UserRegisteredEventDetail struct {
	User User `json:"user"`
}

type UserPasswordSetupCompletedEventDetail struct {
	User User `json:"user"`
}

type UserABACReferenceUpdatedEventDetail struct {
	UserID  string `json:"user_id"`
	ABACRef string `json:"abac_ref"`
}

type UserMFAEventDetail struct {
	UserID string `json:"user_id"`
}

type UserRoleEventDetail struct {
	UserID string `json:"user_id"`
	RoleID string `json:"role_id"`
}

type UserGroupEventDetail struct {
	UserID  string `json:"user_id"`
	GroupID string `json:"group_id"`
}

type UserSessionAuthorizedEventDetail struct {
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}
