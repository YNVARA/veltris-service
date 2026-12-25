package redis

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/ynvara/veltris-service/internal/config"
)

// NewClient initializes a Redis client and verifies connectivity with a ping.
func NewClient(cfg *config.Config, log *slog.Logger) (*goredis.Client, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	log.Info("Redis connected", "addr", cfg.RedisAddr, "db", cfg.RedisDB)
	return client, nil
}

// Close cleanly closes the Redis client connection pool.
func Close(client *goredis.Client) error {
	if client == nil {
		return nil
	}
	return client.Close()
}
