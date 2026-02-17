package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session: not found")

// State holds the data for an in-flight authorization flow.
type State struct {
	CodeVerifier string `json:"code_verifier"`
	ClientID     string `json:"client_id"`
	RedirectURI  string `json:"redirect_uri"`
	Scope        string `json:"scope,omitempty"`
	Launch       string `json:"launch,omitempty"`
	Audience     string `json:"audience,omitempty"`
}

// Manager handles server-side session data for OAuth 2.0 flows.
type Manager struct {
	client *redis.Client
	ttl    time.Duration
}

// NewManager creates a new session manager.
func NewManager(client *redis.Client) *Manager {
	return &Manager{
		client: client,
		ttl:    10 * time.Minute, // Sessions for login flows are short-lived
	}
}

// SetState stores the state for the authorization flow.
func (m *Manager) SetState(ctx context.Context, key string, state *State) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("session: could not marshal state: %w", err)
	}

	return m.client.Set(ctx, sessionKey(key), string(data), m.ttl).Err()
}

// GetState retrieves the state and deletes the session entry to prevent reuse.
func (m *Manager) GetState(ctx context.Context, key string) (*State, error) {
	valkeyKey := sessionKey(key)

	res, err := m.client.GetDel(ctx, valkeyKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("session: could not get state from valkey: %w", err)
	}
	if res == "" {
		return nil, ErrSessionNotFound
	}

	var s State
	if err := json.Unmarshal([]byte(res), &s); err != nil {
		return nil, fmt.Errorf("session: could not unmarshal state: %w", err)
	}

	return &s, nil
}

func sessionKey(key string) string {
	return "session:auth:" + key
}
