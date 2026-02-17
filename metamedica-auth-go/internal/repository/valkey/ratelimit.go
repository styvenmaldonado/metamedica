package valkey

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type ValkeyRateLimiter struct {
	client *redis.Client
}

func NewValkeyRateLimiter(client *redis.Client) *ValkeyRateLimiter {
	return &ValkeyRateLimiter{client: client}
}

// Lua script for atomic INCR and EXPIRE
var rateLimitScript = redis.NewScript(`
	local current = redis.call('INCR', KEYS[1])
	if current == 1 then
		redis.call('EXPIRE', KEYS[1], ARGV[1])
	end
	return current
`)

func (r *ValkeyRateLimiter) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	windowSeconds := strconv.FormatInt(int64(window.Seconds()), 10)
	
	result, err := rateLimitScript.Run(ctx, r.client, []string{key}, windowSeconds).Result()
	if err != nil {
		return 0, err
	}

	count, ok := result.(int64)
	if !ok {
		return 0, redis.Nil // Or a more specific error
	}

	return count, nil
}
