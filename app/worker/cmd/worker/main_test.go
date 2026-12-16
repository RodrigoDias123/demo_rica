package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/config"
)

func TestNewLoggerUsesTheConfiguredFormatAndLevel(t *testing.T) {
	tests := []struct {
		name      string
		cfg       config.Config
		wantJSON  bool
		wantDebug bool // whether a debug line is written
		wantInfo  bool // whether an info line is written
	}{
		{name: "json at info", cfg: config.Config{LogFormat: config.FormatJSON, LogLevel: slog.LevelInfo}, wantJSON: true, wantInfo: true},
		{name: "text at debug", cfg: config.Config{LogFormat: config.FormatText, LogLevel: slog.LevelDebug}, wantDebug: true, wantInfo: true},
		{name: "json at error", cfg: config.Config{LogFormat: config.FormatJSON, LogLevel: slog.LevelError}, wantJSON: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			log := newLogger(&buf, tt.cfg)

			log.Debug("debug line")
			log.Info("info line", "voter_id", "v1")
			out := buf.String()

			if got := strings.Contains(out, "debug line"); got != tt.wantDebug {
				t.Errorf("debug line written = %v, want %v:\n%s", got, tt.wantDebug, out)
			}
			if got := strings.Contains(out, "info line"); got != tt.wantInfo {
				t.Errorf("info line written = %v, want %v:\n%s", got, tt.wantInfo, out)
			}
			for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
				if line == "" {
					continue
				}
				if isJSON := json.Valid([]byte(line)); isJSON != tt.wantJSON {
					t.Errorf("line %q: JSON = %v, want %v", line, isJSON, tt.wantJSON)
				}
			}
		})
	}
}

func TestRunReturnsOneOnInvalidConfig(t *testing.T) {
	env := map[string]string{"LOG_LEVEL": "loud"}
	var stdout, stderr bytes.Buffer

	code := run(t.Context(), func(k string) string { return env[k] }, &stdout, &stderr)

	if code != 1 {
		t.Errorf("run() = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "LOG_LEVEL") {
		t.Errorf("stderr = %q, want it to name LOG_LEVEL", stderr.String())
	}
}

func TestRunReturnsOneOnInvalidPostgresSettings(t *testing.T) {
	t.Setenv("PGHOST", "127.0.0.1")
	t.Setenv("PGPORT", "notaport")
	var stdout, stderr bytes.Buffer

	code := run(t.Context(), func(string) string { return "" }, &stdout, &stderr)

	if code != 1 {
		t.Errorf("run() = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "worker failed") {
		t.Errorf("stdout = %q, want a \"worker failed\" log", stdout.String())
	}
}

func TestRunExitsCleanlyWhenStoppedBeforeConnecting(t *testing.T) {
	// Nothing listens on port 1, so the worker would wait forever; the
	// cancelled context stands for a SIGTERM during that wait.
	t.Setenv("PGHOST", "127.0.0.1")
	t.Setenv("PGPORT", "1")
	t.Setenv("PGUSER", "test")
	t.Setenv("PGDATABASE", "test")
	env := map[string]string{"REDIS_HOST": "127.0.0.1", "REDIS_PORT": "1"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer

	code := run(ctx, func(k string) string { return env[k] }, &stdout, &stderr)

	if code != 0 {
		t.Errorf("run() = %d, want 0; stdout:\n%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "stopped before connecting") {
		t.Errorf("stdout = %q, want a \"stopped before connecting\" log", stdout.String())
	}
}
