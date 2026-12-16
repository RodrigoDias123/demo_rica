// Package worker moves votes from a queue to a store.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/vote"
	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/wait"
)

// ErrEmpty is returned by Queue.Pop when no message arrived before the timeout.
var ErrEmpty = errors.New("queue is empty")

// Queue holds raw vote messages.
type Queue interface {
	// Pop removes and returns the next message, waiting up to timeout.
	// It returns ErrEmpty if nothing arrived in that time.
	Pop(ctx context.Context, timeout time.Duration) (string, error)
	// Requeue puts a message back at the front of the queue.
	Requeue(ctx context.Context, msg string) error
}

// Store saves votes.
type Store interface {
	// Save stores the vote, replacing any earlier vote by the same voter.
	Save(ctx context.Context, v vote.Vote) error
}

// SleepFunc waits for d and returns ctx.Err() if ctx is done first.
type SleepFunc func(ctx context.Context, d time.Duration) error

// Worker pops votes from a Queue and saves them in a Store.
type Worker struct {
	queue          Queue
	store          Store
	log            *slog.Logger
	sleep          SleepFunc
	popTimeout     time.Duration
	retryDelay     time.Duration
	requeueTimeout time.Duration
}

// Option changes a default of New.
type Option func(*Worker)

// WithSleep replaces the function used to back off after an error.
// Tests use it to avoid real waiting.
func WithSleep(fn SleepFunc) Option {
	return func(w *Worker) { w.sleep = fn }
}

// WithPopTimeout sets how long one Pop waits for a message (default 1s).
// It also bounds how long Run takes to notice that ctx is done.
func WithPopTimeout(d time.Duration) Option {
	return func(w *Worker) { w.popTimeout = d }
}

// WithRetryDelay sets the back-off after a queue or store error (default 1s).
func WithRetryDelay(d time.Duration) Option {
	return func(w *Worker) { w.retryDelay = d }
}

// New returns a Worker with a 1 second pop timeout and retry delay.
func New(q Queue, s Store, log *slog.Logger, opts ...Option) *Worker {
	w := &Worker{
		queue:          q,
		store:          s,
		log:            log,
		sleep:          wait.Sleep,
		popTimeout:     time.Second,
		retryDelay:     time.Second,
		requeueTimeout: 5 * time.Second,
	}
	for _, opt := range opts {
		opt(w)
	}
	return w
}

// Run processes messages until ctx is done.
//
// Invalid messages are logged and dropped. When the store fails, the raw
// message goes back to the front of the queue and Run waits before the next
// attempt, so no vote is lost while the database is down.
func (w *Worker) Run(ctx context.Context) {
	w.log.Info("processing votes")
	for ctx.Err() == nil {
		msg, err := w.queue.Pop(ctx, w.popTimeout)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, ErrEmpty) {
				continue
			}
			w.log.Warn("waiting for queue", "err", err)
			_ = w.sleep(ctx, w.retryDelay)
			continue
		}
		// A message popped just as ctx was cancelled is still handled:
		// Save fails and the message is requeued.
		w.handle(ctx, msg)
	}
}

func (w *Worker) handle(ctx context.Context, msg string) {
	v, err := vote.Parse([]byte(msg))
	if err != nil {
		w.log.Warn("dropping invalid message", "msg", msg, "err", err)
		return
	}

	log := w.log.With("voter_id", v.VoterID, "vote", v.Vote)
	if err := w.store.Save(ctx, v); err != nil {
		log.Warn("saving vote failed, requeueing", "err", err)
		w.requeue(ctx, log, msg)
		_ = w.sleep(ctx, w.retryDelay)
		return
	}
	log.Info("vote saved")
}

// requeue uses a new context with its own timeout, because ctx may already
// be cancelled during shutdown and the message must still go back.
func (w *Worker) requeue(ctx context.Context, log *slog.Logger, msg string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), w.requeueTimeout)
	defer cancel()
	if err := w.queue.Requeue(ctx, msg); err != nil {
		log.Error("requeue failed, vote lost", "msg", msg, "err", err)
	}
}
