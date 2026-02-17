package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

const (
	// Event types for tenant domain events
	TenantProvisionedEventType   = "TenantProvisioned"
	TenantPolicyUpdatedEventType = "TenantPolicyUpdated"
	TenantStatusChangedEventType = "TenantStatusChanged"

	// Aggregate type
	TenantAggregateType = "Tenant"
)

// TenantService implementa la interfaz TenantUseCase y orquesta la lógica de negocio.
type TenantService struct {
	uowFactory     repository.UnitOfWorkFactory
	eventPublisher EventPublisher
	auditor        LogAuditorService
	masterTenantID string
}

// NewTenantService crea una nueva instancia de TenantService.
func NewTenantService(uowFactory repository.UnitOfWorkFactory, eventPublisher EventPublisher, auditor LogAuditorService, masterTenantID string) *TenantService {
	return &TenantService{
		uowFactory:     uowFactory,
		eventPublisher: eventPublisher,
		auditor:        auditor,
		masterTenantID: masterTenantID,
	}
}

// ProvisionTenant crea un nuevo Tenant y publica un evento de dominio.
func (s *TenantService) ProvisionTenant(ctx context.Context, tenant *model.Tenant) (createdTenant *model.Tenant, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// Security Check: Only Master Tenant can modify tenants (ChangeStatus)
	// For ProvisionTenant, maybe we only allow MasterTenant too?
	// Requirement: "solo los usuarios del Master Tenant pueden tenant:create, tenant:status:update..."
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied: only master tenant can provision tenants"), apperror.ErrCodeForbidden)
		return nil, appErr
	}

	if tenant.ID == uuid.Nil {
		tenant.ID = uuid.New()
	}
	tenant.UpdatedAt = time.Now().UTC()

	// 1. Persistir el nuevo agregado Tenant.
	if err := uow.Tenants().Save(txCtx, tenant); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// 1.1 Crear automáticamente el Rol "Admin" para este nuevo Tenant.
	// Esto asegura que el tenant nazca con un rol capaz de administrarlo.
	adminRole, err := model.NewRole(
		tenant.ID,
		"Admin",
		"Administrator role with full access",
		[]string{"*"}, // Wildcard permission for full access
	)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeInternal)
		return nil, appErr
	}

	if err := uow.Roles().Save(txCtx, adminRole); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// 2. Crear y publicar el evento de dominio.
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		tenant.ID,
		TenantAggregateType,
		TenantProvisionedEventType,
		map[string]interface{}{"tenant": tenant},
	); appErr != nil {
		return nil, appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	// actor already retrieved at start of function for security check
	s.auditor.NewLogEntry(ctx).
		WithTenant(tenant.ID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.TenantCreated).
		WithTarget(tenant.ID.String(), TenantAggregateType).
		Record()

	return tenant, nil
}

// GetTenantByID recupera un Tenant por su ID.
func (s *TenantService) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	// Aunque es una lectura, usamos UoW para un acceso consistente al repositorio.
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }() // Rollback es seguro para operaciones de solo lectura.

	tenant, err := uow.Tenants().GetByID(txCtx, id)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	return tenant, nil
}

// GetTenantByName recupera un Tenant por su nombre.
func (s *TenantService) GetTenantByName(ctx context.Context, name string) (*model.Tenant, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	tenant, err := uow.Tenants().GetByName(txCtx, name)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	return tenant, nil
}

// UpdateTenantPolicy actualiza las políticas generales de un Tenant.
func (s *TenantService) UpdateTenantPolicy(ctx context.Context, id uuid.UUID, dto UpdateTenantPolicyDTO) (updatedTenant *model.Tenant, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	tenant, err := uow.Tenants().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}
	if tenant == nil {
		appErr = apperror.NewAppError(fmt.Errorf("tenant with id %s not found", id), apperror.ErrCodeTenantNotFound)
		return nil, appErr
	}

	// Actualizar campos desde el DTO
	if dto.Name != nil {
		tenant.Name = *dto.Name
	}
	if dto.FHIRBaseURL != nil {
		tenant.FHIRConfig.FHIRBaseURL = *dto.FHIRBaseURL
	}
	if dto.TokenTTLSeconds != nil {
		tenant.SecurityConfig.TokenTTLSeconds = *dto.TokenTTLSeconds
	}
	if dto.PasswordComplexityRegex != nil {
		tenant.SecurityConfig.PasswordComplexityRegex = *dto.PasswordComplexityRegex
	}
	tenant.UpdatedAt = time.Now().UTC()

	if err := uow.Tenants().Save(txCtx, tenant); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// Publicar evento
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		TenantAggregateType,
		TenantPolicyUpdatedEventType,
		map[string]interface{}{"tenant": tenant},
	); appErr != nil {
		return nil, appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(tenant.ID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.TenantPolicyUpdated).
		WithTarget(tenant.ID.String(), TenantAggregateType).
		WithDetails(map[string]interface{}{"updated_fields": dto}).
		Record()

	return tenant, nil
}

