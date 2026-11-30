package http

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/sharelib-jp/workers/internal/platform/config"
)

func slogMiddleware(log *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:    true,
		LogURI:       true,
		LogMethod:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogRequestID: true,
		HandleError:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			attrs := []slog.Attr{
				slog.String("requestId", v.RequestID),
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("remoteIp", v.RemoteIP),
			}

			if v.Error != nil {
				attrs = append(attrs, slog.Any("error", v.Error))
			}

			// ステータスコードに応じてログレベルを変える
			level := slog.LevelInfo
			if v.Status >= 500 {
				level = slog.LevelError
			} else if v.Status >= 400 {
				level = slog.LevelWarn
			}

			log.LogAttrs(context.Background(), level, "http_request", attrs...)
			return nil
		},
	})
}

func NewEchoStartConfig(cfg config.Config) echo.StartConfig {
	return echo.StartConfig{
		Address:         ":" + cfg.HTTP_PORT,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: time.Second * 10,
	}
}

func New(cfg config.Config, ctx context.Context, logger *slog.Logger) *echo.Echo {
	e := echo.New()

	e.HTTPErrorHandler = NewEchoErrorHandler(logger)
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(slogMiddleware(logger))

	registerRoutes(e)

	return e
}

func registerRoutes(e *echo.Echo) {
	e.GET("/", func(c *echo.Context) error {
		html := `<!DOCTYPE html>
<html lang="ja">
<head><meta charset="UTF-8"><title>Sharelib</title></head>
<body><h1>HTML Server is running!</h1></body>
</html>`
		return c.HTML(http.StatusOK, html)
	})

	api := e.Group("/api")
	api.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"message": "API Server is running!",
		})
	})
}
