package model

import (
	"time"

	"github.com/google/uuid"
)

// Role es la Raíz del Agregado de Autorización.
type Role struct {
	// Identidad y Pertenencia (PK)
	ID          uuid.UUID `json:"id" dynamodbav:"ID"`
	TenantID    uuid.UUID `json:"tenant_id" dynamodbav:"TenantID"`
	Name        string    `json:"name" dynamodbav:"Name"`
	Description string    `json:"description" dynamodbav:"Description"`

	// Lista de Permisos (Scopes) - CRÍTICO
	Permissions []string `json:"permissions" dynamodbav:"Permissions"`

	// Tiempos
	CreatedAt time.Time `json:"created_at" dynamodbav:"CreatedAt"`
	UpdatedAt time.Time `json:"updated_at" dynamodbav:"UpdatedAt"`
}

// NewRole creates a new Role instance.
func NewRole(tenantID uuid.UUID, name, description string, permissions []string) (*Role, error) {
	now := time.Now().UTC()
	return &Role{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Name:        name,
		Description: description,
		Permissions: permissions,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// NewRoleWithID creates a new Role instance with a specific ID.
func NewRoleWithID(id uuid.UUID, tenantID uuid.UUID, name, description string, permissions []string) (*Role, error) {
	now := time.Now().UTC()
	return &Role{
		ID:          id,
		TenantID:    tenantID,
		Name:        name,
		Description: description,
		Permissions: permissions,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// UpdatePermissions es un MÉTODO DE DOMINIO que aplica la regla de negocio.
// La Capa de Aplicación se asegura de que los nuevos scopes sean válidos (sintaxis FHIR).
func (r *Role) UpdatePermissions(newPermissions []string) {
	r.Permissions = newPermissions
	r.UpdatedAt = time.Now()
}

// Rename actualiza el nombre del rol.
func (r *Role) Rename(newName string) {
	if r.Name != newName {
		r.Name = newName
		r.UpdatedAt = time.Now()
	}
}
