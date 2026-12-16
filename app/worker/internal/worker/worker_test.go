package worker

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/vote"
)

const (
	voteA = `{"voter_id":"v1","vote":"a"}`
	voteB = `{"voter_id":"v2","vote":"b"}`
)

// pop is one scripted result of fakeQueue.Pop.
type pop struct {
	msg string
	err error
}

// fakeQueue returns scripted results. Requeue puts the message back at the
// front, like LPUSH. When nothing is left, it calls drained (the test
// cancels the context there) and returns ErrEmpty.
type fakeQueue struct {
	pending     []pop
	requeued    []string
	requeueErr  error
	requeueCtxs []error // ctx.Err() seen by each Requeue call
	drained     func()
}

func (q *fakeQueue) Pop(_ context.Context, _ time.Duration) (string, error) {
	if len(q.pending) == 0 {
		q.drained()
		return "", ErrEmpty
	}
	p := q.pending[0]
	q.pending = q.pending[1:]
	return p.msg, p.err
}

func (q *fakeQueue) Requeue(ctx context.Context, msg string) error {
	q.requeueCtxs = append(q.requeueCtxs, ctx.Err())
	if q.requeueErr != nil {
		return q.requeueErr
	}
	q.requeued = append(q.requeued, msg)
	q.pending = append([]pop{{msg: msg}}, q.pending...)
	return nil
}

// fakeStore fails the first `failures` calls to Save. onSave, if set, runs
// at the start of each call.
type fakeStore struct {
	failures int
	calls    int
	saved    []vote.Vote
	onSave   func()
}

func (s *fakeStore) Save(ctx context.Context, v vote.Vote) error {
	s.calls++
	if s.onSave != nil {
		s.onSave()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.calls <= s.failures {
		return errors.New("db down")
	}
	s.saved = append(s.saved, v)
	return nil
}

// fakeSleep records the delays it was asked for and does not wait.
type fakeSleep struct{ delays []time.Duration }

func (f *fakeSleep) sleep(ctx context.Context, d time.Duration) error {
	f.delays = append(f.delays, d)
	return ctx.Err()
}

// runWorker runs w.Run in a goroutine and fails the test if it does not
// return within a few seconds.
func runWorker(t *testing.T, ctx context.Context, w *Worker) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(ctx)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the context was cancelled")
	}
}

func TestRunSavesVotesAndHandlesFailures(t *testing.T) {
	const retry = 42 * time.Millisecond
	errRedis := errors.New("redis down")

	tests := []struct {
		name          string
		pops          []pop
		storeFailures int
		requeueErr    error
		wantSaved     []vote.Vote
		wantRequeued  []string
		wantSleeps    int
		wantLog       string
	}{
		{
			name:      "saves votes",
			pops:      []pop{{msg: voteA}, {msg: voteB}},
			wantSaved: []vote.Vote{{VoterID: "v1", Vote: "a"}, {VoterID: "v2", Vote: "b"}},
			wantLog:   "vote saved",
		},
		{
			name:      "empty queue is not an error",
			pops:      []pop{{err: ErrEmpty}, {msg: voteA}},
			wantSaved: []vote.Vote{{VoterID: "v1", Vote: "a"}},
		},
		{
			name:      "invalid messages are dropped",
			pops:      []pop{{msg: "not json"}, {msg: `{"voter_id":"v9","vote":"c"}`}, {msg: voteB}},
			wantSaved: []vote.Vote{{VoterID: "v2", Vote: "b"}},
			wantLog:   "dropping invalid message",
		},
		{
			name:          "store failure requeues and retries",
			pops:          []pop{{msg: voteA}},
			storeFailures: 2,
			wantSaved:     []vote.Vote{{VoterID: "v1", Vote: "a"}},
			wantRequeued:  []string{voteA, voteA},
			wantSleeps:    2,
			wantLog:       "requeueing",
		},
		{
			name:          "requeue failure is logged and the loop goes on",
			pops:          []pop{{msg: voteA}, {msg: voteB}},
			storeFailures: 1,
			requeueErr:    errRedis,
			wantSaved:     []vote.Vote{{VoterID: "v2", Vote: "b"}},
			wantSleeps:    1,
			wantLog:       "vote lost",
		},
		{
			name:       "queue error backs off",
			pops:       []pop{{err: errRedis}, {msg: voteA}},
			wantSaved:  []vote.Vote{{VoterID: "v1", Vote: "a"}},
			wantSleeps: 1,
			wantLog:    "waiting for queue",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			q := &fakeQueue{pending: tt.pops, requeueErr: tt.requeueErr, drained: cancel}
			s := &fakeStore{failures: tt.storeFailures}
			sl := &fakeSleep{}
			var logs bytes.Buffer
			log := slog.New(slog.NewTextHandler(&logs, nil))

			runWorker(t, ctx, New(q, s, log, WithSleep(sl.sleep), WithRetryDelay(retry)))

			if !slices.Equal(s.saved, tt.wantSaved) {
				t.Errorf("saved = %v, want %v", s.saved, tt.wantSaved)
			}
			if !slices.Equal(q.requeued, tt.wantRequeued) {
				t.Errorf("requeued = %q, want %q", q.requeued, tt.wantRequeued)
			}
			if len(sl.delays) != tt.wantSleeps {
				t.Errorf("slept %d times, want %d", len(sl.delays), tt.wantSleeps)
			}
			for _, d := range sl.delays {
				if d != retry {
					t.Errorf("slept %v, want %v", d, retry)
				}
			}
			if !strings.Contains(logs.String(), tt.wantLog) {
				t.Errorf("logs do not contain %q:\n%s", tt.wantLog, logs.String())
			}
		})
	}
}

func TestRunStopsWhenCancelled(t *testing.T) {
	t.Run("before start", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		q := &fakeQueue{drained: func() { t.Error("Pop called after cancel") }}

		runWorker(t, ctx, New(q, &fakeStore{}, slog.New(slog.DiscardHandler)))
	})

	t.Run("while waiting for a message", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		q := &blockingQueue{}
		time.AfterFunc(10*time.Millisecond, cancel)

		runWorker(t, ctx, New(q, &fakeStore{}, slog.New(slog.DiscardHandler)))
	})
}

// blockingQueue blocks in Pop until ctx is done, like BLPOP.
type blockingQueue struct{}

func (blockingQueue) Pop(ctx context.Context, _ time.Duration) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func (blockingQueue) Requeue(context.Context, string) error { return nil }

// A shutdown signal that arrives while a vote is being saved must not lose
// the vote: Save fails and Requeue gets a context that is still usable.
func TestRunRequeuesOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	q := &fakeQueue{pending: []pop{{msg: voteA}}, drained: cancel}
	s := &fakeStore{onSave: cancel}
	sl := &fakeSleep{}

	runWorker(t, ctx, New(q, s, slog.New(slog.DiscardHandler), WithSleep(sl.sleep)))

	if len(s.saved) != 0 {
		t.Errorf("saved = %v, want nothing", s.saved)
	}
	if want := []string{voteA}; !slices.Equal(q.requeued, want) {
		t.Errorf("requeued = %q, want %q", q.requeued, want)
	}
	if want := []error{nil}; !slices.Equal(q.requeueCtxs, want) {
		t.Errorf("Requeue context errors = %v, want %v", q.requeueCtxs, want)
	}
}
