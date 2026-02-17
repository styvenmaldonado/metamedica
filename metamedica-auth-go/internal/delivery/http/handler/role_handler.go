package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

type RoleHandler struct {
	controller *controller.RoleController
}

func NewRoleHandler(controller *controller.RoleController) *RoleHandler {
	return &RoleHandler{
		controller: controller,
	}
}

func (h *RoleHandler) RegisterRoutes(r *mux.Router) {
	s := r.PathPrefix("/v1/roles").Subrouter()
	s.HandleFunc("", h.controller.CreateRole).Methods(http.MethodPost)
	s.HandleFunc("/{id}", h.controller.GetRole).Methods(http.MethodGet)
	s.HandleFunc("/{id}", h.controller.UpdateRoleMetadata).Methods(http.MethodPatch)
	s.HandleFunc("/{id}/permissions", h.controller.UpdateRolePermissions).Methods(http.MethodPut)
	s.HandleFunc("/{id}", h.controller.DeleteRole).Methods(http.MethodDelete)
}
