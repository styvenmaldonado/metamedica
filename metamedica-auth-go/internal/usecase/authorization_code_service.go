package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// AuthorizationCodeService implements the AuthorizationCodeServiceInterface.
type AuthorizationCodeService struct {
	repo           repository.AuthorizationCodeStore
	clientRepo     repository.ClientRepository
	consentService ConsentService
	ttl            time.Duration
}

// NewAuthorizationCodeService creates a new AuthorizationCodeService.
func NewAuthorizationCodeService(repo repository.AuthorizationCodeStore, clientRepo repository.ClientRepository, consentService ConsentService, ttl time.Duration) AuthorizationCodeServiceInterface {
	return &AuthorizationCodeService{
		repo:           repo,
		clientRepo:     clientRepo,
		consentService: consentService,
		ttl:            ttl,
	}
}

// CreateAuthorizationCode generates, stores, and returns a new authorization code.
func (s *AuthorizationCodeService) CreateAuthorizationCode(
	ctx context.Context,
	userID, clientID uuid.UUID,
	redirectURI, scope, codeChallenge, codeChallengeMethod, launch string,
) (*domain.AuthorizationCode, error) {
	client, err := s.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	if !client.Trusted {
		scopes := strings.Fields(scope)
		hasConsent, err := s.consentService.HasConsent(ctx, userID, clientID, scopes)
		if err != nil {
			return nil, fmt.Errorf("failed to check consent: %w", err)
		}
		if !hasConsent {
			return nil, apperror.NewAppError(errors.New("consent required"), apperror.ErrCodeConsentRequired)
		}
	}

	if !slices.Contains(client.AllowedCallbackURLs, redirectURI) {
		return nil, errors.New("invalid_redirect_uri")
	}

	codeValue, err := generateSecureRandomString(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate authorization code: %w", err)
	}

	authCode := &domain.AuthorizationCode{
		Code:                codeValue,
		UserID:              userID,
		ClientID:            clientID,
		RedirectURI:         redirectURI,
		ExpiresAt:           time.Now().Add(s.ttl),
		Scope:               scope,
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: codeChallengeMethod,
		LaunchID:            launch,
	}

	if err := s.repo.Save(ctx, authCode, s.ttl); err != nil {
		return nil, fmt.Errorf("failed to save authorization code: %w", err)
	}

	return authCode, nil
}

// VerifyAuthorizationCode checks the validity of an authorization code and the PKCE verifier.
// If valid, it returns the code details and deletes the code from the repository.
func (s *AuthorizationCodeService) VerifyAuthorizationCode(
	ctx context.Context,
	code, codeVerifier, redirectURI string,
	clientID uuid.UUID,
) (*domain.AuthorizationCode, error) {
	authCode, err := s.repo.Get(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("invalid authorization code: %w", err)
	}

	// Ensure the code is not expired.
	if time.Now().After(authCode.ExpiresAt) {
		// As a security measure, delete the expired code to prevent further attempts.
		s.repo.Delete(ctx, code) //nolint:errcheck
		return nil, fmt.Errorf("authorization code has expired")
	}

	// Validate client ID and redirect URI.
	if authCode.ClientID != clientID {
		return nil, fmt.Errorf("client ID mismatch")
	}
	if authCode.RedirectURI != redirectURI {
		return nil, fmt.Errorf("redirect URI mismatch")
	}

	// Validate the PKCE code challenge.
	if !crypto.ValidatePKCE(codeVerifier, authCode.CodeChallenge, authCode.CodeChallengeMethod) {
		return nil, fmt.Errorf("invalid code verifier")
	}

	// The code is valid and verified. Delete it to make it single-use.
	if err := s.repo.Delete(ctx, code); err != nil {
		// If deletion fails, we have a problem. The token should not be issued
		// as the code might be reused.
		return nil, fmt.Errorf("failed to delete used authorization code: %w", err)
	}

	return authCode, nil
}

// generateSecureRandomString creates a cryptographically secure random string of the specified length.
func generateSecureRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}