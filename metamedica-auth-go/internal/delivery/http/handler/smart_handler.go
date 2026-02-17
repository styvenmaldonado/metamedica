package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"

	"github.com/gorilla/mux"
)

// SmartControllerInterface defines the interface for the smart configuration controller.
type SmartControllerInterface interface {
	GetSmartConfiguration() (*dto.SmartConfigurationDTO, error)
}

// SmartHandler handles HTTP requests for SMART configuration.
type SmartHandler struct {
	controller SmartControllerInterface
}

// NewSmartHandler creates a new SmartHandler.
func NewSmartHandler(controller SmartControllerInterface) *SmartHandler {
	return &SmartHandler{controller: controller}
}

// RegisterRoutes registers the routes for the SMART configuration.
func (h *SmartHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/.well-known/smart-configuration", h.getSmartConfiguration).Methods("GET")
}

func (h *SmartHandler) getSmartConfiguration(w http.ResponseWriter, r *http.Request) {
	config, err := h.controller.GetSmartConfiguration()
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to generate SMART configuration"), apperror.ErrCodeInternal))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(config); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to encode SMART configuration"), apperror.ErrCodeInternal))
	}
}
