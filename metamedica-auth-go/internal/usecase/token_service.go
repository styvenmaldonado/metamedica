package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// tokenService is the implementation of the TokenService interface.
type tokenService struct {
	authCodeService AuthorizationCodeServiceInterface
	userRepo        repository.UserRepository
	clientRepo      repository.ClientRepository
	tokenStore      repository.TokenReferenceStore
	accessTokenRepo repository.AccessTokenRepository
	tokenGenerator  TokenGenerator
	eventPublisher  EventPublisher
	uowFactory      repository.UnitOfWorkFactory // To create UoW for publishing events
	permissionCache repository.PermissionCacheRepository
	idTokenGen      IDTokenGenerator
}

// NewTokenService creates a new TokenService.
func NewTokenService(
	authCodeService AuthorizationCodeServiceInterface,
	userRepo repository.UserRepository,
	clientRepo repository.ClientRepository,
	tokenStore repository.TokenReferenceStore,
	accessTokenRepo repository.AccessTokenRepository,
	tokenGenerator TokenGenerator,
	eventPublisher EventPublisher,
	uowFactory repository.UnitOfWorkFactory,
	permissionCache repository.PermissionCacheRepository,
	idTokenGen IDTokenGenerator,
) TokenService {
	return &tokenService{
		authCodeService: authCodeService,
		userRepo:        userRepo,
		clientRepo:      clientRepo,
		tokenStore:      tokenStore,
		accessTokenRepo: accessTokenRepo,
		tokenGenerator:  tokenGenerator,
		eventPublisher:  eventPublisher,
		uowFactory:      uowFactory,
		permissionCache: permissionCache,
		idTokenGen:      idTokenGen,
	}
}

