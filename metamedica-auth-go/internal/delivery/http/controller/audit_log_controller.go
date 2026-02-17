package controller

import (
	"context"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type AuditLogController struct {
	service usecase.LogAuditorService
}

func NewAuditLogController(service usecase.LogAuditorService) *AuditLogController {
	return &AuditLogController{service: service}
}

func (c *AuditLogController) Find(ctx context.Context, req *dto.FindAuditLogsRequest) ([]dto.AuditLogResponse, error) {
	filters := repository.FindAuditLogsFilters{
		TenantID:  req.TenantID,
		UserID:    req.UserID,
		TargetID:  req.TargetID,
		Action:    req.Action,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	logs, err := c.service.FindLogs(ctx, filters)
	if err != nil {
		return nil, err
	}

	return toAuditLogResponseList(logs), nil
}

func toAuditLogResponseList(logs []*model.AuditLog) []dto.AuditLogResponse {
	res := make([]dto.AuditLogResponse, len(logs))
	for i, log := range logs {
		res[i] = dto.AuditLogResponse{
			ID:         log.ID,
			Timestamp:  log.Timestamp,
			TenantID:   log.TenantID,
			ActorID:    log.ActorID,
			ActorType:  string(log.ActorType),
			Action:     string(log.Action),
			TargetID:   log.TargetID,
			TargetType: log.TargetType,
			SourceIP:   log.SourceIP,
			Details:    log.Details,
		}
	}
	return res
}
