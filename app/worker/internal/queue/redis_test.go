package queue

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/worker"
)

// newTestQueue returns a queue connected to an in-process Redis.
func newTestQueue(t *testing.T) (*Redis, *miniredis.Miniredis) {
	t.Helper()
	srv := miniredis.RunT(t)
	q := NewRedis(srv.Addr(), "")
	t.Cleanup(func() { _ = q.Close() })
	return q, srv
}

func TestPopReturnsMessagesInOrder(t *testing.T) {
	q, srv := newTestQueue(t)
	ctx := context.Background()
	srv.RPush(List, "first")
	srv.RPush(List, "second")

	for _, want := range []string{"first", "second"} {
		got, err := q.Pop(ctx, 100*time.Millisecond)
		if err != nil {
			t.Fatalf("Pop: %v", err)
		}
		if got != want {
			t.Errorf("Pop = %q, want %q", got, want)
		}
	}
}

func TestPopReturnsErrEmptyAfterTimeout(t *testing.T) {
	q, _ := newTestQueue(t)

	_, err := q.Pop(context.Background(), 50*time.Millisecond)

	if !errors.Is(err, worker.ErrEmpty) {
		t.Fatalf("Pop error = %v, want worker.ErrEmpty", err)
	}
}

func TestRequeuePutsTheMessageFirst(t *testing.T) {
	q, srv := newTestQueue(t)
	ctx := context.Background()
	srv.RPush(List, "next")

	if err := q.Requeue(ctx, "retry"); err != nil {
		t.Fatalf("Requeue: %v", err)
	}

	got, err := q.Pop(ctx, 100*time.Millisecond)
	if err != nil || got != "retry" {
		t.Fatalf("Pop = %q, %v; want %q", got, err, "retry")
	}
}

func TestPing(t *testing.T) {
	q, srv := newTestQueue(t)
	ctx := context.Background()

	if err := q.Ping(ctx); err != nil {
		t.Fatalf("Ping with Redis up: %v", err)
	}

	srv.Close()
	if err := q.Ping(ctx); err == nil {
		t.Fatal("Ping with Redis down: want an error")
	}
}

func TestPasswordIsSent(t *testing.T) {
	srv := miniredis.RunT(t)
	srv.RequireAuth("s3cret")
	ctx := context.Background()

	wrong := NewRedis(srv.Addr(), "")
	defer wrong.Close()
	if err := wrong.Ping(ctx); err == nil {
		t.Error("Ping without the password: want an error")
	}

	right := NewRedis(srv.Addr(), "s3cret")
	defer right.Close()
	if err := right.Ping(ctx); err != nil {
		t.Errorf("Ping with the password: %v", err)
	}
}