// UpdateTenantMFAPolicy actualiza la política de MFA de un Tenant.
func (s *TenantService) UpdateTenantMFAPolicy(ctx context.Context, id uuid.UUID, status model.MFAEnforcementStatus) (updatedTenant *model.Tenant, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()
	tenant, err := uow.Tenants().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}
	if tenant == nil {
		appErr = apperror.NewAppError(fmt.Errorf("tenant with id %s not found", id), apperror.ErrCodeTenantNotFound)
		return nil, appErr
	}

	if err := tenant.SetMFAEnforcement(status); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeTenantInvalidMFAStatus)
		return nil, appErr
	}

	if err := uow.Tenants().Save(txCtx, tenant); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// Publicar evento
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		TenantAggregateType,
		TenantPolicyUpdatedEventType, // Note: Potentially should be a dedicated MFA event type
		map[string]interface{}{"tenant": tenant},
	); appErr != nil {
		return nil, appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(tenant.ID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.TenantMfaPolicyUpdated).
		WithTarget(tenant.ID.String(), TenantAggregateType).
		WithDetails(map[string]interface{}{"mfa_status": status}).
		Record()

	return tenant, nil
}

// ChangeTenantStatus cambia el estado de activación de un Tenant.
func (s *TenantService) ChangeTenantStatus(ctx context.Context, id uuid.UUID, isActive bool) (updatedTenant *model.Tenant, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	tenant, err := uow.Tenants().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}
	if tenant == nil {
		appErr = apperror.NewAppError(fmt.Errorf("tenant with id %s not found", id), apperror.ErrCodeTenantNotFound)
		return nil, appErr
	}

	// Security Check: Only Master Tenant can update tenant status
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied: only master tenant can update tenant status"), apperror.ErrCodeForbidden)
		return nil, appErr
	}

	tenant.IsActive = isActive
	tenant.UpdatedAt = time.Now().UTC()

	if err := uow.Tenants().Save(txCtx, tenant); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// Evento de cambio de estado
	eventType := TenantStatusChangedEventType
	payloadData := map[string]interface{}{"tenant": tenant}
	if !isActive {
		payloadData["action"] = "REVOKE_ALL_SESSIONS"
	}

	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		TenantAggregateType,
		eventType,
		payloadData,
	); appErr != nil {
		return nil, appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	// actor already retrieved
	s.auditor.NewLogEntry(ctx).
		WithTenant(tenant.ID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.TenantStatusChanged).
		WithTarget(tenant.ID.String(), TenantAggregateType).
		WithDetails(map[string]interface{}{"is_active": isActive}).
		Record()

	return tenant, nil
}

// DeleteTenant elimina un Tenant (Soft delete o hard delete según implementación).
// Requisito: Solo Master Tenant.
func (s *TenantService) DeleteTenant(ctx context.Context, id uuid.UUID) (appErr *apperror.AppError) {
	// Security Check
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID {
		return apperror.NewAppError(fmt.Errorf("access denied: only master tenant can delete tenants"), apperror.ErrCodeForbidden)
	}

	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	tenant, err := uow.Tenants().GetByID(txCtx, id)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if tenant == nil {
		return apperror.NewAppError(fmt.Errorf("tenant with id %s not found", id), apperror.ErrCodeTenantNotFound)
	}

	// Prevent deleting Master Tenant? Usually a good idea.
	if tenant.ID.String() == s.masterTenantID {
		return apperror.NewAppError(fmt.Errorf("cannot delete master tenant"), apperror.ErrCodeForbidden)
	}

	// Using Delete logic from repo
	if err := uow.Tenants().Delete(txCtx, id); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}

	// Event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		TenantAggregateType,
		"TenantDeleted", // Need constant?
		map[string]interface{}{"tenantId": id},
	); appErr != nil {
		return appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	s.auditor.NewLogEntry(ctx).
		WithTenant(tenant.ID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.TenantDeleted).
		WithTarget(tenant.ID.String(), TenantAggregateType).
		Record()

	return nil
}
