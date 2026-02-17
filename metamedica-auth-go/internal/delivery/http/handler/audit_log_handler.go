package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/middleware"
	"github.com/metamedica/metamedica-auth-go/internal/domain/permission"
)

type AuditLogHandler struct {
	controller     *controller.AuditLogController
	authMiddleware *middleware.AuthMiddleware
}

func NewAuditLogHandler(controller *controller.AuditLogController, authMiddleware *middleware.AuthMiddleware) *AuditLogHandler {
	return &AuditLogHandler{
		controller:     controller,
		authMiddleware: authMiddleware,
	}
}

func (h *AuditLogHandler) RegisterRoutes(router *mux.Router) {
	// Assuming this will be under a protected sub-router, e.g., /api/v1
	s := router.PathPrefix("/v1/audit-logs").Subrouter()
	s.Use(h.authMiddleware.AuthenticationMiddleware)

	s.Handle("", h.authMiddleware.RequirePermission(permission.AuditLogRead, http.HandlerFunc(h.find))).Methods("GET")
}

func (h *AuditLogHandler) find(w http.ResponseWriter, r *http.Request) {
	req, err := parseFindAuditLogsRequest(r)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeValidation))
		return
	}

	logs, err := h.controller.Find(r.Context(), req)
	if err != nil {
		// Replace with a proper error handler that maps domain errors to status codes
		apperror.RespondWithError(w, apperror.NewAppError(err, apperror.ErrCodeInternal))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(logs)
}

func parseFindAuditLogsRequest(r *http.Request) (*dto.FindAuditLogsRequest, error) {
	q := r.URL.Query()

	req := &dto.FindAuditLogsRequest{
		TenantID: q.Get("tenantId"),
		UserID:   q.Get("userId"),
		TargetID: q.Get("targetId"),
		Action:   q.Get("action"),
	}

	// TenantID is optional.
	// - Regular Tenant: If empty, Service defaults to actor's TenantID.
	// - Master Tenant: If empty, typically returns no results (due to DB indexing, unless using Scan). Must specify TenantID to view logs.

	if startDateStr := q.Get("startDate"); startDateStr != "" {
		t, err := time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			return nil, &dto.ValidationError{Field: "startDate", Message: "must be in RFC3339 format"}
		}
		req.StartDate = t
	}

	if endDateStr := q.Get("endDate"); endDateStr != "" {
		t, err := time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			return nil, &dto.ValidationError{Field: "endDate", Message: "must be in RFC3339 format"}
		}
		req.EndDate = t
	}

	if pageStr := q.Get("page"); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			return nil, &dto.ValidationError{Field: "page", Message: "must be a positive integer"}
		}
		req.Page = p
	} else {
		req.Page = 1
	}

	if pageSizeStr := q.Get("pageSize"); pageSizeStr != "" {
		ps, err := strconv.Atoi(pageSizeStr)
		if err != nil || ps < 1 {
			return nil, &dto.ValidationError{Field: "pageSize", Message: "must be a positive integer"}
		}
		req.PageSize = ps
	} else {
		req.PageSize = 20
	}

	return req, nil
}
