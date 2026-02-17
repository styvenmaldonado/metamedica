package controller

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/metamedica/metamedica-auth-go/internal/session"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type ConsentController struct {
	clientRepo         repository.ClientRepository
	consentService     usecase.ConsentService
	userSessionManager *session.UserSessionManager
	authCodeService    usecase.AuthorizationCodeServiceInterface
}

func NewConsentController(clientRepo repository.ClientRepository, consentService usecase.ConsentService, userSessionManager *session.UserSessionManager, authCodeService usecase.AuthorizationCodeServiceInterface) *ConsentController {
	return &ConsentController{
		clientRepo:         clientRepo,
		consentService:     consentService,
		userSessionManager: userSessionManager,
		authCodeService:    authCodeService,
	}
}

func (c *ConsentController) GetClientAndScopes(ctx context.Context, clientIDStr string, scopeStr string) (*model.Client, []string, error) {
	clientID, err := uuid.Parse(clientIDStr)
	if err != nil {
		return nil, nil, err
	}

	client, err := c.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		return nil, nil, err
	}

	scopes := strings.Fields(scopeStr)
	return client, scopes, nil
}

func (c *ConsentController) GrantConsentAndCreateCode(r *http.Request, authReq *dto.AuthorizationRequest) (*domain.AuthorizationCode, error) {
	userID, err := c.userSessionManager.GetUserIDFromSession(r)
	if err != nil {
		return nil, err
	}

	clientID, err := uuid.Parse(authReq.ClientID)
	if err != nil {
		return nil, err
	}
	scopes := strings.Fields(authReq.Scope)
	if err := c.consentService.GrantConsent(r.Context(), userID, clientID, scopes); err != nil {
		return nil, err
	}

	return c.authCodeService.CreateAuthorizationCode(
		r.Context(),
		userID,
		clientID,
		authReq.RedirectURI,
		authReq.Scope,
		authReq.CodeChallenge,
		authReq.CodeChallengeMethod,
		authReq.Launch,
	)
}
