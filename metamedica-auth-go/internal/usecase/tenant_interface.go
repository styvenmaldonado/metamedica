package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// UpdateTenantPolicyDTO es el DTO para el caso de uso UpdateTenantPolicy.
// Contiene los campos que se pueden actualizar. Se usan punteros para
// poder diferenciar entre un valor cero y un campo no proporcionado.
type UpdateTenantPolicyDTO struct {
	Name                    *string
	FHIRBaseURL             *string
	TokenTTLSeconds         *int
	PasswordComplexityRegex *string
}

// TenantUseCase define la interfaz para los casos de uso relacionados con el Tenant.
// Es el punto de entrada principal para la lógica de negocio del dominio Tenant.
type TenantUseCase interface {
	// ProvisionTenant crea una nueva entidad Tenant con configuraciones iniciales y
	// publica un evento de dominio para notificar a otros servicios.
	ProvisionTenant(ctx context.Context, tenant *model.Tenant) (*model.Tenant, *apperror.AppError)

	// GetTenantByID obtiene la entidad Tenant por su ID.
	GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, *apperror.AppError)

	// GetTenantByName obtiene la entidad Tenant por su nombre.
	GetTenantByName(ctx context.Context, name string) (*model.Tenant, *apperror.AppError)

	// UpdateTenantPolicy actualiza las políticas generales de un Tenant,
	// como la configuración FHIR o la complejidad de la contraseña.
	// Publica un evento de dominio para notificar el cambio.
	UpdateTenantPolicy(ctx context.Context, id uuid.UUID, dto UpdateTenantPolicyDTO) (*model.Tenant, *apperror.AppError)

	// UpdateTenantMFAPolicy actualiza específicamente la política de MFA de un Tenant.
	// Valida la transición de estado y publica un evento de dominio.
	UpdateTenantMFAPolicy(ctx context.Context, id uuid.UUID, status model.MFAEnforcementStatus) (*model.Tenant, *apperror.AppError)

	// ChangeTenantStatus activa o desactiva lógicamente un Tenant.
	// Si se desactiva, dispara un evento crítico para la revocación masiva de sesiones.
	ChangeTenantStatus(ctx context.Context, id uuid.UUID, isActive bool) (*model.Tenant, *apperror.AppError)

	// DeleteTenant elimina un Tenant por su ID.
	// Operación restringida solo al Master Tenant.
	DeleteTenant(ctx context.Context, id uuid.UUID) *apperror.AppError
}
