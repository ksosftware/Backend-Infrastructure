package database

import (
	"context"
	"fmt"
	"time"

	"backend-template/internal/config"
	"backend-template/pkg/logger"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis(cfg *config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	Redis = client
	logger.Info("Redis bağlantısı başarılı")

	return client, nil
}
