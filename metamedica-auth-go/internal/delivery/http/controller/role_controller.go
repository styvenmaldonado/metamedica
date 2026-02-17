package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type RoleController struct {
	service usecase.RoleUseCase
}

func NewRoleController(service usecase.RoleUseCase) *RoleController {
	return &RoleController{
		service: service,
	}
}

func (c *RoleController) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeValidation))
		return
	}

	role, err := c.service.CreateRole(r.Context(), req.TenantID, req.Name, req.Description, req.Permissions)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeValidation))
		return
	}

	res := dto.RoleResponse{
		ID:          role.ID,
		TenantID:    role.TenantID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.String(),
		UpdatedAt:   role.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("Error encoding response for CreateRole: %v", err)
	}
}

func (c *RoleController) GetRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid role id"), apperror.ErrCodeValidation))
		return
	}

	role, appErr := c.service.GetRole(r.Context(), id)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	res := dto.RoleResponse{
		ID:          role.ID,
		TenantID:    role.TenantID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.String(),
		UpdatedAt:   role.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("Error encoding response for GetRole: %v", err)
	}
}

func (c *RoleController) UpdateRoleMetadata(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid role id"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateRoleMetadataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeValidation))
		return
	}

	role, appErr := c.service.UpdateRoleMetadata(r.Context(), id, req.Name, req.Description)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	res := dto.RoleResponse{
		ID:          role.ID,
		TenantID:    role.TenantID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.String(),
		UpdatedAt:   role.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("Error encoding response for UpdateRoleMetadata: %v", err)
	}
}

func (c *RoleController) UpdateRolePermissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid role id"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateRolePermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeValidation))
		return
	}

	role, appErr := c.service.UpdateRolePermissions(r.Context(), id, req.Permissions)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	res := dto.RoleResponse{
		ID:          role.ID,
		TenantID:    role.TenantID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.String(),
		UpdatedAt:   role.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("Error encoding response for UpdateRolePermissions: %v", err)
	}
}

func (c *RoleController) DeleteRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("invalid role id"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.service.DeleteRole(r.Context(), id)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
