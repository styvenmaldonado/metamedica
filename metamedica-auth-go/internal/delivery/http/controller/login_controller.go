package controller

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/metamedica/metamedica-auth-go/internal/session"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// LoginController handles HTTP requests for user authentication.
type LoginController struct {
	userService        usecase.UserServiceInterface
	authCodeService    usecase.AuthorizationCodeServiceInterface
	tokenService       usecase.TokenService
	roleService        usecase.RoleUseCase
	groupService       usecase.GroupService
	sessionManager     *session.Manager
	userSessionManager *session.UserSessionManager
	clientRepo         repository.ClientRepository
	bffFrontendURL     string
	appEnv             string // To distinguish between "development" and "production"
}

// NewLoginController creates a new LoginController.
func NewLoginController(
	userService usecase.UserServiceInterface,
	authCodeService usecase.AuthorizationCodeServiceInterface,
	tokenService usecase.TokenService,
	roleService usecase.RoleUseCase,
	groupService usecase.GroupService,
	sessionManager *session.Manager,
	userSessionManager *session.UserSessionManager,
	clientRepo repository.ClientRepository,
	appEnv string,
) *LoginController {
	return &LoginController{
		userService:        userService,
		authCodeService:    authCodeService,
		tokenService:       tokenService,
		roleService:        roleService,
		groupService:       groupService,
		sessionManager:     sessionManager,
		userSessionManager: userSessionManager,
		clientRepo:         clientRepo,
		appEnv:             appEnv,
	}
}

// StartBFFLoginFlow initiates the OAuth2 authorization code flow for a BFF client.
// It captures SMART on FHIR parameters (launch, scope, aud) and standard
// OAuth2 parameters, generates PKCE values, stores them in the session,
// and redirects the user to the central /authorize endpoint.
func (c *LoginController) StartBFFLoginFlow(w http.ResponseWriter, r *http.Request) {
	// 0. Get and validate client_id and redirect_uri from query params
	query := r.URL.Query()
	clientIDStr := query.Get("client_id")
	redirectURI := query.Get("redirect_uri")

	if clientIDStr == "" || redirectURI == "" {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("client_id and redirect_uri are required"), apperror.ErrCodeValidation))
		return
	}

	clientID, err := uuid.Parse(clientIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid client_id format"), apperror.ErrCodeValidation))
		return
	}

	client, err := c.clientRepo.FindByID(r.Context(), clientID)
	if err != nil || client == nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Client not found"), apperror.ErrCodeClientNotFound))
		return
	}

	if !client.IsActive {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("client is deactivated"), apperror.ErrCodeClientDeactivated))
		return
	}

	if !IsValidRedirectURI(redirectURI, client.AllowedCallbackURLs) {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid redirect_uri"), apperror.ErrCodeValidation))
		return
	}

	// 1. Generate state for CSRF protection
	state, err := crypto.GenerateRandomString(32)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to generate state"), apperror.ErrCodeInternal))
		return
	}

	// 2. Generate PKCE code verifier and challenge
	codeVerifier, err := crypto.GenerateRandomString(64)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to generate code verifier"), apperror.ErrCodeInternal))
		return
	}
	sha := sha256.Sum256([]byte(codeVerifier))
	codeChallenge := base64.RawURLEncoding.EncodeToString(sha[:])

	// 3. Store OAuth2 and SMART parameters in the server-side session
	scope := query.Get("scope")
	if scope == "" {
		scope = "openid profile email" // Default scope
	}
	sessionState := &session.State{
		CodeVerifier: codeVerifier,
		ClientID:     clientIDStr,
		RedirectURI:  redirectURI,
		Scope:        scope,
		Launch:       query.Get("launch"), // Capture launch context
		Audience:     query.Get("aud"),    // Capture audience (FHIR server)
	}
	if err := c.sessionManager.SetState(r.Context(), state, sessionState); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to save session state"), apperror.ErrCodeInternal))
		return
	}

	// 4. Construct the authorization URL and redirect
	authURL, _ := url.Parse("/authorize")
	q := authURL.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientIDStr)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", sessionState.Scope)
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")

	// Add SMART on FHIR parameters if they exist
	if sessionState.Launch != "" {
		q.Set("launch", sessionState.Launch)
	}
	if sessionState.Audience != "" {
		q.Set("aud", sessionState.Audience)
	}

	authURL.RawQuery = q.Encode()

	http.Redirect(w, r, authURL.String(), http.StatusFound)
}

