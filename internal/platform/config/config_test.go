package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigLoadSlog(t *testing.T) {
	tmpDir := t.TempDir()
	envContent := "SLOG_LEVEL=debug\nSLOG_FORMAT=json\nSLOG_ADD_SOURCE=true\n"
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0o600); err != nil {
		t.Fatalf("failed to write .env: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get wd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	t.Setenv("SLOG_LEVEL", "")
	t.Setenv("SLOG_FORMAT", "")
	t.Setenv("SLOG_ADD_SOURCE", "")
	_ = os.Unsetenv("SLOG_LEVEL")
	_ = os.Unsetenv("SLOG_FORMAT")
	_ = os.Unsetenv("SLOG_ADD_SOURCE")

	var cfg Config
	if err := cfg.Load(); err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.SLOG_LEVEL != "debug" {
		t.Errorf("expected SLOG_LEVEL=debug, got %q", cfg.SLOG_LEVEL)
	}
	if cfg.SLOG_FORMAT != "json" {
		t.Errorf("expected SLOG_FORMAT=json, got %q", cfg.SLOG_FORMAT)
	}
	if !cfg.SLOG_ADD_SOURCE {
		t.Errorf("expected SLOG_ADD_SOURCE=true, got false")
	}
}
