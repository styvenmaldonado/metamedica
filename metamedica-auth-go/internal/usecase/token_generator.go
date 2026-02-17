package usecase

import (
	"context"

	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// referenceTokenGenerator is an implementation of TokenGenerator that creates opaque tokens.
type referenceTokenGenerator struct{}

// NewReferenceTokenGenerator creates a new referenceTokenGenerator.
func NewReferenceTokenGenerator() TokenGenerator {
	return &referenceTokenGenerator{}
}

// Generate creates a secure, random, URL-safe string to be used as a reference token.
func (s *referenceTokenGenerator) Generate(ctx context.Context, claims *model.AccessTokenClaims) (string, error) {
	// The token length can be adjusted based on security requirements.
	// 32 bytes (256 bits) is a common and secure choice.
	return crypto.GenerateRandomString(32)
}