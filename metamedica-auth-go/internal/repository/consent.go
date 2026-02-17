package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// ConsentRepository defines the interface for storing and retrieving user consent.
type ConsentRepository interface {
	// Save creates or updates a consent record.
	Save(ctx context.Context, consent *model.Consent) error
	// FindByUserAndClient retrieves a consent record for a given user and client.
	// It should return an error compatible with repository.ErrNotFound if no record is found.
	FindByUserAndClient(ctx context.Context, userID, clientID uuid.UUID) (*model.Consent, error)
}
