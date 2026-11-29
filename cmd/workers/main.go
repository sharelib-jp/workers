package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/sharelib-jp/workers/internal/platform/config"
	"github.com/sharelib-jp/workers/internal/platform/logger"
	"github.com/sharelib-jp/workers/internal/platform/postgres"
	"github.com/sharelib-jp/workers/internal/platform/redis"
)

func main() {
	config := &config.Config{}
	err := config.Load()
	if err != nil {
		panic(err)
	}

	appLogger := logger.New(*config).With(
		slog.String("service", "worker"),
	)
	slog.SetDefault(appLogger)

	appLogger.Info("Application is starting...")

	db, err := postgres.ConnectPostgres(*config)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("failed to get sql db", "error", err)
		return
	}
	defer sqlDB.Close()

	ctx := context.Background()
	rdb, err := redis.ConnectRedis(ctx, *config)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		return
	}
	defer rdb.Close()

	if err := rdb.Set(ctx, "key", "value", 10*time.Minute).Err(); err != nil {
		slog.Error("failed to set key", slog.Any("error", err))
	}
}