// IssueAccessToken implements the authorization_code grant type.
func (s *tokenService) IssueAccessToken(ctx context.Context, code, codeVerifier, redirectURI string, clientID uuid.UUID) (*model.TokenResponse, error) {
	// 1. Verify the authorization code and PKCE code verifier.
	authCode, err := s.authCodeService.VerifyAuthorizationCode(
		ctx,
		code,
		codeVerifier,
		redirectURI,
		clientID,
	)
	if err != nil {
		return nil, err // Assuming error is already domain-specific
	}

	// Fetch the user to get TenantID
	user, appErr := s.userRepo.GetByID(ctx, authCode.UserID)
	if appErr != nil {
		return nil, appErr
	}

	// 3. Resolve claims (placeholder).
	// This would involve fetching user roles, ABAC policies, etc.
	requestedScopes := strings.Split(authCode.Scope, " ")

	// FILTER SCOPES: Verify user actually has these permissions
	userPermissions, err := s.getUserPermissions(ctx, user)
	if err != nil {
		log.Printf("Error fetching user permissions in TokenService: %v", err)
		return nil, errors.New("failed to resolve user permissions")
	}

	// 3a. Use all user permissions as the base for the token scopes.
	// This ensures the frontend has access to everything the user is allowed to do.
	finalScopes := make([]string, len(userPermissions))
	copy(finalScopes, userPermissions)

	// 3b. Add requested OIDC standard scopes if they are missing from user permissions.
	// These scopes ("openid", "profile", etc.) are usually not part of RBAC roles.
	standardScopes := []string{"openid", "profile", "email", "offline_access"}
	for _, reqScope := range requestedScopes {
		isStandard := false
		for _, std := range standardScopes {
			if reqScope == std {
				isStandard = true
				break
			}
		}
		if isStandard {
			// Add only if not already present
			exists := false
			for _, f := range finalScopes {
				if f == reqScope {
					exists = true
					break
				}
			}
			if !exists {
				finalScopes = append(finalScopes, reqScope)
			}
		}
	}

	resolvedScopes := finalScopes

	claims := &model.AccessTokenClaims{
		UserID:       user.ID,
		TenantID:     user.TenantID,
		ClientID:     authCode.ClientID,
		SessionID:    uuid.New(), // Generate a unique ID for this token
		IsSuperAdmin: user.IsSuperAdmin,
		Scopes:       resolvedScopes,
		FHIRContext:  make(map[string]string), // Initialize the map
	}

	// Add patient to FHIR context if applicable
	if authCode.LaunchID != "" {
		isPatientLaunch := false
		for _, s := range resolvedScopes {
			if s == "launch/patient" {
				isPatientLaunch = true
				break
			}
		}

		if isPatientLaunch {
			claims.FHIRContext["patient"] = authCode.LaunchID
		}
	}

	// 4. Generate a new reference access token.
	accessToken, err := s.tokenGenerator.Generate(ctx, claims)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	// Persist the access token reference.
	accessTokenRef := &model.TokenReference{
		ID:          accessToken,
		TokenType:   "access_token",
		TenantID:    user.TenantID,
		ClientID:    authCode.ClientID,
		UserID:      authCode.UserID,
		ExpiresAt:   time.Now().Add(1 * time.Hour), // 1 hour
		Scopes:      resolvedScopes,
		FHIRContext: claims.FHIRContext,
	}
	if err := s.accessTokenRepo.Save(ctx, accessTokenRef); err != nil {
		return nil, errors.New("failed to save access token")
	}

	// 5. Create a secure, unique refresh token and persist its reference.
	refreshToken, err := crypto.GenerateRandomString(32)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}
	refreshTokenRef := &model.TokenReference{
		ID:        refreshToken,
		TokenType: "refresh_token",
		TenantID:  user.TenantID,
		ClientID:  authCode.ClientID,
		UserID:    authCode.UserID,
		ExpiresAt: time.Now().Add(24 * time.Hour * 30), // 30 days
		Scopes:    resolvedScopes,
	}
	if err := s.tokenStore.Save(ctx, refreshTokenRef); err != nil {
		return nil, errors.New("failed to save refresh token")
	}

	// 6. Publish the SessionAuthorizedEvent.
	// This is a simplified call; the actual event payload would be more detailed.
	// uow, err := s.uowFactory.New(ctx)
	// if err != nil {
	// 	return nil, err
	// }
	// s.eventPublisher.Publish(ctx, uow, authCode.UserID, "User", model.SessionAuthorizedEventType, nil)
	// uow.Commit() // Or handle rollback

	// 7. Return the token response.
	tokenResp := &model.TokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600, // 1 hour
		RefreshToken: refreshToken,
		Scope:        strings.Join(resolvedScopes, " "), // Return the actual granted scopes
	}

	// Generate ID Token (OIDC / SMART)
	// We do this AFTER access/refresh tokens are successfully persisted.
	if s.idTokenGen != nil {
		idToken, err := s.idTokenGen.Generate(ctx, user, authCode.ClientID.String(), resolvedScopes)
		if err != nil {
			log.Printf("Error generating ID Token: %v", err)
			// We don't fail the request, just omit the ID token?
			// OIDC specs say if openid scope is present, we MUST return it.
			// But for now, we log and proceed to avoid blocking login if config is missing.
		} else {
			tokenResp.IDToken = idToken
		}
	}

	// Add SMART on FHIR launch context if applicable
	if authCode.LaunchID != "" {
		// Here you would typically look up the context from the LaunchID.
		// For now, we assume the LaunchID is the Patient ID if patient scope is present.
		isPatientLaunch := false
		for _, s := range resolvedScopes {
			if s == "launch/patient" {
				isPatientLaunch = true
				break
			}
		}

		if isPatientLaunch {
			tokenResp.Patient = authCode.LaunchID
		}
	}

	return tokenResp, nil
}

