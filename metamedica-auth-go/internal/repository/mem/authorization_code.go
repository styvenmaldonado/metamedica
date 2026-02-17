package mem

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// MemAuthorizationCodeStore is an in-memory implementation of AuthorizationCodeStore.
type MemAuthorizationCodeStore struct {
	sync.RWMutex
	codes map[string]*domain.AuthorizationCode
}

// NewAuthorizationCodeStore creates a new MemAuthorizationCodeStore.
func NewAuthorizationCodeStore() repository.AuthorizationCodeStore {
	return &MemAuthorizationCodeStore{
		codes: make(map[string]*domain.AuthorizationCode),
	}
}

// Save saves an authorization code to the store.
func (s *MemAuthorizationCodeStore) Save(ctx context.Context, code *domain.AuthorizationCode, ttl time.Duration) error {
	s.Lock()
	defer s.Unlock()
	s.codes[code.Code] = code
	return nil
}

// Get retrieves an authorization code from the store.
func (s *MemAuthorizationCodeStore) Get(ctx context.Context, code string) (*domain.AuthorizationCode, error) {
	s.RLock()
	defer s.RUnlock()
	if c, ok := s.codes[code]; ok {
		if c.ExpiresAt.Before(time.Now()) {
			return nil, fmt.Errorf("authorization code expired")
		}
		return c, nil
	}
	return nil, fmt.Errorf("authorization code not found")
}

// Delete removes an authorization code from the store.
func (s *MemAuthorizationCodeStore) Delete(ctx context.Context, code string) error {
	s.Lock()
	defer s.Unlock()
	delete(s.codes, code)
	return nil
}
