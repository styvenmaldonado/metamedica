package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

type ConsentService interface {
	HasConsent(ctx context.Context, userID, clientID uuid.UUID, scopes []string) (bool, error)
	GrantConsent(ctx context.Context, userID, clientID uuid.UUID, scopes []string) error
	GetConsent(ctx context.Context, userID, clientID uuid.UUID) (*model.Consent, error)
}