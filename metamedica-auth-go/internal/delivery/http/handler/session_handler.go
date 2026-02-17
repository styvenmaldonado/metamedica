package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

// SessionHandler manages the routing for BFF session-related endpoints.
type SessionHandler struct {
	controller *controller.SessionController
}

// NewSessionHandler creates a new SessionHandler.
func NewSessionHandler(c *controller.SessionController) *SessionHandler {
	return &SessionHandler{controller: c}
}

// RegisterRoutes adds the session endpoints to the router.
func (h *SessionHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/session/me", h.controller.GetMe).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/session/refresh", h.controller.RefreshSession).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/session/logout", h.controller.Logout).Methods(http.MethodPost)
}
