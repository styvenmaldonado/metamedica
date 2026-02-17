package handler

import (
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

type SetupPasswordHandler struct {
	controller *controller.SetupPasswordController
}

func NewSetupPasswordHandler(c *controller.SetupPasswordController) *SetupPasswordHandler {
	return &SetupPasswordHandler{controller: c}
}

func (h *SetupPasswordHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/setup-password", h.controller.ShowPage).Methods("GET")
	router.HandleFunc("/setup-password", h.controller.Submit).Methods("POST")
}
