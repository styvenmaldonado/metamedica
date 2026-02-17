package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// CreateTenantRequest representa el cuerpo de la solicitud para crear un nuevo tenant.
type CreateTenantRequest struct {
	Name string `json:"name"`
	// DocType string `json:"doc_type"` // DocType se asigna internamente, no en la creación
	IsActive       bool                       `json:"is_active"`
	SecurityConfig CreateTenantSecurityConfig `json:"security_config"`
	FHIRConfig     CreateTenantFHIRConfig     `json:"fhir_config"`
	// ClientIDsRegistered []string `json:"client_ids_registered"` // ClientIDsRegistered se gestiona por separado
}

// CreateTenantSecurityConfig para la creación de tenants.
type CreateTenantSecurityConfig struct {
	TokenTTLSeconds         int                        `json:"token_ttl_seconds"`
	MFAEnforcementStatus    model.MFAEnforcementStatus `json:"mfa_enforcement_status"`
	PasswordComplexityRegex string                     `json:"password_complexity_regex"`
}

// CreateTenantFHIRConfig para la creación de tenants.
type CreateTenantFHIRConfig struct {
	FHIRBaseURL string `json:"fhir_base_url"`
}

// TenantResponse representa la respuesta de un tenant.
type TenantResponse struct {
	ID                  uuid.UUID            `json:"id"`
	DocType             string               `json:"doc_type"`
	Name                string               `json:"name"`
	IsActive            bool                 `json:"is_active"`
	SecurityConfig      TenantSecurityConfig `json:"security_config"`
	FHIRConfig          TenantFHIRConfig     `json:"fhir_config"`
	ClientIDsRegistered []uuid.UUID          `json:"client_ids_registered"`
	UpdatedAt           time.Time            `json:"updated_at"`
}

// TenantSecurityConfig para la respuesta de tenants.
type TenantSecurityConfig struct {
	TokenTTLSeconds         int                        `json:"token_ttl_seconds"`
	MFAEnforcementStatus    model.MFAEnforcementStatus `json:"mfa_enforcement_status"`
	PasswordComplexityRegex string                     `json:"password_complexity_regex"`
}

// TenantFHIRConfig para la respuesta de tenants.
type TenantFHIRConfig struct {
	FHIRBaseURL string `json:"fhir_base_url"`
}

// UpdateTenantPolicyRequest representa el cuerpo de la solicitud para actualizar políticas de tenant.
type UpdateTenantPolicyRequest struct {
	Name                    *string                     `json:"name,omitempty"`
	FHIRBaseURL             *string                     `json:"fhir_base_url,omitempty"`
	TokenTTLSeconds         *int                        `json:"token_ttl_seconds,omitempty"`
	PasswordComplexityRegex *string                     `json:"password_complexity_regex,omitempty"`
	MFAEnforcementStatus    *model.MFAEnforcementStatus `json:"mfa_enforcement_status,omitempty"` // Added for direct MFA update within policy
}

// ChangeTenantStatusRequest representa el cuerpo de la solicitud para cambiar el estado de un tenant.
type ChangeTenantStatusRequest struct {
	IsActive bool `json:"is_active"`
}
