package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// TenantRepository define el contrato para la persistencia de los agregados Tenant.
// Es un puerto en la arquitectura hexagonal, permitiendo que la implementación de la
// base de datos (DynamoDB, Couchbase, etc.) se conecte al dominio.
type TenantRepository interface {
	// GetByID recupera un Tenant por su clave primaria.
	// Se espera una operación de Key-Value lookup, altamente optimizada.
	GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)

	// GetByName recupera un Tenant por su nombre único.
	// Requiere un índice secundario para una búsqueda eficiente.
	GetByName(ctx context.Context, name string) (*model.Tenant, error)

	// Save persiste el estado completo del agregado Tenant.
	// Debe ser una operación "upsert" (crear si no existe, actualizar si existe).
	// Esta operación es fundamental para las mutaciones y debe ser transaccional.
	Save(ctx context.Context, tenant *model.Tenant) error

	// Delete elimina un Tenant por su ID.
	Delete(ctx context.Context, id uuid.UUID) error
}

// TenantRepositoryUoW extiende el repositorio base para operar dentro de una Unidad de Trabajo.
type TenantRepositoryUoW interface {
	TenantRepository
	// Aquí se podrían añadir métodos específicos de la UoW si fueran necesarios.
}
