package handler

import (
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

// APIAuthHandler manages the routing for BFF and API-based authentication flows.
type APIAuthHandler struct {
	loginController *controller.LoginController
}

// NewAPIAuthHandler creates a new APIAuthHandler.
func NewAPIAuthHandler(lc *controller.LoginController) *APIAuthHandler {
	return &APIAuthHandler{
		loginController: lc,
	}
}

// RegisterRoutes adds the BFF and API auth endpoints to the router.
func (h *APIAuthHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/auth/login", h.loginController.StartBFFLoginFlow).Methods("GET")
	router.HandleFunc("/api/v1/auth/callback", h.loginController.HandleBFFCallback).Methods("GET")
	router.HandleFunc("/api/v1/auth/logout", h.loginController.HandleLogout).Methods("GET")
}
