package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
)

type IntrospectionHandler struct {
	controller     *controller.IntrospectionController
	authMiddleware *middleware.AuthMiddleware
}

func NewIntrospectionHandler(c *controller.IntrospectionController, am *middleware.AuthMiddleware) *IntrospectionHandler {
	return &IntrospectionHandler{
		controller:     c,
		authMiddleware: am,
	}
}

func (h *IntrospectionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Method Not Allowed"), apperror.ErrCodeValidation))
		return
	}

	resp, err := h.controller.Introspect(r)
	if err != nil {
		// The controller logic is designed to not return errors for spec compliance,
		// but we handle it just in case of unexpected issues like form parsing.
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Internal Server Error"), apperror.ErrCodeInternal))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *IntrospectionHandler) RegisterRoutes(router *mux.Router) {
	// Apply AuthenticationMiddleware to strictly require a valid token to call this endpoint.
	router.Handle("/v1/introspect", h.authMiddleware.AuthenticationMiddleware(h)).Methods(http.MethodPost)
}
