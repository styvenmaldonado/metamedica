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

// GroupController handles HTTP requests related to group management.
type GroupController struct {
	groupService usecase.GroupService
}

// NewGroupController creates a new GroupController.
func NewGroupController(groupService usecase.GroupService) *GroupController {
	return &GroupController{
		groupService: groupService,
	}
}

// CreateGroup handles the creation of a new group.
func (c *GroupController) CreateGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.CreateGroupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	params := usecase.CreateGroupParams{
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}

	group, err := c.groupService.CreateGroup(r.Context(), params)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			apperror.RespondWithError(w, appErr)
		} else {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("An unexpected error occurred"), apperror.ErrCodeInternal))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(dto.NewGroupRes(group)); err != nil {
		log.Printf("Error encoding response for CreateGroup: %v", err)
	}
}

// GetGroup retrieves a group by ID.
func (c *GroupController) GetGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	groupIDStr, ok := vars["groupID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Group ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Group ID format"), apperror.ErrCodeValidation))
		return
	}

	group, err := c.groupService.GetGroup(r.Context(), tenantID, groupID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			apperror.RespondWithError(w, appErr)
		} else {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("An unexpected error occurred"), apperror.ErrCodeInternal))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dto.NewGroupRes(group)); err != nil {
		log.Printf("Error encoding response for GetGroup: %v", err)
	}
}

// ListGroups retrieves all groups for a given tenant.
func (c *GroupController) ListGroups(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	groups, err := c.groupService.ListGroups(r.Context(), tenantID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			apperror.RespondWithError(w, appErr)
		} else {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("An unexpected error occurred"), apperror.ErrCodeInternal))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dto.NewGroupListRes(groups)); err != nil {
		log.Printf("Error encoding response for ListGroups: %v", err)
	}
}

// UpdateGroup handles updating an existing group.
func (c *GroupController) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	groupIDStr, ok := vars["groupID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Group ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Group ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateGroupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	params := usecase.UpdateGroupParams{
		GroupID:     groupID,
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
	}

	group, err := c.groupService.UpdateGroup(r.Context(), params)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			apperror.RespondWithError(w, appErr)
		} else {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("An unexpected error occurred"), apperror.ErrCodeInternal))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dto.NewGroupRes(group)); err != nil {
		log.Printf("Error encoding response for UpdateGroup: %v", err)
	}
}

// DeleteGroup handles deleting a group.
func (c *GroupController) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tenantIDStr, ok := vars["tenantID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	groupIDStr, ok := vars["groupID"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Group ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Group ID format"), apperror.ErrCodeValidation))
		return
	}

	err = c.groupService.DeleteGroup(r.Context(), tenantID, groupID)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			apperror.RespondWithError(w, appErr)
		} else {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("An unexpected error occurred"), apperror.ErrCodeInternal))
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
