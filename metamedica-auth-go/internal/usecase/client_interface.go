package usecase

import (
	"context"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// ClientUsecase defines the interface for managing client applications.
type ClientUsecase interface {
	CreateClient(ctx context.Context, name string, tenantID uuid.UUID, appType model.ApplicationType, allowedCallbackURLs []string, trusted bool) (*model.Client, *apperror.AppError)
	GetClient(ctx context.Context, id uuid.UUID) (*model.Client, *apperror.AppError)
	GetClientsByTenant(ctx context.Context, tenantID uuid.UUID) ([]*model.Client, *apperror.AppError)
	DeleteClient(ctx context.Context, id uuid.UUID) *apperror.AppError
	UpdateClient(ctx context.Context, id uuid.UUID, updateReq dto.UpdateClientRequest) (*model.Client, *apperror.AppError)
}
