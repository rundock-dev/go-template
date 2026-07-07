// Package redis owns the Redis client.
//
// The client is created once and passed explicitly. New() pings on startup so
// a bad address fails fast.
package redis

import (
	"context"
	"fmt"

	"github.com/rundock-dev/go-template/internal/config"
	goredis "github.com/redis/go-redis/v9"
)

// New creates and verifies a Redis client.
func New(ctx context.Context, cfg config.RedisConfig) (*goredis.Client, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}
