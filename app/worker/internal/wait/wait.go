// Package wait retries a check until a service answers, so the worker can
// start before Redis and PostgreSQL are ready.
package wait

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// attemptTimeout limits one ping, so an unreachable host does not block
// for the operating system's TCP timeout.
const attemptTimeout = 5 * time.Second

// For calls ping until it returns nil, waiting interval between attempts.
// It logs each failed attempt and returns an error wrapping ctx.Err() when
// ctx is done first.
func For(ctx context.Context, log *slog.Logger, service string, interval time.Duration, ping func(context.Context) error) error {
	for attempt := 1; ; attempt++ {
		err := pingOnce(ctx, ping)
		if err == nil {
			log.Info("connected", "service", service)
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("waiting for %s: %w", service, ctx.Err())
		}
		log.Warn("waiting for service", "service", service, "attempt", attempt, "err", err)
		if err := Sleep(ctx, interval); err != nil {
			return fmt.Errorf("waiting for %s: %w", service, err)
		}
	}
}

func pingOnce(ctx context.Context, ping func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	return ping(ctx)
}

// Sleep waits for d. It returns ctx.Err() if ctx is done first.
func Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
