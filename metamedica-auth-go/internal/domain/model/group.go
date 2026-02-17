package model

import (
	"time"

	"github.com/google/uuid"
)

// Group represents a collection of users within a tenant.
type Group struct {
	// Identidad y Pertenencia (PK)
	ID       uuid.UUID `json:"id" dynamodbav:"ID"`
	TenantID uuid.UUID `json:"tenant_id" dynamodbav:"TenantID"`

	// Metadatos
	Name        string `json:"name" dynamodbav:"Name"`
	Description string `json:"description" dynamodbav:"Description"`

	// Tiempos
	CreatedAt time.Time `json:"created_at" dynamodbav:"CreatedAt"`
	UpdatedAt time.Time `json:"updated_at" dynamodbav:"UpdatedAt"`
}
