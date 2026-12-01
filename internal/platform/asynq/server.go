package asynq

import (
	"context"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

func NewServer(
	rdb redis.UniversalClient,
	logger *slog.Logger,
) *asynq.Server {
	cfg := asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"default": 1,
			"test":    1,
		},
		ShutdownTimeout: 30 * time.Second,
		Logger:          NewLoggerAdapter(logger),
		LogLevel:        asynq.DebugLevel,
	}
	return asynq.NewServerFromRedisClient(rdb, cfg)
}

func NewServeMux(logger *slog.Logger) *asynq.ServeMux {
	h := &AsynqHandler{
		logger: logger,
	}
	mux := asynq.NewServeMux()
	mux.HandleFunc("test:echo", h.handleEchoTask)
	mux.HandleFunc("test:ping", h.handlePingTask)
	mux.HandleFunc("test:longsleep", h.handleLongSleepTask)
	return mux
}

type AsynqHandler struct {
	logger *slog.Logger
}

func (h *AsynqHandler) handleEchoTask(ctx context.Context, t *asynq.Task) error {
	h.logger.Info("Received echo task", "payload", string(t.Payload()))
	return nil
}

func (h *AsynqHandler) handlePingTask(ctx context.Context, t *asynq.Task) error {
	h.logger.Info("Received ping task")
	return nil
}

func (h *AsynqHandler) handleLongSleepTask(ctx context.Context, t *asynq.Task) error {
	h.logger.Info("Received long sleep task")

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		h.logger.Warn("Canceled long sleep task", "error", ctx.Err())
		return ctx.Err()

	case <-timer.C:
		h.logger.Error("Finished long sleep task")
		return nil
	}
}