// HandleBFFCallback handles the OAuth2 callback for the BFF flow.
// It exchanges the authorization code for tokens, and sets them as HttpOnly cookies.
func (c *LoginController) HandleBFFCallback(w http.ResponseWriter, r *http.Request) {
	// 1. Get code and state from query params
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request: missing code or state"), apperror.ErrCodeValidation))
		return
	}

	// 2. Validate state and get code_verifier, client_id and redirect_uri from session
	sessionState, err := c.sessionManager.GetState(r.Context(), state)
	if err != nil {
		if errors.Is(err, session.ErrSessionNotFound) {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid or expired state"), apperror.ErrCodeValidation))
			return
		}
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to get session state"), apperror.ErrCodeInternal))
		return
	}

	// 3. Exchange authorization code for tokens
	clientID, _ := uuid.Parse(sessionState.ClientID)
	tokenResponse, err := c.tokenService.IssueAccessToken(
		r.Context(),
		code,
		sessionState.CodeVerifier,
		sessionState.RedirectURI,
		clientID,
	)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to issue access token: "+err.Error()), apperror.ErrCodeInternal))
		return
	}

	// 4. Set tokens as HttpOnly cookies using the centralized helper
	cfgForCookies := &config.Config{AppEnv: c.appEnv}
	setTokenCookies(w, cfgForCookies, tokenResponse.AccessToken, tokenResponse.RefreshToken, tokenResponse.ExpiresIn)

	// 5. Get user profile information
	tokenRef, err := c.tokenService.IntrospectToken(r.Context(), tokenResponse.AccessToken)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to introspect token: "+err.Error()), apperror.ErrCodeInternal))
		return
	}

	user, appErr := c.userService.GetUserByID(r.Context(), tokenRef.UserID)
	if appErr != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to get user profile: "+appErr.Error()), apperror.ErrCodeInternal))
		return
	}

	// 6. Respond with user profile and redirect URL
	roleMap := make(map[uuid.UUID]string)
	for _, roleID := range user.RoleIDs {
		// Note: r.Context() might not have actor if not authenticated yet, but here we are in a callback which is public.
		// However, RoleService checks for actor in context for strict multi-tenancy.
		// We might need to handle this carefully. Use a background context or a system actor?
		// Actually, `LoginController` is for public access mostly (login).
		// But roleService usually enforces: actor.TenantID != master && actor.TenantID != currentTenant -> error.
		// In `HandleBFFCallback`, we just got the token, but we haven't set the actor in context via middleware yet.
		// We should extract tenant from user and maybe set it? or bypass check?
		// RoleService.GetRole only checks UOW start, but `GetRole` implementation:
		// func (s *roleService) GetRole(ctx context.Context, id uuid.UUID) ...
		// It does NOT seem to check actor permissions in `GetRole` (read carefully step 207).
		// Wait! `GetRole` implementation in step 207:
		//   uow, err := s.uowFactory.New(ctx) ...
		//   role, err = uow.Roles().GetByID(txCtx, id)
		// It does NOT check `domain.GetActorFromContext`.
		// However, `CreateRole`, `UpdateRole` DO check.
		// `GetRolesByTenant` DOES check.
		// `GetRole` (by ID) seems safe to call without actor for now, assuming ID is known.
		// Let's proceed.
		role, err := c.roleService.GetRole(r.Context(), roleID)
		if err == nil && role != nil {
			roleMap[roleID] = role.Name
		}
	}

	groupMap := make(map[uuid.UUID]string)
	for _, groupID := range user.GroupIDs {
		// GroupService.GetGroup DOES check actor?
		// Step 208: GetGroup(ctx, tenantID, groupID)
		//   func (s *groupService) GetGroup(...) { ... uow.Groups().FindByID(...) }
		// It does NOT check actor in `GetGroup`.
		// `CreateGroup`, `ListGroups` (maybe?) - ListGroups defined?
		// `ListGroups` (step 208) - no actor check visible in snippet?
		// `CreateGroup` DOES check.
		// So `GetGroup` should be safe.
		group, err := c.groupService.GetGroup(r.Context(), user.TenantID, groupID)
		if err == nil && group != nil {
			groupMap[groupID] = group.Name
		}
	}

	userResponse := mapUserToResponse(user, roleMap, groupMap)
	response := map[string]interface{}{
		"redirectTo": c.bffFrontendURL,
		"user":       userResponse,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleLogin authenticates a user with username and password. If successful,
// it creates an authorization code as part of the OAuth2 flow and returns it.
// If authentication fails, it returns an error.
func (c *LoginController) HandleLogin(
	w http.ResponseWriter,
	r *http.Request,
	username string,
	password string,
	authReq *dto.AuthorizationRequest,
) (*domain.AuthorizationCode, *model.User, *apperror.AppError) { // Return user and standard error

	// Authenticate the user.
	user, appErr := c.userService.Authenticate(r.Context(), username, password, nil)
	if appErr != nil {
		return nil, user, appErr // Return user even on error (for MFA)
	}

	// Set user session cookie
	if err := c.userSessionManager.SetUserSession(w, user.ID); err != nil {
		// Log the error but don't fail the login
		// In a real app, you might want more robust error handling
		// log.Printf("Failed to set user session: %v", err)
	}

	authCode, err := c.createAuthCode(r.Context(), user.ID, authReq)
	return authCode, user, err
}

// HandleLoginMFA validates the MFA code for a user during login.
func (c *LoginController) HandleLoginMFA(
	w http.ResponseWriter,
	r *http.Request,
	userID uuid.UUID,
	otp string,
	authReq *dto.AuthorizationRequest,
) (*domain.AuthorizationCode, *apperror.AppError) {

	// Verify MFA
	success, err := c.userService.VerifyMFA(r.Context(), userID, otp)
	if err != nil {
		return nil, err
	}
	if !success {
		return nil, apperror.NewAppError(errors.New("invalid otp"), apperror.ErrCodeInvalidMFAVerificationCode)
	}

	// Set user session cookie (Complete Login)
	if err := c.userSessionManager.SetUserSession(w, userID); err != nil {
		// Log error
	}

	// Create Auth Code
	return c.createAuthCode(r.Context(), userID, authReq)
}

func (c *LoginController) createAuthCode(ctx context.Context, userID uuid.UUID, authReq *dto.AuthorizationRequest) (*domain.AuthorizationCode, *apperror.AppError) {
	clientID, err := uuid.Parse(authReq.ClientID)
	if err != nil {
		return nil, apperror.NewAppError(errors.New("invalid client_id in auth request"), apperror.ErrCodeValidation)
	}

	authCode, err := c.authCodeService.CreateAuthorizationCode(
		ctx,
		userID,
		clientID,
		authReq.RedirectURI,
		authReq.Scope,
		authReq.CodeChallenge,
		authReq.CodeChallengeMethod,
		authReq.Launch,
	)
	if err != nil {
		// Convert standard error to *apperror.AppError
		if appErr, ok := err.(*apperror.AppError); ok {
			return nil, appErr
		}
		return nil, apperror.NewAppError(err, apperror.ErrCodeInternal)
	}

	return authCode, nil
}

// HandleLogout handles the user logout process. It revokes the refresh token,
// clears the authentication cookies, and redirects the user.
func (c *LoginController) HandleLogout(w http.ResponseWriter, r *http.Request) {
	// 1. Get refresh token from cookie
	isProd := c.appEnv == "production"
	_, refreshCookieName := getCookieNames(isProd)

	refreshCookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		// If cookie is not found, user is likely already logged out.
		// Redirect to a default public page.
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	refreshToken := refreshCookie.Value

	// 2. Revoke the refresh token. We pass nil for client auth since this is a user-driven flow.
	_ = c.tokenService.RevokeToken(r.Context(), refreshToken, nil)

	// 3. Clear all authentication cookies using the centralized helper.
	cfgForCookies := &config.Config{AppEnv: c.appEnv}
	clearTokenCookies(w, cfgForCookies)

	// 4. Redirect to a public page (e.g., login page or a logged-out confirmation page).
	// For now, redirecting to the root.
	http.Redirect(w, r, "/", http.StatusFound)
}

func (c *LoginController) CreatePreAuthSession(w http.ResponseWriter, userID uuid.UUID) error {
	return c.userSessionManager.SetPreAuthSession(w, userID)
}

func (c *LoginController) GetPreAuthUserID(r *http.Request) (uuid.UUID, error) {
	return c.userSessionManager.GetUserIDFromPreAuthSession(r)
}

func (c *LoginController) ClearPreAuthSession(w http.ResponseWriter) {
	c.userSessionManager.ClearPreAuthSession(w)
}

func (c *LoginController) InitiateMFAEnrollment(ctx context.Context, userID uuid.UUID) (*dto.InitiateMFAEnrollmentResponse, *apperror.AppError) {
	return c.userService.InitiateMFAEnrollment(ctx, userID)
}

func (c *LoginController) CompleteMFAEnrollment(w http.ResponseWriter, r *http.Request, userID uuid.UUID, req *dto.CompleteMFAEnrollmentRequest, authReq *dto.AuthorizationRequest) (*domain.AuthorizationCode, *apperror.AppError) {
	// 1. Verify and Enroll
	if err := c.userService.CompleteMFAEnrollment(r.Context(), userID, req); err != nil {
		return nil, err
	}

	// 2. Set user session (Login User)
	if err := c.userSessionManager.SetUserSession(w, userID); err != nil {
		// Log error?
	}

	// 3. Create Auth Code
	return c.createAuthCode(r.Context(), userID, authReq)
}
