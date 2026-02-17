package usecase

import (
	"context"
	"fmt"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type clientService struct {
	uowFactory     repository.UnitOfWorkFactory
	auditor        LogAuditorService
	masterTenantID string
	tokenService   TokenService
	eventPublisher EventPublisher
}

func NewClientService(uowFactory repository.UnitOfWorkFactory, auditor LogAuditorService, masterTenantID string, tokenService TokenService, eventPublisher EventPublisher) ClientUsecase {
	return &clientService{
		uowFactory:     uowFactory,
		auditor:        auditor,
		masterTenantID: masterTenantID,
		tokenService:   tokenService,
		eventPublisher: eventPublisher,
	}
}

func (s *clientService) CreateClient(ctx context.Context, name string, tenantID uuid.UUID, appType model.ApplicationType, allowedCallbackURLs []string, trusted bool) (client *model.Client, appErr *apperror.AppError) {
	// Enforce strict multi-tenancy
	actor := domain.GetActorFromContext(ctx)
	if actor.TenantID.String() != s.masterTenantID && actor.TenantID != tenantID {
		appErr = apperror.NewAppError(fmt.Errorf("access denied to tenant %s", tenantID), apperror.ErrCodeForbidden)
		return nil, appErr
	}

	// Security: Only Master Tenant can create Trusted SPAs
	if appType == model.SPA && trusted && actor.TenantID.String() != s.masterTenantID {
		appErr = apperror.NewAppError(fmt.Errorf("only master tenant administrators can create trusted SPA clients"), apperror.ErrCodeForbidden)
		return nil, appErr
	}

	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWStart)
		return
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWStart)
		return nil, appErr
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	clientID := uuid.New().String()
	clientSecret, err := crypto.GenerateRandomString(32)
	if err != nil {
		appErr = apperror.NewAppError(fmt.Errorf("failed to generate client secret: %w", err), apperror.ErrCodeInternal)
		return nil, appErr
	}

	hashedSecret, err := bcrypt.GenerateFromPassword([]byte(clientSecret), bcrypt.DefaultCost)
	if err != nil {
		appErr = apperror.NewAppError(fmt.Errorf("failed to hash client secret: %w", err), apperror.ErrCodeInternal)
		return nil, appErr
	}

	client, err = model.NewClient(name, tenantID, appType, clientID, string(hashedSecret), trusted)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeValidation)
		return nil, appErr
	}

	client.AllowedCallbackURLs = allowedCallbackURLs
	client.ClientSecret = clientSecret

	if err := uow.Clients().Save(txCtx, client); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// Publish ClientCreated event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		client.ID,
		"Client",
		"ClientCreated",
		client,
	); appErr != nil {
		return nil, appErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return nil, appErr
	}

	return client, nil
}

func (s *clientService) GetClient(ctx context.Context, id uuid.UUID) (client *model.Client, appErr *apperror.AppError) {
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

	client, err = uow.Clients().FindByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}
	if client == nil {
		appErr = apperror.NewAppError(fmt.Errorf("client with id %s not found", id), apperror.ErrCodeClientNotFound)
		return nil, appErr
	}

	return client, nil
}

func (s *clientService) GetClientsByTenant(ctx context.Context, tenantID uuid.UUID) (clients []*model.Client, appErr *apperror.AppError) {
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

	clients, err = uow.Clients().FindByTenantID(txCtx, tenantID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}

	return clients, nil
}

func (s *clientService) DeleteClient(ctx context.Context, id uuid.UUID) (appErr *apperror.AppError) {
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

	// First, find the client to get its details for auditing
	client, err := uow.Clients().FindByID(txCtx, id)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return appErr
	}
	if client == nil {
		appErr = apperror.NewAppError(fmt.Errorf("client with id %s not found", id), apperror.ErrCodeClientNotFound)
		return appErr
	}

	if err := uow.Clients().Delete(txCtx, id); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return appErr
	}

	// Publish ClientDeleted event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		id,
		"Client",
		"ClientDeleted",
		map[string]uuid.UUID{"id": id},
	); appErr != nil {
		return appErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return appErr
	}

	// Audit the deletion
	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(client.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.ClientDeleted).
		WithTarget(client.ID.String(), "Client").
		Record()

	return nil
}

