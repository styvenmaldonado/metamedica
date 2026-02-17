package mem

import (
	"context"
	"errors"
	"sync"

	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"

	"github.com/google/uuid"
)

// clientRepository is an in-memory implementation of ClientRepository for placeholder and testing purposes.
type clientRepository struct {
	clients map[string]*model.Client
	mu      sync.RWMutex
}

// NewClientRepository creates a new in-memory client repository with pre-defined clients.
func NewClientRepository() repository.ClientRepository {
	clients := make(map[string]*model.Client)

	// 1. Public Web App Client (for user authentication)
	webAppClientID, _ := uuid.Parse("11111111-1111-1111-1111-111111111111")
	webAppClient := &model.Client{
		ID:                  webAppClientID,
		Name:                "Metamedica Web App",
		ClientID:            "webapp-public-client",
		ClientSecretHash:    "", // Public client, no secret
		Type:                model.SPA,
		IsActive:            true,
		AllowedCallbackURLs: []string{"http://localhost:3000/callback", "https://my-app/callback"},
		AllowedOrigins:      []string{"http://localhost:3000"},
		Trusted:             true,
	}
	clients[webAppClient.ClientID] = webAppClient

	// 2. Confidential M2M Client (for service-to-service auth)
	m2mAppClientID, _ := uuid.Parse("22222222-2222-2222-2222-222222222222")
	tenantID, _ := uuid.Parse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	m2mClient := &model.Client{
		ID:               m2mAppClientID,
		Name:             "Internal Billing Service",
		ClientID:         "billing-internal-m2m",
		ClientSecretHash: "$2a$10$T.H.5b.AS66Vd3FUn2/CqufN5/pAm03S05EGE.vqd2aLp2jZJbY/.", // Hash for "m2m-secret"
		TenantID:         tenantID,
		Type:             model.M2M,
		IsActive:         true,
		Trusted:          false,
	}
	clients[m2mClient.ClientID] = m2mClient

	return &clientRepository{
		clients: clients,
	}
}

func (r *clientRepository) Save(ctx context.Context, client *model.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[client.ClientID] = client
	return nil
}

func (r *clientRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, client := range r.clients {
		if client.ID == id {
			return client, nil
		}
	}
	return nil, nil // Not found
}

func (r *clientRepository) FindByClientID(ctx context.Context, clientID string) (*model.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	client, ok := r.clients[clientID]
	if !ok {
		return nil, nil // Not found
	}
	return client, nil
}

func (r *clientRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var results []*model.Client
	for _, client := range r.clients {
		if client.TenantID == tenantID {
			results = append(results, client)
		}
	}
	return results, nil
}

func (r *clientRepository) Update(ctx context.Context, client *model.Client) error {
	return r.Save(ctx, client) // For in-memory, save is an upsert.
}

func (r *clientRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range r.clients {
		if v.ID == id {
			delete(r.clients, k)
			return nil
		}
	}
	return errors.New("client not found for deletion")
}