// RefreshAccessToken validates a refresh token, revokes it, and issues a new pair of access and refresh tokens.
func (s *tokenService) RefreshAccessToken(ctx context.Context, refreshToken string) (*model.TokenResponse, error) {
	log.Printf("DEBUG: Starting RefreshAccessToken")
	// 1. Validate the refresh token from the store.
	key := fmt.Sprintf("token:refresh_token:%s", refreshToken)
	oldTokenRef, err := s.tokenStore.GetByID(ctx, key)
	if err != nil {
		log.Printf("DEBUG: Refresh token validation failed: %v", err)
		// Token not found, likely invalid or expired from the store
		return nil, apperror.NewAppError(errors.New("invalid refresh token"), apperror.ErrCodeValidation)
	}

	// Check if the token has been revoked or has expired
	if oldTokenRef.IsRevoked {
		// Security measure: if a revoked token is used, revoke the entire session.
		log.Printf("CRITICAL: Attempted to use a revoked refresh token for UserID: %s. Revoking session.", oldTokenRef.UserID)
		s.tokenStore.RevokeSession(ctx, oldTokenRef.UserID, oldTokenRef.ClientID)
		return nil, apperror.NewAppError(errors.New("refresh token has been revoked"), apperror.ErrCodeValidation)
	}
	if time.Now().After(oldTokenRef.ExpiresAt) {
		log.Printf("DEBUG: Refresh token expired")
		return nil, apperror.NewAppError(errors.New("refresh token has expired"), apperror.ErrCodeValidation) // Or ErrCodeUnauthorized
	}

	// NEW: Check User Blacklist
	isUserBlacklisted, err := s.tokenStore.IsUserBlacklisted(ctx, oldTokenRef.UserID)
	if err == nil && isUserBlacklisted {
		log.Printf("DEBUG: User blacklisted")
		return nil, apperror.NewAppError(errors.New("user session has been revoked (blacklisted)"), apperror.ErrCodeUnauthorized)
	}

	// NEW: Check Client Blacklist
	isClientBlacklisted, err := s.tokenStore.IsClientBlacklisted(ctx, oldTokenRef.ClientID)
	if err == nil && isClientBlacklisted {
		log.Printf("DEBUG: Client blacklisted")
		return nil, apperror.NewAppError(errors.New("client has been deactivated (blacklisted)"), apperror.ErrCodeUnauthorized)
	}

	// 2. Revoke the old refresh token to prevent reuse (Token Rotation)
	if err := s.tokenStore.Delete(ctx, "refresh_token", oldTokenRef.ID); err != nil {
		// Log the error but continue, as the session is still valid for this one-time use.
		log.Printf("WARNING: Failed to delete used refresh token %s: %v", oldTokenRef.ID, err)
	}

	log.Printf("DEBUG: Fetching user %s", oldTokenRef.UserID)
	// 3. Get user data for claims
	user, appErr := s.userRepo.GetByID(ctx, oldTokenRef.UserID)
	if appErr != nil {
		log.Printf("DEBUG: Failed to get user: %v", appErr)
		// Assuming GetByID returns an AppError or wraps one, but if not we can wrap it.
		// If appErr is already an AppError, NewAppError handles it gracefully.
		return nil, apperror.NewAppError(appErr, apperror.ErrCodeDB)
	}
	// NEW: Check IsEnabled
	if user == nil || !user.IsEnabled {
		log.Printf("DEBUG: User disabled or not found")
		return nil, apperror.NewAppError(errors.New("user disabled or not found"), apperror.ErrCodeUnauthorized)
	}

	// 4. Issue new access token (reference token)
	claims := &model.AccessTokenClaims{
		UserID:       user.ID,
		TenantID:     user.TenantID,
		ClientID:     oldTokenRef.ClientID,
		SessionID:    uuid.New(), // New SessionID for the new access token
		IsSuperAdmin: user.IsSuperAdmin,
		Scopes:       oldTokenRef.Scopes,
		FHIRContext:  oldTokenRef.FHIRContext,
	}
	newAccessToken, err := s.tokenGenerator.Generate(ctx, claims)
	if err != nil {
		return nil, errors.New("failed to generate new access token")
	}
	accessTokenRef := &model.TokenReference{
		ID:          newAccessToken,
		TokenType:   "access_token",
		TenantID:    user.TenantID,
		ClientID:    oldTokenRef.ClientID,
		UserID:      user.ID,
		ExpiresAt:   time.Now().Add(1 * time.Hour),
		Scopes:      oldTokenRef.Scopes,
		FHIRContext: oldTokenRef.FHIRContext,
	}
	if err := s.accessTokenRepo.Save(ctx, accessTokenRef); err != nil {
		return nil, errors.New("failed to save new access token reference")
	}

	// 5. Issue and persist new refresh token
	newRefreshTokenString, err := crypto.GenerateRandomString(32)
	if err != nil {
		return nil, errors.New("failed to generate new refresh token")
	}
	newRefreshTokenRef := &model.TokenReference{
		ID:        newRefreshTokenString,
		TokenType: "refresh_token",
		TenantID:  user.TenantID,
		ClientID:  oldTokenRef.ClientID,
		UserID:    user.ID,
		IsRevoked: false,
		ExpiresAt: time.Now().Add(24 * time.Hour * 30), // 30 days
		Scopes:    oldTokenRef.Scopes,
	}
	if err := s.tokenStore.Save(ctx, newRefreshTokenRef); err != nil {
		return nil, errors.New("failed to save new refresh token reference")
	}

	// 6. Return the new token response
	return &model.TokenResponse{
		AccessToken:  newAccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600, // 1 hour
		RefreshToken: newRefreshTokenString,
		Scope:        strings.Join(oldTokenRef.Scopes, " "),
	}, nil
}

// IssueM2MAccessToken is a placeholder.
func (s *tokenService) IssueM2MAccessToken(ctx context.Context, clientAuth *model.ClientAuthentication) (*model.TokenResponse, error) {
	// 1. Authenticate client.
	// 2. Resolve machine claims.
	// 3. Sign and issue JWT.
	return nil, errors.New("not implemented")
}

