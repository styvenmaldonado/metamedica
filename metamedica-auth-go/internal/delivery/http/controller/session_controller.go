package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// SessionController handles endpoints related to the user's session in the BFF.
// SessionController handles endpoints related to the user's session in the BFF.
type SessionController struct {
	tokenService usecase.TokenService
	userService  usecase.UserServiceInterface
	roleService  usecase.RoleUseCase
	groupService usecase.GroupService
	cfg          *config.Config
}

// NewSessionController creates a new SessionController.
func NewSessionController(
	tokenService usecase.TokenService,
	userService usecase.UserServiceInterface,
	roleService usecase.RoleUseCase,
	groupService usecase.GroupService,
	cfg *config.Config,
) *SessionController {
	return &SessionController{
		tokenService: tokenService,
		userService:  userService,
		roleService:  roleService,
		groupService: groupService,
		cfg:          cfg,
	}
}

// GetMe provides user information to the frontend by validating the JWT from the cookie.
func (c *SessionController) GetMe(w http.ResponseWriter, r *http.Request) {
	isProd := c.cfg.AppEnv == "production"
	accessCookieName, _ := getCookieNames(isProd)

	accessTokenCookie, err := r.Cookie(accessCookieName)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Unauthorized: No access token"), apperror.ErrCodeInvalidCredentials))
		return
	}

	tokenRef, err := c.tokenService.IntrospectToken(r.Context(), accessTokenCookie.Value)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Unauthorized: Invalid token"), apperror.ErrCodeInvalidCredentials))
		return
	}

	user, appErr := c.userService.GetUserByID(r.Context(), tokenRef.UserID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	// Fetch Roles
	roleMap := make(map[uuid.UUID]string)
	for _, roleID := range user.RoleIDs {
		// Use request context to propagate auth info
		role, err := c.roleService.GetRole(r.Context(), roleID)
		if err == nil && role != nil {
			roleMap[roleID] = role.Name
		} else {
			log.Printf("SessionController: Failed to fetch role %s: %v", roleID, err)
		}
	}

	// Fetch Groups
	groupMap := make(map[uuid.UUID]string)
	for _, groupID := range user.GroupIDs {
		group, err := c.groupService.GetGroup(r.Context(), user.TenantID, groupID)
		if err == nil && group != nil {
			groupMap[groupID] = group.Name
		} else {
			log.Printf("SessionController: Failed to fetch group %s: %v", groupID, err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(mapUserToResponse(user, roleMap, groupMap)); err != nil {
		log.Printf("Error encoding response for GetMe: %v", err)
	}
}

// RefreshSession refreshes the access token using the refresh token from the cookie.
func (c *SessionController) RefreshSession(w http.ResponseWriter, r *http.Request) {
	isProd := c.cfg.AppEnv == "production"
	_, refreshCookieName := getCookieNames(isProd)

	refreshTokenCookie, err := r.Cookie(refreshCookieName)
	if err != nil || refreshTokenCookie.Value == "" {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Unauthorized: No refresh token"), apperror.ErrCodeInvalidCredentials))
		return
	}

	tokenResponse, err := c.tokenService.RefreshAccessToken(r.Context(), refreshTokenCookie.Value)
	if err != nil {
		// If refresh fails, the refresh token is likely invalid or expired.
		// Clear cookies to force a re-login.
		clearTokenCookies(w, c.cfg)
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Unauthorized: Failed to refresh token"), apperror.ErrCodeInvalidCredentials))
		return
	}

	// Set the new access token cookie. A new refresh token is optional.
	setTokenCookies(w, c.cfg, tokenResponse.AccessToken, tokenResponse.RefreshToken, tokenResponse.ExpiresIn)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Logout revokes tokens and clears session cookies.
func (c *SessionController) Logout(w http.ResponseWriter, r *http.Request) {
	isProd := c.cfg.AppEnv == "production"
	_, refreshCookieName := getCookieNames(isProd)

	refreshTokenCookie, err := r.Cookie(refreshCookieName)
	if err == nil && refreshTokenCookie.Value != "" {
		// It's okay if the refresh token doesn't exist. Best-effort revocation.
		// The clientAuth is nil here, the service should handle this.
		_ = c.tokenService.RevokeToken(r.Context(), refreshTokenCookie.Value, nil)
	}

	// Clear all session-related cookies using the helper. This now also
	// clears the 'is_logged_in' cookie.
	clearTokenCookies(w, c.cfg)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "logged_out"})
}
