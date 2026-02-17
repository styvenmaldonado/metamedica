package handler

import (
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

type PasswordResetHandler struct {
	controller *controller.PasswordResetController
}

func NewPasswordResetHandler(controller *controller.PasswordResetController) *PasswordResetHandler {
	return &PasswordResetHandler{controller: controller}
}

func (h *PasswordResetHandler) RegisterRoutes(router *mux.Router) {
	// Forgot Password Page (Enter Email)
	router.HandleFunc("/request-password-reset", h.controller.RequestPage).Methods("GET")
	router.HandleFunc("/request-password-reset", h.controller.RequestSubmit).Methods("POST")

	// Reset Password Page (Enter New Password)
	router.HandleFunc("/reset-password", h.controller.ResetPage).Methods("GET")
	router.HandleFunc("/reset-password", h.controller.ResetSubmit).Methods("POST")
}
