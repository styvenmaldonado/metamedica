package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type RoleSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type GroupSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// CreateUserRequest represents the request body for creating a new user.
type CreateUserRequest struct {
	Email string `json:"email"`

	TenantID  string `json:"tenant_id"` // Assuming TenantID is passed as string and converted to UUID
	LastName  string `json:"last_name"`
	FirstName string `json:"first_name"`
}

// UpdateUserRequest represents the request body for updating user profile information.
type UpdateUserRequest struct {
	Email     *string `json:"email,omitempty"`
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Status    string  `json:"status,omitempty"`
	// Add other updatable fields here
}

// UserResponse represents the response body for a user.
type UserResponse struct {
	ID                      uuid.UUID         `json:"id"`
	TenantID                uuid.UUID         `json:"tenant_id"`
	FirstName               string            `json:"first_name"`
	LastName                string            `json:"last_name"`
	Email                   string            `json:"email"`
	IsEmailVerified         bool              `json:"is_email_verified"`
	IsEnabled               bool              `json:"is_enabled"`
	Status                  string            `json:"status"`
	IsSuperAdmin            bool              `json:"is_super_admin"`
	FHIRUserReference       string            `json:"fhir_user_reference"`
	PrimaryOrgUnitReference string            `json:"primary_org_unit_reference"`
	Roles                   []RoleSummary     `json:"roles"`
	Groups                  []GroupSummary    `json:"groups"`
	MFAFactors              []model.MFAFactor `json:"mfa_factors"`
	LastLoginAt             *time.Time        `json:"last_login_at,omitempty"`
	CreatedAt               time.Time         `json:"created_at"`
	UpdatedAt               time.Time         `json:"updated_at"`
}

// ChangeUserStatusRequest represents the request body for changing user status.
type ChangeUserStatusRequest struct {
	IsEnabled bool `json:"is_enabled"`
}

// UpdateUserABACReferenceRequest represents the request body for updating ABAC reference.
type UpdateUserABACReferenceRequest struct {
	Reference string `json:"reference"`
}

// RequestPasswordResetRequest represents the request body for requesting password reset.
type RequestPasswordResetRequest struct {
	Email string `json:"email"`
}

// CompletePasswordResetRequest represents the request body for completing password reset.
type CompletePasswordResetRequest struct {
	Email       string `json:"email"`
	Token       string `json:"token"`
	OTP         string `json:"otp,omitempty"` // Deprecated: use Token
	NewPassword string `json:"new_password"`
}

// SetupPasswordRequest represents the request body for setting up the password via magic link.
type SetupPasswordRequest struct {
	Token       string `json:"token"`
	Email       string `json:"email"`
	NewPassword string `json:"new_password"`
}

// EnrollMFARequest represents the request body for enrolling an MFA factor, typically
// when an external system provides the secret key. This DTO is deprecated in favor
// of the two-step initiate/complete enrollment flow for server-generated secrets.
type EnrollMFARequest struct {
	Type               string `json:"type"`
	SecretKeyEncrypted string `json:"secret_key_encrypted"`
	IsVerified         bool   `json:"is_verified"`
}

// DeregisterMFARequest represents the request body for deregistering an MFA factor.
// This might be inferred from the URL path, but a request body could also contain more details.
// For now, assuming type is from path.
type DeregisterMFARequest struct {
	Type string `json:"type"` // Just for consistency, though likely from URL
}

// InitiateMFAEnrollmentResponse represents the response body for initiating an MFA enrollment.
// It provides the secret key and provisioning details for the user to configure their authenticator app.
type InitiateMFAEnrollmentResponse struct {
	Type               string `json:"type"`                 // e.g., "TOTP"
	SecretKey          string `json:"secret_key"`           // The raw, unencrypted secret key (Base32 encoded)
	QRCodeImageURL     string `json:"qr_code_image_url"`    // Data URL for the QR code image (PNG, base64 encoded)
	OTPProvisioningURI string `json:"otp_provisioning_uri"` // otpauth:// URI for direct app setup
}

// CompleteMFAEnrollmentRequest represents the request body for completing an MFA enrollment.
// It contains the verification code provided by the user from their authenticator app.
type CompleteMFAEnrollmentRequest struct {
	Type             string `json:"type"`              // e.g., "TOTP"
	VerificationCode string `json:"verification_code"` // The current TOTP code from the authenticator app
}

// RoleAssignmentRequest represents the request body for assigning a role to a user.
type RoleAssignmentRequest struct {
	RoleID uuid.UUID `json:"role_id"`
}

// GroupAssignmentRequest represents the request body for assigning a group to a user.
type GroupAssignmentRequest struct {
	GroupID uuid.UUID `json:"group_id"`
}
