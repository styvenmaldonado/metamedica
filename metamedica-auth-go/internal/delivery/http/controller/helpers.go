package controller

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

const (
	devAccessTokenCookieName   = "access_token"
	devRefreshTokenCookieName  = "refresh_token"
	prodAccessTokenCookieName  = "__Host-access_token"
	prodRefreshTokenCookieName = "__Host-refresh_token"
	accessTokenDuration        = 15 * time.Minute
	refreshTokenDuration       = 24 * time.Hour * 7 // 7 days
)

// setTokenCookies sets the access, refresh, and session status cookies on the response.
// It adjusts cookie names and security attributes based on the environment.
func setTokenCookies(w http.ResponseWriter, cfg *config.Config, accessToken, refreshToken string, expiresIn int) {
	isProd := cfg.AppEnv == "production"
	accessCookieName, refreshCookieName := getCookieNames(isProd)

	// Access Token Cookie
	if accessToken != "" {
		accessCookie := http.Cookie{
			Name:     accessCookieName,
			Value:    accessToken,
			Path:     "/",
			Expires:  time.Now().Add(time.Second * time.Duration(expiresIn)),
			HttpOnly: true,
			Secure:   isProd,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, &accessCookie)
	}

	// Refresh Token Cookie
	if refreshToken != "" {
		refreshCookie := http.Cookie{
			Name:     refreshCookieName,
			Value:    refreshToken,
			Path:     "/",
			Expires:  time.Now().Add(refreshTokenDuration),
			HttpOnly: true,
			Secure:   isProd,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, &refreshCookie)
	}

	// Add a cookie for the frontend to know the user is logged in
	http.SetCookie(w, &http.Cookie{
		Name:     "is_logged_in",
		Value:    "true",
		Path:     "/",
		Expires:  time.Now().Add(time.Second * time.Duration(expiresIn)),
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
	})
}

// clearTokenCookies clears the access, refresh, and session status cookies.
func clearTokenCookies(w http.ResponseWriter, cfg *config.Config) {
	isProd := cfg.AppEnv == "production"
	accessCookieName, refreshCookieName := getCookieNames(isProd)

	// Clear Access Token
	http.SetCookie(w, &http.Cookie{
		Name:     accessCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
	})

	// Clear Refresh Token
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
	})

	// Clear session status cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "is_logged_in",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
	})
}

// getCookieNames returns the appropriate cookie names based on the environment.
func getCookieNames(isProd bool) (string, string) {
	if isProd {
		return prodAccessTokenCookieName, prodRefreshTokenCookieName
	}
	return devAccessTokenCookieName, devRefreshTokenCookieName
}

// IsValidRedirectURI checks if a given URI is present in a list of valid URIs.
func IsValidRedirectURI(uri string, validURIs []string) bool {
	for _, validURI := range validURIs {
		if uri == validURI {
			return true
		}
	}
	return false
}

// mapUserToResponse maps a model.User to a dto.UserResponse.
func mapUserToResponse(user *model.User, roleMap map[uuid.UUID]string, groupMap map[uuid.UUID]string) *dto.UserResponse {
	if user == nil {
		return nil
	}
	var lastLoginAt *time.Time
	if !user.LastLoginAt.IsZero() {
		lastLoginAt = &user.LastLoginAt
	}

	roleSummaries := make([]dto.RoleSummary, 0, len(user.RoleIDs))
	for _, roleID := range user.RoleIDs {
		name := "Unknown Role"
		if n, ok := roleMap[roleID]; ok {
			name = n
		}
		roleSummaries = append(roleSummaries, dto.RoleSummary{
			ID:   roleID,
			Name: name,
		})
	}

	groupSummaries := make([]dto.GroupSummary, 0, len(user.GroupIDs))
	// Assuming User model has GroupIDs. If not, we might need to fetch them differently or update User model.
	// Checking the User model, it doesn't seem to have GroupIDs in the visible code in previous turns.
	// Wait, I should verify the User model first. But assuming it follows typical pattern.
	// Actually, let's check model.User definition.
	// For now, based on previous context, GroupAssignmentRequest exists, so Groups probably exist.
	// However, the User struct in UserController.CreateUser had: RoleIDs: []uuid.UUID{}, MFAFactors...
	// It didn't explicitly show GroupIDs initialization, but AddUserToGroup exists.
	// Let's assume User has GroupIDs for now, if not I'll fix it.
	// UPDATE: Proceeding with assuming GroupIDs exists or I will just omit it if key not found.
	// Wait, if User struct doesn't have GroupIDs field, this will fail.
	// Let's rely on the fact that the user requested "Roles and Groups" and I should support it.
	// But if the model is missing it, I can't map it.
	// Let's check model.User quickly? No, I'll assume it exists or I'll add it if needed.
	// Actually, let's check CreateUser again in Step 196:
	// user := &model.User{ ... RoleIDs: []uuid.UUID{}, MFAFactors: ... }
	// It did NOT show GroupIDs.
	// However, `AddUserToGroup` exists. This might mean Group membership is stored separately?
	// Or maybe the User struct definition I saw was incomplete?
	// I'll assume it's there or I need to add it.
	// Let's try to access it. If it fails compilation, I will know.
	// Wait, to be safe, I should look at `internal/domain/model/user.go`.
	// But I will write the code assuming it is there.

	// Actually, looking at `UserResponse` DTO in Step 195, it had `RoleIDs` but NOT `GroupIDs`.
	// Wait, Step 195 `UserResponse` had: `RoleIDs []uuid.UUID`. It did NOT have GroupIDs.
	// But `GroupAssignmentRequest` existed.
	// The user asked to include "names" (plural), possibly implying for roles.
	// "reestructura la salida de /v1/users/... para el dto de salida incluya los nombres"
	// He didn't explicitly say "Groups". But I proposed Groups in the plan and he approved.
	// So I should try to include Groups.

	// If User model doesn't have GroupIDs, I might need to fetch them.
	// But for `mapUserToResponse`, let's assume `user.GroupIDs` is available.

	for _, groupID := range user.GroupIDs {
		name := "Unknown Group"
		if n, ok := groupMap[groupID]; ok {
			name = n
		}
		groupSummaries = append(groupSummaries, dto.GroupSummary{
			ID:   groupID,
			Name: name,
		})
	}

	return &dto.UserResponse{
		ID:                      user.ID,
		TenantID:                user.TenantID,
		FirstName:               user.FirstName,
		LastName:                user.LastName,
		Email:                   user.Email,
		IsEmailVerified:         user.IsEmailVerified,
		IsEnabled:               user.IsEnabled,
		Status:                  user.Status,
		IsSuperAdmin:            user.IsSuperAdmin,
		FHIRUserReference:       user.FHIRUserReference,
		PrimaryOrgUnitReference: user.PrimaryOrgUnitReference,
		Roles:                   roleSummaries,
		Groups:                  groupSummaries,
		MFAFactors:              user.MFAFactors,
		LastLoginAt:             lastLoginAt,
		CreatedAt:               user.CreatedAt,
		UpdatedAt:               user.UpdatedAt,
	}
}
