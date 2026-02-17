package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type ContextKey string

const (
	ContextKeyUserID      ContextKey = "userID"
	ContextKeyTenantID    ContextKey = "tenantID"
	ContextKeyScopes      ContextKey = "scopes"
	ContextKeyFHIRContext ContextKey = "fhirContext"
)

type AuthMiddleware struct {
	tokenService usecase.TokenService
	userService  usecase.UserServiceInterface
}

func NewAuthMiddleware(tokenService usecase.TokenService, userService usecase.UserServiceInterface) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
		userService:  userService,
	}
}

// AuthenticationMiddleware validates the Bearer token (Referenced Token)
func (m *AuthMiddleware) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			apperror.RespondWithError(w, apperror.NewAppError(nil, apperror.ErrCodeUnauthorized))
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			apperror.RespondWithError(w, apperror.NewAppError(nil, apperror.ErrCodeUnauthorized))
			return
		}

		token := parts[1]

		// Introspect Token (Validates existence, expiry, revocation)
		tokenRef, err := m.tokenService.IntrospectToken(r.Context(), token)
		if err != nil {
			apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeUnauthorized))
			return
		}

		// Inject UserID and other context
		ctx := r.Context()
		ctx = context.WithValue(ctx, ContextKeyUserID, tokenRef.UserID)
		ctx = context.WithValue(ctx, ContextKeyTenantID, tokenRef.TenantID)
		ctx = context.WithValue(ctx, ContextKeyScopes, tokenRef.Scopes)
		ctx = context.WithValue(ctx, ContextKeyFHIRContext, tokenRef.FHIRContext)

		// Set Actor in context for Domain Logic
		actor := domain.Actor{
			ID:       tokenRef.UserID.String(),
			Type:     domain.ActorUser,
			TenantID: tokenRef.TenantID,
		}
		ctx = domain.WithActor(ctx, actor)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequirePermission checks if the user has the specific RBAC permission
func (m *AuthMiddleware) RequirePermission(perm string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := r.Context().Value(ContextKeyUserID).(uuid.UUID)
		if !ok {
			apperror.RespondWithError(w, apperror.NewAppError(nil, apperror.ErrCodeUnauthorized))
			return
		}

		permissions, err := m.userService.GetUserPermissions(r.Context(), userID)
		if err != nil {
			apperror.RespondWithError(w, err)
			return
		}

		hasPermission := false
		for _, p := range permissions {
			if p == "*" || p == perm {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			apperror.RespondWithError(w, apperror.NewAppError(nil, apperror.ErrCodeForbidden))
			return
		}

		next.ServeHTTP(w, r)
	})
}
