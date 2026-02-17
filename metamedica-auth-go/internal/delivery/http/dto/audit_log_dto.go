package dto

import "time"

type FindAuditLogsRequest struct {
	TenantID  string    `form:"tenantId" binding:"required"`
	UserID    string    `form:"userId"`
	TargetID  string    `form:"targetId"`
	Action    string    `form:"action"`
	StartDate time.Time `form:"startDate"`
	EndDate   time.Time `form:"endDate"`
	Page      int       `form:"page,default=1"`
	PageSize  int       `form:"pageSize,default=20"`
}

type AuditLogResponse struct {
	ID         string                 `json:"id"`
	Timestamp  time.Time              `json:"timestamp"`
	TenantID   string                 `json:"tenantId"`
	ActorID    string                 `json:"actorId"`
	ActorType  string                 `json:"actorType"`
	Action     string                 `json:"action"`
	TargetID   string                 `json:"targetId,omitempty"`
	TargetType string                 `json:"targetType,omitempty"`
	SourceIP   string                 `json:"sourceIp,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return "validation error on field '" + e.Field + "': " + e.Message
}
