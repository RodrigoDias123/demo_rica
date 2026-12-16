package config

import (
	"log/slog"
	"strings"
	"testing"
)

func TestLoadAppliesDefaultsAndRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr []string // substrings expected in the error
	}{
		{
			name: "defaults",
			env:  map[string]string{},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelInfo, LogFormat: "json"},
		},
		{
			name: "all set",
			env: map[string]string{
				"REDIS_HOST":     "localhost",
				"REDIS_PORT":     "6380",
				"REDIS_PASSWORD": "secret",
				"LOG_LEVEL":      "debug",
				"LOG_FORMAT":     "text",
			},
			want: Config{
				RedisAddr:     "localhost:6380",
				RedisPassword: "secret",
				LogLevel:      slog.LevelDebug,
				LogFormat:     "text",
			},
		},
		{
			name: "empty values use defaults",
			env:  map[string]string{"REDIS_HOST": "", "REDIS_PORT": "", "LOG_LEVEL": "", "LOG_FORMAT": ""},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelInfo, LogFormat: "json"},
		},
		{
			name: "IPv6 host",
			env:  map[string]string{"REDIS_HOST": "::1"},
			want: Config{RedisAddr: "[::1]:6379", LogLevel: slog.LevelInfo, LogFormat: "json"},
		},
		{
			name: "level and format ignore case",
			env:  map[string]string{"LOG_LEVEL": "WARN", "LOG_FORMAT": "Text"},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelWarn, LogFormat: "text"},
		},
		{
			name: "error level",
			env:  map[string]string{"LOG_LEVEL": "error"},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelError, LogFormat: "json"},
		},
		{
			name: "mixed case level",
			env:  map[string]string{"LOG_LEVEL": "DeBuG"},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelDebug, LogFormat: "json"},
		},
		{
			name: "upper case info",
			env:  map[string]string{"LOG_LEVEL": "INFO"},
			want: Config{RedisAddr: "redis:6379", LogLevel: slog.LevelInfo, LogFormat: "json"},
		},
		{
			name:    "invalid level",
			env:     map[string]string{"LOG_LEVEL": "verbose"},
			wantErr: []string{"LOG_LEVEL"},
		},
		{
			name:    "invalid format",
			env:     map[string]string{"LOG_FORMAT": "xml"},
			wantErr: []string{"LOG_FORMAT"},
		},
		{
			name:    "port not a number",
			env:     map[string]string{"REDIS_PORT": "abc"},
			wantErr: []string{"REDIS_PORT"},
		},
		{
			name:    "port zero",
			env:     map[string]string{"REDIS_PORT": "0"},
			wantErr: []string{"REDIS_PORT"},
		},
		{
			name:    "port too high",
			env:     map[string]string{"REDIS_PORT": "70000"},
			wantErr: []string{"REDIS_PORT"},
		},
		{
			name:    "all errors reported",
			env:     map[string]string{"REDIS_PORT": "x", "LOG_LEVEL": "x", "LOG_FORMAT": "x"},
			wantErr: []string{"REDIS_PORT", "LOG_LEVEL", "LOG_FORMAT"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(func(key string) string { return tt.env[key] })

			if len(tt.wantErr) > 0 {
				if err == nil {
					t.Fatalf("Load() error = nil, want error mentioning %v", tt.wantErr)
				}
				for _, s := range tt.wantErr {
					if !strings.Contains(err.Error(), s) {
						t.Errorf("Load() error = %q, want it to mention %q", err, s)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
