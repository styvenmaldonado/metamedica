package usecase

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

type consentService struct {
	consentRepo repository.ConsentRepository
}

func NewConsentService(consentRepo repository.ConsentRepository) ConsentService {
	return &consentService{
		consentRepo: consentRepo,
	}
}

func (s *consentService) HasConsent(ctx context.Context, userID, clientID uuid.UUID, scopes []string) (bool, error) {
	consent, err := s.consentRepo.FindByUserAndClient(ctx, userID, clientID)
	if err != nil {
		if errors.Is(err, repository.ErrConsentNotFound) {
			return false, nil
		}
		return false, err
	}

	if consent == nil {
		return false, nil
	}

	for _, scope := range scopes {
		if !slices.Contains(consent.GrantedScopes, scope) {
			return false, nil
		}
	}

	return true, nil
}

func (s *consentService) GrantConsent(ctx context.Context, userID, clientID uuid.UUID, scopes []string) error {
	consent, err := s.consentRepo.FindByUserAndClient(ctx, userID, clientID)
	if err != nil {
		if !errors.Is(err, repository.ErrConsentNotFound) {
			return err
		}
		err = nil // Clear the error if it's just not found
	}

	if consent == nil {
		consent = &model.Consent{
			UserID:        userID,
			ClientID:      clientID,
			GrantedScopes: scopes,
		}
	} else {
		for _, scope := range scopes {
			if !slices.Contains(consent.GrantedScopes, scope) {
				consent.GrantedScopes = append(consent.GrantedScopes, scope)
			}
		}
	}

	return s.consentRepo.Save(ctx, consent)
}

func (s *consentService) GetConsent(ctx context.Context, userID, clientID uuid.UUID) (*model.Consent, error) {
	return s.consentRepo.FindByUserAndClient(ctx, userID, clientID)
}