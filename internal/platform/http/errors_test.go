package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/sharelib-jp/workers/internal/platform/config"
)

type customStatusError struct {
	code int
}

func (e customStatusError) Error() string   { return http.StatusText(e.code) }
func (e customStatusError) StatusCode() int { return e.code }

func TestErrorHandler(t *testing.T) {
	newTestEcho := func(buf *bytes.Buffer) *echo.Echo {
		logger := slog.New(slog.NewJSONHandler(buf, nil))
		e := New(config.Config{}, context.Background(), logger)
		e.GET("/api/bad-request", func(c *echo.Context) error {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid parameter")
		})
		e.GET("/api/wrapped-not-found", func(c *echo.Context) error {
			return echo.ErrNotFound.Wrap(errors.New("internal db detail"))
		})
		e.GET("/api/status-coder", func(c *echo.Context) error {
			return fmt.Errorf("internal db detail: %w", customStatusError{code: http.StatusForbidden})
		})
		e.GET("/api/problem", func(c *echo.Context) error {
			return NewUndefinedError("validation failed", map[string]string{"name": "required"})
		})
		e.GET("/api/unexpected", func(c *echo.Context) error {
			return errors.New("secret database error")
		})
		return e
	}

	t.Run("404 on HTML route returns 404 HTML", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get(echo.HeaderContentType); !strings.Contains(ct, echo.MIMETextHTML) {
			t.Fatalf("expected HTML content type, got %q", ct)
		}
		if !strings.Contains(rec.Body.String(), "404 Not Found") {
			t.Fatalf("expected body to contain '404 Not Found', got %q", rec.Body.String())
		}
		if strings.Contains(logBuf.String(), "Internal Server Error") {
			t.Fatalf("did not expect Internal Server Error log for 404, got %s", logBuf.String())
		}
	})

	t.Run("404 on API route returns 404 Problem+JSON", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get(echo.HeaderContentType); ct != ContentTypeProblemJSON {
			t.Fatalf("expected content type %q, got %q", ContentTypeProblemJSON, ct)
		}

		var pb ProblemDetails
		if err := json.Unmarshal(rec.Body.Bytes(), &pb); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if pb.Status != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", pb.Status)
		}
		if pb.Title != "Not Found" {
			t.Errorf("expected title 'Not Found', got %q", pb.Title)
		}
		if pb.Instance != "/api/does-not-exist" {
			t.Errorf("expected instance '/api/does-not-exist', got %q", pb.Instance)
		}
	})

	t.Run("405 Method Not Allowed returns 405", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status 405, got %d (body: %s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("HEAD 404 returns 404 with empty body", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodHead, "/does-not-exist", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Fatalf("expected empty body for HEAD, got %q", rec.Body.String())
		}
	})

	t.Run("echo.HTTPError preserves status and message", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/bad-request", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
		var pb ProblemDetails
		if err := json.Unmarshal(rec.Body.Bytes(), &pb); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if pb.Detail != "invalid parameter" {
			t.Errorf("expected detail 'invalid parameter', got %q", pb.Detail)
		}
	})

	t.Run("wrapped echo.ErrNotFound returns 404 without leaking internal detail", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/wrapped-not-found", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "internal db detail") {
			t.Fatalf("response leaked internal error detail: %s", rec.Body.String())
		}
	})

	t.Run("wrapped custom HTTPStatusCoder returns status without leaking internal detail", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/status-coder", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected status 403, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "internal db detail") {
			t.Fatalf("response leaked internal error detail: %s", rec.Body.String())
		}
	})

	t.Run("ProblemDetails preserves custom fields", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/problem", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
		var pb ProblemDetails
		if err := json.Unmarshal(rec.Body.Bytes(), &pb); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if pb.Type != TypeUndefined {
			t.Errorf("expected type %q, got %q", TypeUndefined, pb.Type)
		}
		if pb.Errors["name"] != "required" {
			t.Errorf("expected errors[name]='required', got %v", pb.Errors)
		}
	})

	t.Run("unexpected error returns 500 without leaking detail and logs error", func(t *testing.T) {
		var logBuf bytes.Buffer
		e := newTestEcho(&logBuf)

		req := httptest.NewRequest(http.MethodGet, "/api/unexpected", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret database error") {
			t.Fatalf("response leaked internal error detail: %s", rec.Body.String())
		}
		if !strings.Contains(logBuf.String(), "Internal Server Error") {
			t.Fatalf("expected Internal Server Error log, got %s", logBuf.String())
		}
	})
}