func (s *clientService) UpdateClient(ctx context.Context, id uuid.UUID, updateReq dto.UpdateClientRequest) (updatedClient *model.Client, appErr *apperror.AppError) {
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

	client, err := uow.Clients().FindByID(txCtx, id)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if client == nil {
		return nil, apperror.NewAppError(fmt.Errorf("client with id %s not found", id), apperror.ErrCodeClientNotFound)
	}

	actor := domain.GetActorFromContext(ctx)
	details := make(map[string]interface{})
	clientUpdated := false

	if updateReq.Name != nil && client.Name != *updateReq.Name {
		details["old_name"] = client.Name
		client.Name = *updateReq.Name
		details["new_name"] = client.Name
		clientUpdated = true
	}
	if updateReq.AllowedCallbackURLs != nil && !areStringSlicesEqual(client.AllowedCallbackURLs, *updateReq.AllowedCallbackURLs) {
		details["old_allowed_callback_urls"] = client.AllowedCallbackURLs
		client.AllowedCallbackURLs = *updateReq.AllowedCallbackURLs
		details["new_allowed_callback_urls"] = client.AllowedCallbackURLs
		clientUpdated = true
	}
	if updateReq.AllowedOrigins != nil && !areStringSlicesEqual(client.AllowedOrigins, *updateReq.AllowedOrigins) {
		details["old_allowed_origins"] = client.AllowedOrigins
		client.AllowedOrigins = *updateReq.AllowedOrigins
		details["new_allowed_origins"] = client.AllowedOrigins
		clientUpdated = true
	}
	if updateReq.Trusted != nil && client.Trusted != *updateReq.Trusted {
		details["old_trusted"] = client.Trusted
		client.Trusted = *updateReq.Trusted
		details["new_trusted"] = client.Trusted
		clientUpdated = true
	}

	// Update IsActive and audit
	if updateReq.IsActive != nil && client.IsActive != *updateReq.IsActive {
		details["old_is_active"] = client.IsActive
		client.SetIsActive(*updateReq.IsActive)
		details["new_is_active"] = client.IsActive

		s.auditor.NewLogEntry(ctx).
			WithTenant(client.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.ClientStatusChanged).
			WithTarget(client.ID.String(), "Client").
			WithDetails(map[string]interface{}{"old_status": details["old_is_active"], "new_status": details["new_is_active"]}).
			Record()
		clientUpdated = true

		if !*updateReq.IsActive {
			// Revoke all tokens for this client immediately
			if err := s.tokenService.RevokeAllClientTokens(ctx, client.ID); err != nil {
				// Log error but don't fail transaction as it's a side effect.
				// In high security, maybe we should fail? For now, log error.
				fmt.Printf("Error revoking tokens for deactivated client %s: %v\n", client.ID, err)
			}
		}
	}

	// Update ClientSecret and audit
	if updateReq.NewClientSecret != nil && *updateReq.NewClientSecret != "" {
		newSecret := *updateReq.NewClientSecret
		hashedSecret, hashErr := bcrypt.GenerateFromPassword([]byte(newSecret), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, apperror.NewAppError(fmt.Errorf("failed to hash new client secret: %w", hashErr), apperror.ErrCodeInternal)
		}

		client.UpdateSecret(newSecret, string(hashedSecret))

		s.auditor.NewLogEntry(ctx).
			WithTenant(client.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.ClientSecretChanged).
			WithTarget(client.ID.String(), "Client").
			Record() // Secret should not be in details
		clientUpdated = true
	}

	if !clientUpdated {
		return nil, apperror.NewAppError(fmt.Errorf("no client information to update"), apperror.ErrCodeNoChanges)
	}

	if err := uow.Clients().Save(txCtx, client); err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDBSave)
	}

	// Determine generic event type if no specific status change
	// If specific status changed, we already logged it, but we might want to publish events for secret change etc.
	// For simplicity, we publish a generic ClientUpdated event with the changed fields,
	// OR specific events if significant changes happened.
	// Requirement was: ClientUpdated, ClientStatusChanged, ClientSecretChanged.

	if clientUpdated {
		eventType := "ClientUpdated"
		if updateReq.IsActive != nil {
			eventType = "ClientStatusChanged"
		} else if updateReq.NewClientSecret != nil {
			eventType = "ClientSecretChanged"
		}

		if appErr = s.eventPublisher.Publish(
			txCtx,
			uow,
			client.ID,
			"Client",
			eventType,
			client,
		); appErr != nil {
			return nil, appErr
		}
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return nil, apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	// If other fields were updated, log a general update.
	if len(details) > 0 {
		s.auditor.NewLogEntry(ctx).
			WithTenant(client.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.ClientUpdated).
			WithTarget(client.ID.String(), "Client").
			WithDetails(details).
			Record()
	}

	return client, nil
}

// Helper function to compare two string slices.
func areStringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
