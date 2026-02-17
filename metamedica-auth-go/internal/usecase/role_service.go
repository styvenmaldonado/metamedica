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

type roleService struct {
	uowFactory     repository.UnitOfWorkFactory
	eventPublisher EventPublisher
	masterTenantID string
}

func NewRoleService(uowFactory repository.UnitOfWorkFactory, eventPublisher EventPublisher, masterTenantID string) RoleUseCase {
	return &roleService{
		uowFactory:     uowFactory,
		eventPublisher: eventPublisher,
		masterTenantID: masterTenantID,
	}
}

func (s *roleService) CreateRole(ctx context.Context, tenantID uuid.UUID, name, description string, permissions []string) (createdRole *model.Role, appErr *apperror.AppError) {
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

	// Enforce strict multi-tenancy
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != tenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied to tenant %s", tenantID), apperror.ErrCodeForbidden)
		return
	}

	role, err := model.NewRole(tenantID, name, description, permissions)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeValidation)
		return
	}

	if err := uow.Roles().Save(txCtx, role); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// Publicar RoleCreated event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		role.ID,
		"Role",
		"RoleCreated",
		role,
	); appErr != nil {
		return
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	return role, nil
}

func (s *roleService) CreateRoleWithID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID, name, description string, permissions []string) (createdRole *model.Role, appErr *apperror.AppError) {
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

	// Enforce strict multi-tenancy
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != tenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied to tenant %s", tenantID), apperror.ErrCodeForbidden)
		return
	}

	role, err := model.NewRoleWithID(id, tenantID, name, description, permissions)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeValidation)
		return
	}

	if err := uow.Roles().Save(txCtx, role); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// Publish RoleCreated event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		role.ID,
		"Role",
		"RoleCreated",
		role,
	); appErr != nil {
		return
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	return role, nil
}

func (s *roleService) GetRole(ctx context.Context, id uuid.UUID) (role *model.Role, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	role, err = uow.Roles().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if role == nil {
		appErr = apperror.NewAppError(fmt.Errorf("role with id %s not found", id), apperror.ErrCodeRoleNotFound)
		return
	}

	return role, nil
}

func (s *roleService) UpdateRoleMetadata(ctx context.Context, id uuid.UUID, name, description string) (updatedRole *model.Role, appErr *apperror.AppError) {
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

	role, err := uow.Roles().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	// Publicar RoleUpdated event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		role.ID,
		"Role",
		"RoleUpdated",
		role,
	); appErr != nil {
		return
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	return role, nil
}

func (s *roleService) UpdateRolePermissions(ctx context.Context, id uuid.UUID, permissions []string) (updatedRole *model.Role, appErr *apperror.AppError) {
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

	role, err := uow.Roles().GetByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if role == nil {
		appErr = apperror.NewAppError(fmt.Errorf("role with id %s not found", id), apperror.ErrCodeRoleNotFound)
		return
	}

	role.Permissions = permissions
	role.UpdatedAt = time.Now().UTC()

	if err := uow.Roles().Save(txCtx, role); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// Publicar RoleUpdated event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		role.ID,
		"Role",
		"RoleUpdated",
		role,
	); appErr != nil {
		return
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	return role, nil
}

func (s *roleService) UpdateRole(ctx context.Context, role *model.Role) *apperror.AppError {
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
		} else if err != nil { // err here refers to the return value of New/Start if they were named in return, but they act locally. Need to check if panic happened.
			// Logic here is tricky with named returns.
			_ = uow.Rollback(txCtx)
		}
	}()
	// Note: defer error handling in previous methods uses named return `appErr`.
	// Here we return *apperror.AppError directly.
	// But we can just use simple defer rollback because we commit at the end.

	// Enforce strict multi-tenancy
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != role.TenantID {
		return apperror.NewAppError(fmt.Errorf("access denied to tenant %s", role.TenantID), apperror.ErrCodeForbidden)
	}

	role.UpdatedAt = time.Now().UTC()

	if err := uow.Roles().Save(txCtx, role); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeDBSave)
	}

	// Publicar RoleUpdated event
	// CRITICAL: role.TenantID is now correct in the object
	if appErr := s.eventPublisher.Publish(
		txCtx,
		uow,
		role.ID,
		"Role",
		"RoleUpdated",
		role,
	); appErr != nil {
		_ = uow.Rollback(txCtx)
		return appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	return nil
}

func (s *roleService) DeleteRole(ctx context.Context, id uuid.UUID) (appErr *apperror.AppError) {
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

	// We should check if there are any users with this role before deleting.
	// This check is not implemented yet.
	count, err := uow.Roles().CountUsersByRoleID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if count > 0 {
		appErr = apperror.NewAppError(fmt.Errorf("role with id %s is in use", id), apperror.ErrCodeRoleInUse)
		return
	}

	if err := uow.Roles().Delete(txCtx, id); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBDelete)
		return
	}

	// Publicar RoleDeleted event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		"Role",
		"RoleDeleted",
		map[string]uuid.UUID{"id": id},
	); appErr != nil {
		return
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	return nil
}

func (s *roleService) GetRolesByTenant(ctx context.Context, tenantID uuid.UUID) (roles []*model.Role, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	// Access Control: Ensure actor belongs to tenant or is System/SuperAdmin
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != tenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied to tenant %s", tenantID), apperror.ErrCodeForbidden)
		return
	}

	roles, err = uow.Roles().GetByTenantID(txCtx, tenantID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}

	return roles, nil
}
