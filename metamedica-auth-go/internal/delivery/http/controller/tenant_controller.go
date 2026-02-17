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
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// TenantController handles HTTP requests related to tenant management.
type TenantController struct {
	tenantService usecase.TenantUseCase
}

// NewTenantController creates a new TenantController.
func NewTenantController(tenantService usecase.TenantUseCase) *TenantController {
	return &TenantController{
		tenantService: tenantService,
	}
}

// ProvisionTenant handles the creation of a new tenant.
func (c *TenantController) ProvisionTenant(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body: "+err.Error()), apperror.ErrCodeValidation))
		return
	}

	// Basic validation for required fields
	if req.Name == "" || req.SecurityConfig.TokenTTLSeconds == 0 {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Missing required tenant fields (name, token_ttl_seconds)"), apperror.ErrCodeValidation))
		return
	}

	tenant := &model.Tenant{
		DocType:  "tenant", // Default doc_type for DynamoDB single-table design
		Name:     req.Name,
		IsActive: req.IsActive,
		SecurityConfig: model.SecurityConfig{
			TokenTTLSeconds:         req.SecurityConfig.TokenTTLSeconds,
			MFAEnforcementStatus:    req.SecurityConfig.MFAEnforcementStatus,
			PasswordComplexityRegex: req.SecurityConfig.PasswordComplexityRegex,
		},
		FHIRConfig: model.FHIRConfig{
			FHIRBaseURL: req.FHIRConfig.FHIRBaseURL,
		},
		ClientIDsRegistered: []uuid.UUID{}, // Initial empty list
	}

	createdTenant, appErr := c.tenantService.ProvisionTenant(r.Context(), tenant)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(mapTenantToResponse(createdTenant)); err != nil {
		log.Printf("Error encoding response for ProvisionTenant: %v", err)
	}
}

// GetTenant handles retrieving a tenant by ID.
func (c *TenantController) GetTenant(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := mux.Vars(r)["id"]
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	tenant, appErr := c.tenantService.GetTenantByID(r.Context(), tenantID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}
	if tenant == nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant not found"), apperror.ErrCodeTenantNotFound))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(mapTenantToResponse(tenant)); err != nil {
		log.Printf("Error encoding response for GetTenant: %v", err)
	}
}

// UpdateTenantPolicy handles updating general policies for a tenant.
func (c *TenantController) UpdateTenantPolicy(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := mux.Vars(r)["id"]
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateTenantPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body: "+err.Error()), apperror.ErrCodeValidation))
		return
	}

	usecaseDTO := usecase.UpdateTenantPolicyDTO{
		Name:                    req.Name,
		FHIRBaseURL:             req.FHIRBaseURL,
		TokenTTLSeconds:         req.TokenTTLSeconds,
		PasswordComplexityRegex: req.PasswordComplexityRegex,
	}

	// Check if MFAEnforcementStatus is being updated
	if req.MFAEnforcementStatus != nil {
		// Call UpdateTenantMFAPolicy specifically
		_, appErr := c.tenantService.UpdateTenantMFAPolicy(r.Context(), tenantID, *req.MFAEnforcementStatus)
		if appErr != nil {
			apperror.RespondWithError(w, appErr)
			return
		}
	}

	// Only call UpdateTenantPolicy if other fields are present, otherwise MFA update is enough
	if req.Name != nil || req.FHIRBaseURL != nil || req.TokenTTLSeconds != nil || req.PasswordComplexityRegex != nil {
		_, appErr := c.tenantService.UpdateTenantPolicy(r.Context(), tenantID, usecaseDTO)
		if appErr != nil {
			apperror.RespondWithError(w, appErr)
			return
		}
	}

	// Fetch the updated tenant to return the latest state
	updatedTenant, appErr := c.tenantService.GetTenantByID(r.Context(), tenantID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}
	if updatedTenant == nil { // Should not happen if previous updates were successful
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Tenant not found after update"), apperror.ErrCodeTenantNotFound))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(mapTenantToResponse(updatedTenant)); err != nil {
		log.Printf("Error encoding response for UpdateTenantPolicy: %v", err)
	}
}

// ChangeTenantStatus handles activating or deactivating a tenant.
func (c *TenantController) ChangeTenantStatus(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := mux.Vars(r)["id"]
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.ChangeTenantStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body: "+err.Error()), apperror.ErrCodeValidation))
		return
	}

	_, appErr := c.tenantService.ChangeTenantStatus(r.Context(), tenantID, req.IsActive)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteTenant handles the deletion of a tenant.
func (c *TenantController) DeleteTenant(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := mux.Vars(r)["id"]
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.tenantService.DeleteTenant(r.Context(), tenantID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper to map model.Tenant to dto.TenantResponse
func mapTenantToResponse(tenant *model.Tenant) *dto.TenantResponse {
	if tenant == nil {
		return nil
	}

	return &dto.TenantResponse{
		ID:       tenant.ID,
		DocType:  tenant.DocType,
		Name:     tenant.Name,
		IsActive: tenant.IsActive,
		SecurityConfig: dto.TenantSecurityConfig{
			TokenTTLSeconds:         tenant.SecurityConfig.TokenTTLSeconds,
			MFAEnforcementStatus:    tenant.SecurityConfig.MFAEnforcementStatus,
			PasswordComplexityRegex: tenant.SecurityConfig.PasswordComplexityRegex,
		},
		FHIRConfig: dto.TenantFHIRConfig{
			FHIRBaseURL: tenant.FHIRConfig.FHIRBaseURL,
		},
		ClientIDsRegistered: tenant.ClientIDsRegistered,
		UpdatedAt:           tenant.UpdatedAt,
	}
}
