package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sharelib-jp/workers/internal/platform/config"
)

func ConnectRedis(ctx context.Context, cfg config.Config) (*redis.Client, error) {
	opt := &redis.Options{
		Addr:         cfg.REDIS_HOST + ":" + cfg.REDIS_PORT,
		Password:     cfg.REDIS_PASSWORD,  // no password set
		DB:           cfg.REDIS_DB,        // use default DB
		PoolSize:     cfg.REDIS_POOL_SIZE, // Set the maximum number of connections in the pool
		DialTimeout:  5 * time.Second,     // Set the connection timeout
		ReadTimeout:  5 * time.Second,     // Set the read timeout
		WriteTimeout: 5 * time.Second,     // Set the write timeout
	}

	client := redis.NewClient(opt)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return client, nil
}
