package asynq

import (
	"context"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
)

type AsynqHandler struct {
	Logger *slog.Logger
}

func (h *AsynqHandler) HandleUtilityFunc(mux *asynq.ServeMux) {
	mux.HandleFunc(TypeUtilityEcho, h.HandleUtilityEchoTask)
	mux.HandleFunc(TypeUtilityPing, h.HandleUtilityPingTask)
	mux.HandleFunc(TypeUtilityLongSleep, h.HandleUtilityLongSleepTask)
}

func (h *AsynqHandler) HandleUtilityEchoTask(ctx context.Context, t *asynq.Task) error {
	h.Logger.Info("Received echo task", "payload", string(t.Payload()))
	return nil
}

func (h *AsynqHandler) HandleUtilityPingTask(ctx context.Context, t *asynq.Task) error {
	h.Logger.Info("Received ping task")
	return nil
}

func (h *AsynqHandler) HandleUtilityLongSleepTask(ctx context.Context, t *asynq.Task) error {
	h.Logger.Info("Received long sleep task")

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		h.Logger.Warn("Canceled long sleep task", "error", ctx.Err())
		return ctx.Err()

	case <-timer.C:
		h.Logger.Error("Finished long sleep task")
		return nil
	}
}
