package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
)

// GroupHandler provides HTTP handler functions for group-related operations.
type GroupHandler struct {
	groupController *controller.GroupController
	authMiddleware  *middleware.AuthMiddleware
}

// NewGroupHandler creates a new GroupHandler.
func NewGroupHandler(groupController *controller.GroupController, authMiddleware *middleware.AuthMiddleware) *GroupHandler {
	return &GroupHandler{
		groupController: groupController,
		authMiddleware:  authMiddleware,
	}
}

// RegisterRoutes registers all group-related HTTP routes with the given mux.
func (h *GroupHandler) RegisterRoutes(r *mux.Router) {
	s := r.PathPrefix("/v1/tenants/{tenantID}/groups").Subrouter()

	// Apply Auth Middleware (Authentication)
	s.Use(h.authMiddleware.AuthenticationMiddleware)

	// POST /v1/tenants/{tenantID}/groups - Create Group
	s.Handle("", h.authMiddleware.RequirePermission(permission.GroupWrite, http.HandlerFunc(h.groupController.CreateGroup))).Methods(http.MethodPost)

	// GET /v1/tenants/{tenantID}/groups - List Groups
	s.Handle("", h.authMiddleware.RequirePermission(permission.GroupRead, http.HandlerFunc(h.groupController.ListGroups))).Methods(http.MethodGet)

	// GET /v1/tenants/{tenantID}/groups/{groupID} - Get Group
	s.Handle("/{groupID}", h.authMiddleware.RequirePermission(permission.GroupRead, http.HandlerFunc(h.groupController.GetGroup))).Methods(http.MethodGet)

	// PUT /v1/tenants/{tenantID}/groups/{groupID} - Update Group
	s.Handle("/{groupID}", h.authMiddleware.RequirePermission(permission.GroupWrite, http.HandlerFunc(h.groupController.UpdateGroup))).Methods(http.MethodPut)

	// DELETE /v1/tenants/{tenantID}/groups/{groupID} - Delete Group
	s.Handle("/{groupID}", h.authMiddleware.RequirePermission(permission.GroupWrite, http.HandlerFunc(h.groupController.DeleteGroup))).Methods(http.MethodDelete)
}
