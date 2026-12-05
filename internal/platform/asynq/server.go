package asynq

import (
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"

	utilityAsynq "github.com/sharelib-jp/workers/internal/utility/asynq"
)

func NewServer(
	rdb redis.UniversalClient,
	logger *slog.Logger,
) *asynq.Server {
	cfg := asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"sharelib:utility": 1,
		},
		ShutdownTimeout: 30 * time.Second,
		Logger:          NewLoggerAdapter(logger),
		LogLevel:        asynq.DebugLevel,
	}
	return asynq.NewServerFromRedisClient(rdb, cfg)
}

func NewServeMux(logger *slog.Logger) *asynq.ServeMux {
	h := &utilityAsynq.AsynqHandler{
		Logger: logger,
	}
	mux := asynq.NewServeMux()
	h.HandleUtilityFunc(mux)
	return mux
}
