package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
)

type ClientHandler struct {
	controller     *controller.ClientController
	authMiddleware *middleware.AuthMiddleware
}

func NewClientHandler(controller *controller.ClientController, authMiddleware *middleware.AuthMiddleware) *ClientHandler {
	return &ClientHandler{
		controller:     controller,
		authMiddleware: authMiddleware,
	}
}

func (h *ClientHandler) RegisterRoutes(r *mux.Router) {
	s := r.PathPrefix("/v1").Subrouter()

	s.Handle("/clients", h.authMiddleware.RequirePermission(permission.ClientCreate, http.HandlerFunc(h.controller.CreateClient))).Methods(http.MethodPost)
	s.Handle("/clients/{id}", h.authMiddleware.RequirePermission(permission.ClientRead, http.HandlerFunc(h.controller.GetClient))).Methods(http.MethodGet)
	s.Handle("/clients/{id}", h.authMiddleware.RequirePermission(permission.ClientUpdate, http.HandlerFunc(h.controller.UpdateClient))).Methods(http.MethodPut)
	s.Handle("/tenants/{tenantId}/clients", h.authMiddleware.RequirePermission(permission.ClientRead, http.HandlerFunc(h.controller.GetClientsByTenant))).Methods(http.MethodGet)
	s.Handle("/clients/{id}", h.authMiddleware.RequirePermission(permission.ClientDelete, http.HandlerFunc(h.controller.DeleteClient))).Methods(http.MethodDelete)
}