// RevokeToken handles the revocation of a refresh token.
// For the BFF flow, we primarily care about revoking the refresh token to invalidate the session.
// Access token revocation is not implemented as they are short-lived.
func (s *tokenService) RevokeToken(ctx context.Context, rawToken string, clientAuth *model.ClientAuthentication) error {
	if rawToken == "" {
		return nil // Nothing to revoke
	}

	// Delete the refresh token reference from the store.
	// The token store's Delete method is idempotent. If the token doesn't exist, it won't error.
	err := s.tokenStore.Delete(ctx, "refresh_token", rawToken)
	if err != nil {
		log.Printf("Error while revoking token: %v", err)
		// We don't return the error to the client, as the goal is just to ensure the token is gone.
	}

	return nil
}

// RevokeAllUserTokens revokes all tokens for a specific user (Immediate Revocation).
func (s *tokenService) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	// 1 hour blacklist to cover max access token lifetime
	return s.tokenStore.BlacklistUser(ctx, userID, 1*time.Hour)
}

// RevokeAllClientTokens revokes all tokens for a specific client (Immediate Revocation).
func (s *tokenService) RevokeAllClientTokens(ctx context.Context, clientID uuid.UUID) error {
	return s.tokenStore.BlacklistClient(ctx, clientID, 1*time.Hour)
}

func (s *tokenService) IntrospectToken(ctx context.Context, tokenString string) (*model.TokenReference, error) {
	token, err := s.accessTokenRepo.Get(ctx, tokenString)
	if err != nil {
		return nil, err // Handles ErrTokenNotFound
	}

	if token.IsRevoked {
		return nil, errors.New("token has been revoked")
	}

	if time.Now().After(token.ExpiresAt) {
		return nil, errors.New("token has expired")
	}

	// NEW: Check User Blacklist
	isUserBlacklisted, err := s.tokenStore.IsUserBlacklisted(ctx, token.UserID)
	if err == nil && isUserBlacklisted {
		return nil, errors.New("user session has been revoked")
	}

	// NEW: Check Client Blacklist
	isClientBlacklisted, err := s.tokenStore.IsClientBlacklisted(ctx, token.ClientID)
	if err == nil && isClientBlacklisted {
		return nil, errors.New("client has been deactivated")
	}

	return token, nil
}

// getUserPermissions is a private helper to fetch permissions for scope validation.
// It duplicates some logic from UserService but keeps TokenService independent.
func (s *tokenService) getUserPermissions(ctx context.Context, user *model.User) ([]string, error) {
	// 1. Try Cache
	cached, err := s.permissionCache.GetPermissions(ctx, user.ID)
	if err != nil {
		log.Printf("Error getting permissions from cache: %v", err)
	} else if cached != nil {
		return cached, nil
	}

	// 2. Fetch Roles (if not in cache)
	// We need a UoW to access repositories. Since this is a read operation, we can use a new one or potentially reuse.
	// Since TokenService doesn't receive a UoW in IssueAccessToken, we perform a quick read UoW here.
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("uow error: %w", err)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, fmt.Errorf("uow start error: %w", err)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	// 2.5 Super Admin Bypass
	if user.IsSuperAdmin {
		// Start with wildcard for backend checks
		allPerms := []string{"*"}
		// Append all explicit permissions for frontend visibility
		allPerms = append(allPerms, permission.AllPermissions...)

		_ = s.permissionCache.SetPermissions(ctx, user.ID, allPerms, 15*time.Minute)
		return allPerms, nil
	}

	if len(user.RoleIDs) == 0 {
		_ = s.permissionCache.SetPermissions(ctx, user.ID, []string{}, 15*time.Minute)
		return []string{}, nil
	}

	roles, err := uow.Roles().GetByIDs(txCtx, user.RoleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}

	// 3. Flatten and Expand Wildcards
	permMap := make(map[string]struct{})
	hasWildcard := false

	for _, role := range roles {
		for _, p := range role.Permissions {
			if p == "*" {
				hasWildcard = true
			}
			permMap[p] = struct{}{}
		}
	}

	permissions := make([]string, 0, len(permMap))
	if hasWildcard {
		// If any role has wildcard, ensure we include explicitly all system permissions
		// This keeps logic consistent regardless of whether it came from IsSuperAdmin or a Role.
		permissions = append(permissions, "*")
		permissions = append(permissions, permission.AllPermissions...)
	} else {
		for p := range permMap {
			permissions = append(permissions, p)
		}
	}

	// 4. Cache
	_ = s.permissionCache.SetPermissions(ctx, user.ID, permissions, 15*time.Minute)

	return permissions, nil
}
