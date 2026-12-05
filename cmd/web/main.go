package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	taskqueue "github.com/sharelib-jp/workers/internal/platform/asynq"
	"github.com/sharelib-jp/workers/internal/platform/config"
	"github.com/sharelib-jp/workers/internal/platform/http"
	"github.com/sharelib-jp/workers/internal/platform/logger"
	"github.com/sharelib-jp/workers/internal/platform/postgres"
	"github.com/sharelib-jp/workers/internal/platform/redis"
	utilityAsynq "github.com/sharelib-jp/workers/internal/utility/asynq"
)

func main() {
	config := &config.Config{}
	err := config.Load()
	if err != nil {
		panic(err)
	}

	appLogger := logger.New(*config).With(
		slog.String("service", "web"),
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

	asynqClient := taskqueue.NewClient(rdb)

	sigCtx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	// Test asynq
	echoTask, err := utilityAsynq.CreateUtilityEchoTask("hello")
	if err != nil {
		appLogger.Error("failed to create echo task", "error", err)
		return
	}

	tasks := []*asynq.Task{
		echoTask,
		utilityAsynq.CreateUtilityLongSleepTask(),
		utilityAsynq.CreateUtilityPingTask(),
	}
	for _, task := range tasks {
		info, err := asynqClient.EnqueueContext(
			ctx,
			task,
			asynq.Queue("sharelib:utility"),
		)
		if err != nil {
			appLogger.Error("failed to enqueue task",
				"type", task.Type(),
				"error", err,
			)
			continue
		}

		appLogger.Info("task enqueued",
			"type", task.Type(),
			"id", info.ID,
			"queue", info.Queue,
		)
	}

	e := http.New(*config, sigCtx, appLogger)
	sc := http.NewEchoStartConfig(*config)
	if err := sc.Start(sigCtx, e); err != nil {
		appLogger.Error("failed to start echo server", "error", err)
	}
}
