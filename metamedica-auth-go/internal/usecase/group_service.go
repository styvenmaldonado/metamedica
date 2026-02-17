package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

type groupService struct {
	uowFactory     repository.UnitOfWorkFactory
	eventPublisher EventPublisher
	masterTenantID string
}

func NewGroupService(uowFactory repository.UnitOfWorkFactory, eventPublisher EventPublisher, masterTenantID string) GroupService {
	return &groupService{
		uowFactory:     uowFactory,
		eventPublisher: eventPublisher,
		masterTenantID: masterTenantID,
	}
}

func (s *groupService) CreateGroup(ctx context.Context, params CreateGroupParams) (*model.Group, error) {
	// Enforce strict multi-tenancy
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != params.TenantID {
		return nil, apperror.NewAppError(fmt.Errorf("access denied to tenant %s", params.TenantID), apperror.ErrCodeForbidden)
	}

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
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	group := &model.Group{
		ID:          uuid.New(),
		TenantID:    params.TenantID,
		Name:        params.Name,
		Description: params.Description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := uow.Groups().Create(txCtx, group); err != nil {
		if errors.Is(err, fmt.Errorf("already exists")) || (err != nil && (strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already taken"))) {
			return nil, apperror.NewAppError(err, apperror.ErrCodeGroupExists)
		}
		return nil, apperror.NewAppError(err, apperror.ErrCodeDBSave)
	}

	// Publish GroupCreated event
	if err := s.eventPublisher.Publish(
		txCtx,
		uow,
		group.ID,
		"Group",
		"GroupCreated",
		group,
	); err != nil {
		return nil, err
	}

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	return group, nil
}

func (s *groupService) GetGroup(ctx context.Context, tenantID, groupID uuid.UUID) (*model.Group, error) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	group, err := uow.Groups().FindByID(txCtx, tenantID, groupID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if group == nil {
		return nil, apperror.NewAppError(fmt.Errorf("group with ID %s not found for tenant %s", groupID, tenantID), apperror.ErrCodeGroupNotFound)
	}
	return group, nil
}

func (s *groupService) ListGroups(ctx context.Context, tenantID uuid.UUID) ([]*model.Group, error) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	groups, err := uow.Groups().FindByTenantID(txCtx, tenantID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	return groups, nil
}

func (s *groupService) UpdateGroup(ctx context.Context, params UpdateGroupParams) (*model.Group, error) {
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
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	group, err := uow.Groups().FindByID(txCtx, params.TenantID, params.GroupID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if group == nil {
		return nil, apperror.NewAppError(fmt.Errorf("group with ID %s not found for tenant %s", params.GroupID, params.TenantID), apperror.ErrCodeGroupNotFound)
	}

	log.Printf("Service: UpdateGroup - Before update: GroupID=%s, UpdatedAt=%v", group.ID, group.UpdatedAt)

	group.Name = params.Name
	group.Description = params.Description
	group.UpdatedAt = time.Now().UTC()

	log.Printf("Service: UpdateGroup - After update (before repo.Update): GroupID=%s, UpdatedAt=%v", group.ID, group.UpdatedAt)

	if err := uow.Groups().Update(txCtx, group); err != nil {
		if strings.Contains(err.Error(), "not found to update") {
			return nil, apperror.NewAppError(err, apperror.ErrCodeGroupNotFound)
		}
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}

	// Publish GroupUpdated event
	if err := s.eventPublisher.Publish(
		txCtx,
		uow,
		group.ID,
		"Group",
		"GroupUpdated",
		group,
	); err != nil {
		return nil, err
	}

	log.Printf("Service: UpdateGroup - After repo.Update (before return): GroupID=%s, UpdatedAt=%v", group.ID, group.UpdatedAt)

	if err := uow.Commit(txCtx); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	return group, nil
}

func (s *groupService) DeleteGroup(ctx context.Context, tenantID, groupID uuid.UUID) error {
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
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	if err := uow.Groups().Delete(txCtx, tenantID, groupID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			return apperror.NewAppError(err, apperror.ErrCodeGroupNotFound)
		}
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}

	// Publish GroupDeleted event
	if err := s.eventPublisher.Publish(
		txCtx,
		uow,
		groupID,
		"Group",
		"GroupDeleted",
		map[string]uuid.UUID{"tenantId": tenantID, "groupId": groupID},
	); err != nil {
		return err
	}

	if err := uow.Commit(txCtx); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	return nil
}
