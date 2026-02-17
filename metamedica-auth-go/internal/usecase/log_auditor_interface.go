package usecase

import (
    "context"
    "github.com/metamedica/metamedica-auth-go/internal/domain"
    "github.com/metamedica/metamedica-auth-go/internal/domain/model"
    "github.com/metamedica/metamedica-auth-go/internal/repository"
)

type LogAuditorService interface {
    NewLogEntry(ctx context.Context) AuditBuilder
    FindLogs(ctx context.Context, filters repository.FindAuditLogsFilters) ([]*model.AuditLog, error)
}

type AuditBuilder interface {
    WithActor(id string, actorType domain.ActorType) AuditBuilder
    WithTenant(tenantID string) AuditBuilder
    WithAction(action model.AuditAction) AuditBuilder
    WithTarget(id string, targetType string) AuditBuilder
    WithSourceIP(ip string) AuditBuilder
    WithDetails(details map[string]interface{}) AuditBuilder
    Record() error
}
