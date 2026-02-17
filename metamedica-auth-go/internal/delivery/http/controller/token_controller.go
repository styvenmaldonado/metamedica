package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// TokenController handles HTTP requests for the /token endpoint.
type TokenController struct {
	tokenService    usecase.TokenService
	authCodeService usecase.AuthorizationCodeServiceInterface
	appEnv          string
	// userRepo repository.UserRepository // To fetch user details if needed
}

// NewTokenController creates a new TokenController.
func NewTokenController(
	tokenService usecase.TokenService,
	authCodeService usecase.AuthorizationCodeServiceInterface,
	appEnv string,
) *TokenController {
	return &TokenController{
		tokenService:    tokenService,
		authCodeService: authCodeService,
		appEnv:          appEnv,
	}
}

// HandleTokenRequest is the main entry point for the /token endpoint.
// It supports authorization_code (with PKCE), refresh_token, and client_credentials grants.
func (c *TokenController) HandleTokenRequest(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid form data"), apperror.ErrCodeValidation))
		return
	}

	req := dto.TokenRequest{
		GrantType:    r.PostFormValue("grant_type"),
		Code:         r.PostFormValue("code"),
		RefreshToken: r.PostFormValue("refresh_token"),
		RedirectURI:  r.PostFormValue("redirect_uri"),
		ClientID:     r.PostFormValue("client_id"),
		ClientSecret: r.PostFormValue("client_secret"),
		CodeVerifier: r.PostFormValue("code_verifier"),
	}

	// Fallback: Try to get refresh_token from cookie if not in body
	if req.RefreshToken == "" {
		// Determine cookie name based on environment (simple check)
		cookieName := "refresh_token" // Default
		if c.appEnv == "production" {
			cookieName = "__Host-refresh_token"
		}

		if cookie, err := r.Cookie(cookieName); err == nil {
			req.RefreshToken = cookie.Value
		}
	}

	var tokenResponse *model.TokenResponse
	var err error

	switch req.GrantType {
	case "authorization_code":
		if req.Code == "" || req.CodeVerifier == "" || req.ClientID == "" || req.RedirectURI == "" {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid request: grant_type 'authorization_code' requires code, code_verifier, client_id, and redirect_uri"), apperror.ErrCodeValidation))
			return
		}

		clientID, parseErr := uuid.Parse(req.ClientID)
		if parseErr != nil {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid client_id format"), apperror.ErrCodeValidation))
			return
		}

		tokenResponse, err = c.tokenService.IssueAccessToken(
			r.Context(),
			req.Code,
			req.CodeVerifier,
			req.RedirectURI,
			clientID,
		)

	case "refresh_token":
		if req.RefreshToken == "" {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("missing required parameter: refresh_token"), apperror.ErrCodeValidation))
			return
		}
		tokenResponse, err = c.tokenService.RefreshAccessToken(r.Context(), req.RefreshToken)

	case "client_credentials":
		clientAuth := &model.ClientAuthentication{
			ClientID: req.ClientID,
			Secret:   req.ClientSecret,
		}
		tokenResponse, err = c.tokenService.IssueM2MAccessToken(r.Context(), clientAuth)

	default:
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("unsupported grant_type"), apperror.ErrCodeValidation))
		return
	}

	if err != nil {
		apperror.RespondWithError(w, err)
		return
	}

	// Set tokens as HttpOnly cookies using the centralized helper
	cfgForCookies := &config.Config{AppEnv: c.appEnv}
	setTokenCookies(w, cfgForCookies, tokenResponse.AccessToken, tokenResponse.RefreshToken, tokenResponse.ExpiresIn)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(tokenResponse); err != nil {
		log.Printf("Error encoding token response: %v", err)
	}
}

// HandleRevokeRequest handles the /revoke endpoint.
func (c *TokenController) HandleRevokeRequest(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid form data"), apperror.ErrCodeValidation))
		return
	}

	req := dto.RevokeRequest{
		Token:        r.PostFormValue("token"),
		ClientID:     r.PostFormValue("client_id"),
		ClientSecret: r.PostFormValue("client_secret"),
	}

	clientAuth := &model.ClientAuthentication{
		ClientID: req.ClientID,
		Secret:   req.ClientSecret,
	}

	err := c.tokenService.RevokeToken(r.Context(), req.Token, clientAuth)
	if err != nil {
		apperror.RespondWithError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}
