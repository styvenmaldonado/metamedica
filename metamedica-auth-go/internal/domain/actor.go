package domain

import "github.com/google/uuid"

// ActorType define quién o qué realizó la acción.
type ActorType string

const (
	ActorUser   ActorType = "USER"
	ActorClient ActorType = "CLIENT"
	ActorSystem ActorType = "SYSTEM" // Para procesos internos
)

// Actor represents the entity performing an action in the system.
type Actor struct {
	ID       string
	Type     ActorType
	TenantID uuid.UUID
}
