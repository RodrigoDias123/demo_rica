// Package config reads the worker configuration from environment variables.
//
// PostgreSQL settings are not handled here: pgx reads the standard PG*
// variables (PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE, ...) itself.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
)

// Log formats accepted in LOG_FORMAT.
const (
	FormatJSON = "json"
	FormatText = "text"
)

// Config is the worker configuration.
type Config struct {
	// RedisAddr is host:port, built from REDIS_HOST and REDIS_PORT.
	RedisAddr string
	// RedisPassword comes from REDIS_PASSWORD. Empty means no password.
	RedisPassword string
	// LogLevel comes from LOG_LEVEL.
	LogLevel slog.Level
	// LogFormat is FormatJSON or FormatText, from LOG_FORMAT.
	LogFormat string
}

// Load builds a Config from getenv, which is usually os.Getenv.
// An empty variable counts as unset and gets the default.
// All invalid values are reported together in one error.
func Load(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}

	var errs []error

	port := get("REDIS_PORT", "6379")
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		errs = append(errs, fmt.Errorf("REDIS_PORT: %q is not a port number (1-65535)", port))
	}

	level, err := parseLevel(get("LOG_LEVEL", "info"))
	if err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}

	format := strings.ToLower(get("LOG_FORMAT", FormatJSON))
	if format != FormatJSON && format != FormatText {
		errs = append(errs, fmt.Errorf("LOG_FORMAT: %q is not one of json, text", format))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}

	return Config{
		RedisAddr:     net.JoinHostPort(get("REDIS_HOST", "redis"), port),
		RedisPassword: getenv("REDIS_PASSWORD"),
		LogLevel:      level,
		LogFormat:     format,
	}, nil
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("%q is not one of debug, info, warn, error", s)
	}
}
