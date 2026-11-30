package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/sharelib-jp/workers/internal/platform/config"
)

func TestNewJSONFormat(t *testing.T) {
	for _, format := range []string{"json", "JSON"} {
		t.Run(format, func(t *testing.T) {
			var buf bytes.Buffer
			l := New(config.Config{
				SLOG_LEVEL:      "debug",
				SLOG_FORMAT:     format,
				SLOG_ADD_SOURCE: true,
				SLOG_OUTPUT:     &buf,
			})

			l.Debug("hello json")

			var entry map[string]any
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("expected valid JSON output, got %q (err: %v)", buf.String(), err)
			}
			if entry["msg"] != "hello json" {
				t.Errorf("expected msg='hello json', got %v", entry["msg"])
			}
			if entry["level"] != "DEBUG" {
				t.Errorf("expected level='DEBUG', got %v", entry["level"])
			}
			if _, ok := entry["source"]; !ok {
				t.Errorf("expected source field when SLOG_ADD_SOURCE=true, got %v", entry)
			}
		})
	}
}

func TestNewJSONDefaultsToStdout(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe failed: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = origStdout
		_ = r.Close()
		_ = w.Close()
	})

	l := New(config.Config{
		SLOG_LEVEL:  "info",
		SLOG_FORMAT: "json",
	})
	l.Info("stdout check")

	_ = w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}

	var entry map[string]any
	if err := json.Unmarshal(out, &entry); err != nil {
		t.Fatalf("expected JSON on stdout, got %q (err: %v)", string(out), err)
	}
	if entry["msg"] != "stdout check" {
		t.Errorf("expected msg='stdout check', got %v", entry["msg"])
	}
}
