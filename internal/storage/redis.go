package storage

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/pkg/logger"
)

var Redis *redis.Client

func ConnectRedis(cfg *config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	logger.Log.Info("Redis connected")
	Redis = client
	return client, nil
}
