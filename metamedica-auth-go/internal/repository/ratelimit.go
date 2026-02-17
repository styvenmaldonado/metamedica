package repository

import (
    "context"
    "time"
)

// RateLimiterRepository define la interfaz para el almacenamiento del rate limiter.
type RateLimiterRepository interface {
    // Incrementa el contador para una clave y devuelve el nuevo valor.
    // Si la clave no existe, la crea con una expiración (TTL) igual a la ventana.
    Increment(ctx context.Context, key string, window time.Duration) (int64, error)
}
