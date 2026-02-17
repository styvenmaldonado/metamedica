package valkey

import (
	"context"
	"log"

	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/redis/go-redis/v9"
)

// Client wraps the Redis client.
type Client struct {
	*redis.Client
}

// New creates and returns a new Valkey (Redis) client.
func New(cfg *config.Config) (*Client, error) {
	opt := &redis.Options{
		Addr:     cfg.ValkeyAddr,
		Password: cfg.ValkeyPassword,
		DB:       cfg.ValkeyDB,
	}

	rdb := redis.NewClient(opt)

	// Verify the connection
	if err := Ping(rdb); err != nil {
		return nil, err
	}

	log.Println("Valkey client connected successfully")
	return &Client{rdb}, nil
}

// Ping checks the connection to the Valkey server.
func Ping(client *redis.Client) error {
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		log.Printf("Failed to ping Valkey: %v", err)
		return err
	}
	return nil
}
