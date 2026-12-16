package wait

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestForRetriesUntilThePingSucceeds(t *testing.T) {
	errDown := errors.New("connection refused")

	tests := []struct {
		name      string
		failures  int  // ping fails this many times, then succeeds
		cancelAt  int  // cancel the context on this call (0 = never)
		cancelled bool // context is cancelled before For starts
		wantCalls int
		wantErr   error
	}{
		{name: "ready at once", failures: 0, wantCalls: 1},
		{name: "ready after retries", failures: 3, wantCalls: 4},
		{name: "cancelled while waiting", failures: 100, cancelAt: 2, wantCalls: 2, wantErr: context.Canceled},
		{name: "cancelled before start", failures: 100, cancelled: true, wantCalls: 1, wantErr: context.Canceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tt.cancelled {
				cancel()
			}

			calls := 0
			ping := func(ctx context.Context) error {
				calls++
				if _, ok := ctx.Deadline(); !ok {
					t.Error("ping context has no deadline")
				}
				if calls == tt.cancelAt {
					cancel()
				}
				if calls <= tt.failures {
					return errDown
				}
				return nil
			}

			err := For(ctx, slog.New(slog.DiscardHandler), "test", time.Millisecond, ping)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("For() error = %v, want %v", err, tt.wantErr)
			}
			if calls != tt.wantCalls {
				t.Errorf("ping called %d times, want %d", calls, tt.wantCalls)
			}
		})
	}
}

func TestSleepWaitsOrStopsWhenCancelled(t *testing.T) {
	t.Run("waits", func(t *testing.T) {
		if err := Sleep(t.Context(), time.Millisecond); err != nil {
			t.Errorf("Sleep() error = %v", err)
		}
	})
	t.Run("returns when cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		start := time.Now()
		if err := Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
			t.Errorf("Sleep() error = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("Sleep() took %v after cancel", d)
		}
	})
}
