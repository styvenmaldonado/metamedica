package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	userSessionCookieName    = "metamedica_session"
	userSessionTTL           = 24 * time.Hour
	preAuthSessionCookieName = "metamedica_preauth"
	preAuthSessionTTL        = 5 * time.Minute
)

var ErrUserSessionNotFound = errors.New("user session: not found")

// UserSessionManager handles long-lived user login sessions.
type UserSessionManager struct {
	client *redis.Client
	isProd bool
}

// NewUserSessionManager creates a new UserSessionManager.
func NewUserSessionManager(client *redis.Client, appEnv string) *UserSessionManager {
	return &UserSessionManager{
		client: client,
		isProd: appEnv == "production",
	}
}

// SetUserSession creates a new session for the user, storing the user's ID in Redis
// and setting a secure, HttpOnly cookie on the user's browser.
func (m *UserSessionManager) SetUserSession(w http.ResponseWriter, userID uuid.UUID) error {
	sessionToken := uuid.NewString()
	key := userSessionKey(sessionToken)

	// Store the user's ID in Redis.
	if err := m.client.Set(context.Background(), key, userID.String(), userSessionTTL).Err(); err != nil {
		return fmt.Errorf("failed to set user session in redis: %w", err)
	}

	// Set the session token in a cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     userSessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		Expires:  time.Now().Add(userSessionTTL),
		HttpOnly: true,
		Secure:   m.isProd,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// GetUserIDFromSession retrieves the user ID from the session cookie.
// It reads the cookie, looks up the session token in Redis, and returns the user ID.
func (m *UserSessionManager) GetUserIDFromSession(r *http.Request) (uuid.UUID, error) {
	cookie, err := r.Cookie(userSessionCookieName)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return uuid.Nil, ErrUserSessionNotFound
		}
		return uuid.Nil, fmt.Errorf("could not read session cookie: %w", err)
	}

	sessionToken := cookie.Value
	key := userSessionKey(sessionToken)

	userIDStr, err := m.client.Get(context.Background(), key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return uuid.Nil, ErrUserSessionNotFound
		}
		return uuid.Nil, fmt.Errorf("could not get user session from redis: %w", err)
	}

	// Extend the session TTL on activity
	m.client.Expire(context.Background(), key, userSessionTTL)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID found in session: %w", err)
	}

	return userID, nil
}

// ClearUserSession removes the user's session from Redis and clears the cookie.
func (m *UserSessionManager) ClearUserSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(userSessionCookieName)
	if err == nil {
		sessionToken := cookie.Value
		key := userSessionKey(sessionToken)
		m.client.Del(context.Background(), key)
	}

	// Clear the cookie by setting its expiration to the past.
	http.SetCookie(w, &http.Cookie{
		Name:     userSessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   m.isProd,
		SameSite: http.SameSiteLaxMode,
	})
}

// SetPreAuthSession creates a temporary session for MFA flows.
func (m *UserSessionManager) SetPreAuthSession(w http.ResponseWriter, userID uuid.UUID) error {
	sessionToken := uuid.NewString()
	key := preAuthSessionKey(sessionToken)

	if err := m.client.Set(context.Background(), key, userID.String(), preAuthSessionTTL).Err(); err != nil {
		return fmt.Errorf("failed to set pre-auth session in redis: %w", err)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     preAuthSessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		Expires:  time.Now().Add(preAuthSessionTTL),
		HttpOnly: true,
		Secure:   m.isProd,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// GetUserIDFromPreAuthSession retrieves the user ID from the pre-auth session cookie.
// It DOES NOT extend the session TTL.
func (m *UserSessionManager) GetUserIDFromPreAuthSession(r *http.Request) (uuid.UUID, error) {
	cookie, err := r.Cookie(preAuthSessionCookieName)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return uuid.Nil, ErrUserSessionNotFound
		}
		return uuid.Nil, fmt.Errorf("could not read pre-auth session cookie: %w", err)
	}

	sessionToken := cookie.Value
	key := preAuthSessionKey(sessionToken)

	userIDStr, err := m.client.Get(context.Background(), key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return uuid.Nil, ErrUserSessionNotFound
		}
		return uuid.Nil, fmt.Errorf("could not get pre-auth user session from redis: %w", err)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID found in pre-auth session: %w", err)
	}

	return userID, nil
}

// ClearPreAuthSession removes the pre-auth session cookie.
func (m *UserSessionManager) ClearPreAuthSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     preAuthSessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   m.isProd,
		SameSite: http.SameSiteLaxMode,
	})
}

func preAuthSessionKey(token string) string {
	return "session:preauth:" + token
}

func userSessionKey(token string) string {
	return "session:user:" + token
}
