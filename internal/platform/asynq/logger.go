package asynq

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/hibiken/asynq"
)

type LoggerAdapter struct {
	logger *slog.Logger
}

var _ asynq.Logger = (*LoggerAdapter)(nil)

func NewLoggerAdapter(logger *slog.Logger) *LoggerAdapter {
	return &LoggerAdapter{
		logger: logger.With("component", "asynq"),
	}
}

func (l *LoggerAdapter) Debug(args ...any) {
	l.logger.Debug(fmt.Sprint(args...))
}

func (l *LoggerAdapter) Info(args ...any) {
	l.logger.Info(fmt.Sprint(args...))
}

func (l *LoggerAdapter) Warn(args ...any) {
	l.logger.Warn(fmt.Sprint(args...))
}

func (l *LoggerAdapter) Error(args ...any) {
	l.logger.Error(fmt.Sprint(args...))
}

func (l *LoggerAdapter) Fatal(args ...any) {
	l.logger.Error(fmt.Sprint(args...), "fatal", true)
	os.Exit(1)
}
