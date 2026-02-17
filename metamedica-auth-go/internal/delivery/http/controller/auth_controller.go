package controller

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// AuthController handles the OAuth 2.0 authorization endpoint.
type AuthController struct {
	authCodeService usecase.AuthorizationCodeServiceInterface
	clientRepo      repository.ClientRepository
}

// NewAuthController creates a new AuthController.
func NewAuthController(
	authCodeService usecase.AuthorizationCodeServiceInterface,
	clientRepo repository.ClientRepository,
) *AuthController {
	return &AuthController{
		authCodeService: authCodeService,
		clientRepo:      clientRepo,
	}
}

// ValidateAuthorizeRequest validates the initial parameters of an OAuth2 authorization request.
// If the request is valid, it returns an AuthRequest DTO. Otherwise, it returns an error.
func (c *AuthController) ValidateAuthorizeRequest(r *http.Request) (*dto.AuthorizationRequest, *apperror.AppError) {
	query := r.URL.Query()
	req := &dto.AuthorizationRequest{
		ClientID:            query.Get("client_id"),
		RedirectURI:         query.Get("redirect_uri"),
		ResponseType:        query.Get("response_type"),
		Scope:               query.Get("scope"),
		State:               query.Get("state"),
		CodeChallenge:       query.Get("code_challenge"),
		CodeChallengeMethod: query.Get("code_challenge_method"),
		Launch:              query.Get("launch"),
	}

	// Basic validation
	if req.ClientID == "" || req.RedirectURI == "" {
		return nil, apperror.NewAppError(errors.New("client_id and redirect_uri are required"), apperror.ErrCodeValidation)
	}
	if req.ResponseType != "code" {
		return nil, apperror.NewAppError(errors.New("response_type must be 'code'"), apperror.ErrCodeValidation)
	}
	// PKCE is required
	if req.CodeChallenge == "" || req.CodeChallengeMethod == "" {
		return nil, apperror.NewAppError(errors.New("code_challenge and code_challenge_method are required for PKCE"), apperror.ErrCodeValidation)
	}

	// Validate Client
	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		return nil, apperror.NewAppError(errors.New("invalid client_id format"), apperror.ErrCodeValidation)
	}
	client, err := c.clientRepo.FindByID(r.Context(), clientID)
	if err != nil || client == nil {
		return nil, apperror.NewAppError(errors.New("client not found"), apperror.ErrCodeClientNotFound)
	}
	if !IsValidRedirectURI(req.RedirectURI, client.AllowedCallbackURLs) {
		return nil, apperror.NewAppError(errors.New("invalid redirect_uri"), apperror.ErrCodeValidation)
	}

	return req, nil
}
