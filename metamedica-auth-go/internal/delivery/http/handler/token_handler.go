package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
)

// TokenHandler manages the routing for token-related endpoints.
type TokenHandler struct {
	controller *controller.TokenController
	rateLimiterMiddleware mux.MiddlewareFunc
}

// NewTokenHandler creates a new TokenHandler.
func NewTokenHandler(c *controller.TokenController, rlMw mux.MiddlewareFunc) *TokenHandler {
	return &TokenHandler{
		controller: c,
		rateLimiterMiddleware: rlMw,
	}
}

// RegisterRoutes adds the token endpoints to the router.
func (h *TokenHandler) RegisterRoutes(router *mux.Router) {
	// Apply rate limiting to the /v1/token POST route
	tokenPostRouter := router.Methods(http.MethodPost).Subrouter()
	tokenPostRouter.Use(h.rateLimiterMiddleware)
	tokenPostRouter.HandleFunc("/v1/token", h.controller.HandleTokenRequest)
	
	// Register other routes without rate limiting
	router.HandleFunc("/v1/revoke", h.controller.HandleRevokeRequest).Methods(http.MethodPost)
	// The /v1/admin/revoke/{user_id} endpoint is not implemented in the controller yet.
}
