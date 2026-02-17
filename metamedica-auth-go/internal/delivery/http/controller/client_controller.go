package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type ClientController struct {
	usecase usecase.ClientUsecase
}

func NewClientController(usecase usecase.ClientUsecase) *ClientController {
	return &ClientController{usecase: usecase}
}

func (c *ClientController) CreateClient(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	client, appErr := c.usecase.CreateClient(r.Context(), req.Name, req.TenantID, req.Type, req.AllowedCallbackURLs, req.Trusted)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dto.ToClientResponse(client))
}

func (c *ClientController) GetClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("client id not found in URL"), apperror.ErrCodeValidation))
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid client id"), apperror.ErrCodeValidation))
		return
	}

	client, appErr := c.usecase.GetClient(r.Context(), id)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.ToClientResponse(client))
}

func (c *ClientController) GetClientsByTenant(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantId"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("tenant id not found in URL"), apperror.ErrCodeValidation))
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid tenant id"), apperror.ErrCodeValidation))
		return
	}

	clients, appErr := c.usecase.GetClientsByTenant(r.Context(), tenantID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.ToClientResponseList(clients))
}

func (c *ClientController) DeleteClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("client id not found in URL"), apperror.ErrCodeValidation))
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid client id"), apperror.ErrCodeValidation))
		return
	}

	if appErr := c.usecase.DeleteClient(r.Context(), id); appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateClient handles updating an existing client.
func (c *ClientController) UpdateClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Client ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Client ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	updatedClient, appErr := c.usecase.UpdateClient(r.Context(), id, req)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.ToClientResponse(updatedClient))
}
