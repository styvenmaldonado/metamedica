package domain

import "time"

// MFAEnforcementStatus defines the MFA requirement level
type MFAEnforcementStatus string

const (
	MFAOff      MFAEnforcementStatus = "OFF"
	MFAOptional MFAEnforcementStatus = "OPTIONAL"
	MFARequired MFAEnforcementStatus = "REQUIRED"
)

// SecurityConfig defines security policies for a Tenant
type SecurityConfig struct {
	TokenTTLSeconds         int                  `json:"token_ttl_seconds"`
	MFAEnforcementStatus    MFAEnforcementStatus `json:"mfa_enforcement_status"`
	PasswordComplexityRegex string               `json:"password_complexity_regex"`
}

// FHIRConfig stores FHIR interoperability configuration
type FHIRConfig struct {
	FHIRBaseURL string `json:"fhir_base_url"`
}

// Tenant represents the tenant structure synced from Auth service
type Tenant struct {
	// --- Identidad y Estado ---
	// ID es la clave primaria del tenant.
	ID       string  `json:"id"`
	DocType  string  `json:"doc_type"` // Ayuda a identificar el tipo de documento en un diseño de tabla única.
	Name     string  `json:"name"`
	IsActive bool    `json:"is_active"`
	Image    *string `json:"image"`

	// --- Configuraciones de Dominio ---
	SecurityConfig SecurityConfig `json:"security_config"`
	FHIRConfig     FHIRConfig     `json:"fhir_config"`

	// --- Relaciones y Auditoría ---
	// ClientIDsRegistered contiene los UUIDs de los clientes OAuth2/OIDC registrados en este tenant.
	ClientIDsRegistered []string  `json:"client_ids_registered"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// TenantEventDetail represents the detail payload for Tenant events
type TenantEventDetail struct {
	Tenant Tenant `json:"tenant"`
}

// TenantDeletedEventDetail is for deletion events
type TenantDeletedEventDetail struct {
	TenantID string `json:"tenant_id"`
}
