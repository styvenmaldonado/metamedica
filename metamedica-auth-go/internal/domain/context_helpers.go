package domain

import (
	"context"
)

// contextKey is a custom type for context keys to avoid collisions.
type contextKey string

const (
	ActorContextKey    contextKey = "actor"
	SourceIPContextKey contextKey = "sourceIP"
)

// GetActorFromContext extracts the Actor from the given context.
// Returns a default SYSTEM actor if not found.
func GetActorFromContext(ctx context.Context) Actor {
	if actor, ok := ctx.Value(ActorContextKey).(Actor); ok {
		return actor
	}
	return Actor{ID: "system", Type: ActorSystem} // Default to system actor
}

// WithActor returns a new context with the given Actor.
func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, ActorContextKey, actor)
}

// GetSourceIPFromContext extracts the Source IP from the given context.
// Returns an empty string if not found.
func GetSourceIPFromContext(ctx context.Context) string {
	if ip, ok := ctx.Value(SourceIPContextKey).(string); ok {
		return ip
	}
	return ""
}
