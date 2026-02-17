package repository

import (
	"context"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"time"
)

type FindAuditLogsFilters struct {
	TenantID    string
	UserID      string
	TargetID    string
	Action      string
	StartDate   time.Time
	EndDate     time.Time
	Page        int
	PageSize    int
}

type AuditLogRepository interface {
	Save(ctx context.Context, log *model.AuditLog) error
	Find(ctx context.Context, filters FindAuditLogsFilters) ([]*model.AuditLog, error)
}