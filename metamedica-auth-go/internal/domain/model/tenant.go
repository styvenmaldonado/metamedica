package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// MFAEnforcementStatus (Value Object) define el nivel de obligatoriedad de MFA.
type MFAEnforcementStatus string

const (
	// MFAOff indica que la MFA está deshabilitada para el tenant.
	MFAOff MFAEnforcementStatus = "OFF"
	// MFAOptional indica que los usuarios pueden habilitar MFA opcionalmente.
	MFAOptional MFAEnforcementStatus = "OPTIONAL"
	// MFARequired indica que la MFA es obligatoria para todos los usuarios del tenant.
	MFARequired MFAEnforcementStatus = "REQUIRED"
)

// SecurityConfig (Value Object) define políticas de seguridad inmutables para un Tenant.
type SecurityConfig struct {
	TokenTTLSeconds         int                  `json:"token_ttl_seconds"`
	MFAEnforcementStatus    MFAEnforcementStatus `json:"mfa_enforcement_status"`
	PasswordComplexityRegex string               `json:"password_complexity_regex"`
}

// FHIRConfig (Value Object) almacena la configuración de interoperabilidad FHIR.
type FHIRConfig struct {
	FHIRBaseURL string `json:"fhir_base_url"`
}

// Tenant (Agregado Raíz) define el límite del realm y gobierna las políticas de seguridad y multitenancy.
type Tenant struct {
	// --- Identidad y Estado ---
	// ID es la clave primaria del tenant.
	ID       uuid.UUID `json:"id" dynamodbav:"ID"`
	DocType  string    `json:"doc_type" dynamodbav:"DocType"`
	Name     string    `json:"name" dynamodbav:"Name"`
	IsActive bool      `json:"is_active" dynamodbav:"IsActive"`
	Image    *string   `json:"image,omitempty" dynamodbav:"Image,omitempty"`

	// --- Configuraciones de Dominio ---
	SecurityConfig SecurityConfig `json:"security_config" dynamodbav:"SecurityConfig"`
	FHIRConfig     FHIRConfig     `json:"fhir_config" dynamodbav:"FHIRConfig"`

	// --- Relaciones y Auditoría ---
	// ClientIDsRegistered contiene los UUIDs de los clientes OAuth2/OIDC registrados en este tenant.
	ClientIDsRegistered []uuid.UUID `json:"client_ids_registered" dynamodbav:"ClientIDsRegistered,omitempty"`
	UpdatedAt           time.Time   `json:"updated_at" dynamodbav:"UpdatedAt,unixtime"`
}

// SetMFAEnforcement es un método de dominio que encapsula la lógica para cambiar la política de MFA.
// Protege las invariantes del agregado validando las transiciones de estado permitidas.
func (t *Tenant) SetMFAEnforcement(newStatus MFAEnforcementStatus) error {
	// Aquí se implementaría la lógica de validación.
	// Por ejemplo, podría no ser válido pasar de REQUIRED a OFF directamente.
	// Por ahora, aceptamos cualquier transición válida.
	switch newStatus {
	case MFAOff, MFAOptional, MFARequired:
		t.SecurityConfig.MFAEnforcementStatus = newStatus
		t.UpdatedAt = time.Now().UTC()
		return nil
	default:
		// Se podría usar un error de dominio personalizado.
		return fmt.Errorf("invalid MFA enforcement status: %s", newStatus)
	}
}

/*
Eventos de Dominio (a ser implementados en la capa de aplicación/infraestructura):

// TenantProvisionedEvent se emite cuando un nuevo Tenant es creado y configurado.
type TenantProvisionedEvent struct {
	TenantID  string
	Name      string
	OccurredAt time.Time
}

// TenantPolicyUpdatedEvent se emite cuando una política de seguridad o configuración crítica del Tenant cambia.
type TenantPolicyUpdatedEvent struct {
	TenantID     string
	UpdatedFields []string // e.g., ["security_config.mfa_enforcement_status"]
	OccurredAt   time.Time
}
*/
