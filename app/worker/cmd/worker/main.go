// Command worker moves votes from the Redis list "votes" to the PostgreSQL
// table "votes". See the README for configuration.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/config"
	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/queue"
	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/store"
	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/wait"
	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/worker"
)

// retryInterval is how often the worker retries Redis and PostgreSQL
// while they are not reachable.
const retryInterval = time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	// After the first signal, restore the default handling so a second
	// Ctrl-C kills the process at once.
	context.AfterFunc(ctx, stop)

	code := run(ctx, os.Getenv, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run reads the configuration with getenv, logs to stdout and processes
// votes until ctx is done. It returns the exit code.
func run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) int {
	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "worker: %v\n", err)
		return 1
	}
	log := newLogger(stdout, cfg)

	if err := start(ctx, cfg, log); err != nil {
		if ctx.Err() != nil {
			log.Info("stopped before connecting", "err", err)
			return 0
		}
		log.Error("worker failed", "err", err)
		return 1
	}
	log.Info("stopped")
	return 0
}

// start connects to Redis and PostgreSQL, waiting for both, and processes
// votes until ctx is done.
func start(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	q := queue.NewRedis(cfg.RedisAddr, cfg.RedisPassword)
	defer func() {
		if err := q.Close(); err != nil {
			log.Warn("closing redis", "err", err)
		}
	}()

	// An empty connection string makes pgx read the PG* variables.
	db, err := store.New(ctx, "")
	if err != nil {
		return err
	}
	defer db.Close()

	if err := wait.For(ctx, log, "postgres", retryInterval, db.Ping); err != nil {
		return err
	}
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	if err := wait.For(ctx, log, "redis", retryInterval, q.Ping); err != nil {
		return err
	}

	worker.New(q, db, log, worker.WithRetryDelay(retryInterval)).Run(ctx)
	return nil
}

func newLogger(w io.Writer, cfg config.Config) *slog.Logger {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	if cfg.LogFormat == config.FormatText {
		return slog.New(slog.NewTextHandler(w, opts))
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}
