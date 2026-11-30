package logger

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"os"
	"runtime/debug"
	"strings"

	"github.com/sharelib-jp/workers/internal/platform/config"
)

func randomHex(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func parseLogLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func getGitRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}

	var revision string
	var modified bool

	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = (setting.Value == "true")
		}
	}

	if revision == "" {
		return "unknown"
	}
	// 短縮ハッシュ（先頭7〜8文字）にしたい場合はここでスライスしてもOK
	if len(revision) > 8 {
		revision = revision[:8]
	}
	if modified {
		revision += "-dirty"
	}
	return revision
}

func New(cfg config.Config) *slog.Logger {
	if cfg.SLOG_OUTPUT == nil {
		cfg.SLOG_OUTPUT = os.Stdout
	}

	opts := &slog.HandlerOptions{
		Level:     parseLogLevel(cfg.SLOG_LEVEL),
		AddSource: cfg.SLOG_ADD_SOURCE,
	}

	var handler slog.Handler
	if strings.EqualFold(strings.TrimSpace(cfg.SLOG_FORMAT), "json") {
		handler = slog.NewJSONHandler(cfg.SLOG_OUTPUT, opts)
	} else {
		handler = slog.NewTextHandler(cfg.SLOG_OUTPUT, opts)
	}

	baseHandler := slog.New(handler)
	nodeId, _ := randomHex(8)

	return baseHandler.With(
		slog.String("nodeId", nodeId),
		slog.String("revision", getGitRevision()),
	)
}
