package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
)

// UserHandler provides HTTP handler functions for user-related operations.
type UserHandler struct {
	userController *controller.UserController
	authMiddleware *middleware.AuthMiddleware
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userController *controller.UserController, authMiddleware *middleware.AuthMiddleware) *UserHandler {
	return &UserHandler{
		userController: userController,
		authMiddleware: authMiddleware,
	}
}

// RegisterRoutes registers all user-related HTTP routes with the given mux.
func (h *UserHandler) RegisterRoutes(r *mux.Router) {
	s := r.PathPrefix("/v1").Subrouter()
	// Apply Authentication Middleware to all /v1/users routes (except maybe some public ones if any?)
	// Actually all these seem preserved.
	s.Use(h.authMiddleware.AuthenticationMiddleware)

	// GET /v1/users/me - Get current authenticated user's profile
	s.HandleFunc("/users/me", h.userController.GetMe).Methods(http.MethodGet)

	// POST /v1/users - Create User
	s.Handle("/users", h.authMiddleware.RequirePermission(permission.UserCreate, http.HandlerFunc(h.userController.CreateUser))).Methods(http.MethodPost)

	// GET /v1/users/{id} - Get User by ID
	s.Handle("/users/{id}", h.authMiddleware.RequirePermission(permission.UserRead, http.HandlerFunc(h.userController.GetUser))).Methods(http.MethodGet)

	// PATCH /v1/users/{id} - Update User Metadata
	// Note: This endpoint is defined in the requirements but not implemented in UserService yet.
	s.Handle("/users/{id}", h.authMiddleware.RequirePermission(permission.UserUpdate, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Placeholder for UpdateUser, not in user_service.go yet.
		apperror.RespondWithError(w, apperror.ErrNotImplemented)
	}))).Methods(http.MethodPatch)

	// PUT /v1/users/{id}/status - Change User Status
	s.Handle("/users/{id}/status", h.authMiddleware.RequirePermission(permission.UserStatusUpdate, http.HandlerFunc(h.userController.ChangeUserStatus))).Methods(http.MethodPut)

	// PUT /v1/users/{id}/abac-ref - Update ABAC Reference
	s.Handle("/users/{id}/abac-ref", h.authMiddleware.RequirePermission(permission.UserABACUpdate, http.HandlerFunc(h.userController.UpdateUserABACReference))).Methods(http.MethodPut)

	// POST /v1/password/reset/request - Request Password Reset
	s.HandleFunc("/password/reset/request", h.userController.RequestPasswordReset).Methods(http.MethodPost)

	// POST /v1/password/setup - Setup Password (Magic Link)
	s.HandleFunc("/password/setup", h.userController.SetupPassword).Methods(http.MethodPost)

	// POST /v1/password/reset/complete - Complete Password Reset (not explicitly in requirements but implied)
	s.HandleFunc("/password/reset/complete", h.userController.CompletePasswordReset).Methods(http.MethodPost)

	// POST /v1/users/{id}/mfa/initiate-enrollment - Initiate MFA Enrollment (generates and returns secret/QR)
	s.HandleFunc("/users/{id}/mfa/initiate-enrollment", h.userController.InitiateMFAEnrollment).Methods(http.MethodPost)

	// POST /v1/users/{id}/mfa/complete-enrollment - Complete MFA Enrollment (verifies code and activates MFA)
	s.HandleFunc("/users/{id}/mfa/complete-enrollment", h.userController.CompleteMFAEnrollment).Methods(http.MethodPost)

	// DELETE /v1/users/{id}/mfa/factors/{type} - Deregister MFA Factor (associated with a user ID and type)
	s.Handle("/users/{id}/mfa/factors/{type}", h.authMiddleware.RequirePermission(permission.UserMFAManage, http.HandlerFunc(h.userController.DeregisterMFA))).Methods(http.MethodDelete)

	// POST /v1/users/{id}/roles - Add role to user
	s.Handle("/users/{id}/roles", h.authMiddleware.RequirePermission(permission.UserRoleManage, http.HandlerFunc(h.userController.AddRoleToUser))).Methods(http.MethodPost)

	// DELETE /v1/users/{id}/roles/{roleId} - Remove role from user
	s.Handle("/users/{id}/roles/{roleId}", h.authMiddleware.RequirePermission(permission.UserRoleManage, http.HandlerFunc(h.userController.RemoveRoleFromUser))).Methods(http.MethodDelete)

	// POST /v1/users/{id}/groups - Add user to group
	s.Handle("/users/{id}/groups", h.authMiddleware.RequirePermission(permission.UserGroupManage, http.HandlerFunc(h.userController.AddUserToGroup))).Methods(http.MethodPost)

	// DELETE /v1/users/{id}/groups/{groupId} - Remove user from group
	s.Handle("/users/{id}/groups/{groupId}", h.authMiddleware.RequirePermission(permission.UserGroupManage, http.HandlerFunc(h.userController.RemoveUserFromGroup))).Methods(http.MethodDelete)
}
