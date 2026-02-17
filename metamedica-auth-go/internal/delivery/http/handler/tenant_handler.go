package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
)

// TenantHandler provides HTTP handler functions for tenant-related operations.
type TenantHandler struct {
	tenantController *controller.TenantController
	authMiddleware   *middleware.AuthMiddleware
}

// NewTenantHandler creates a new TenantHandler.
// NewTenantHandler creates a new TenantHandler.
func NewTenantHandler(tenantController *controller.TenantController, authMiddleware *middleware.AuthMiddleware) *TenantHandler {
	return &TenantHandler{
		tenantController: tenantController,
		authMiddleware:   authMiddleware,
	}
}

// RegisterRoutes registers all tenant-related HTTP routes with the given mux.
func (h *TenantHandler) RegisterRoutes(r *mux.Router) {
	s := r.PathPrefix("/v1/tenants").Subrouter()
	s.Use(h.authMiddleware.AuthenticationMiddleware)

	// POST /v1/tenants - Provision Tenant
	s.Handle("", h.authMiddleware.RequirePermission(permission.TenantCreate, http.HandlerFunc(h.tenantController.ProvisionTenant))).Methods(http.MethodPost)

	// GET /v1/tenants/{id} - Get Tenant
	s.Handle("/{id}", h.authMiddleware.RequirePermission(permission.TenantRead, http.HandlerFunc(h.tenantController.GetTenant))).Methods(http.MethodGet)

	// PATCH /v1/tenants/{id}/policy - Update Policies
	s.Handle("/{id}/policy", h.authMiddleware.RequirePermission(permission.TenantPolicyUpdate, http.HandlerFunc(h.tenantController.UpdateTenantPolicy))).Methods(http.MethodPatch)

	// PUT /v1/tenants/{id}/status - Change Status
	s.Handle("/{id}/status", h.authMiddleware.RequirePermission(permission.TenantStatusUpdate, http.HandlerFunc(h.tenantController.ChangeTenantStatus))).Methods(http.MethodPut)

	// DELETE /v1/tenants/{id} - Delete Tenant
	s.Handle("/{id}", h.authMiddleware.RequirePermission(permission.TenantDelete, http.HandlerFunc(h.tenantController.DeleteTenant))).Methods(http.MethodDelete)
}
