package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/vote"
)

// execCall is one call to fakePool.Exec.
type execCall struct {
	sql  string
	args []any
}

// fakePool records Exec calls and returns err from Exec and Ping.
type fakePool struct {
	calls  []execCall
	err    error
	closed bool
}

func (f *fakePool) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	f.calls = append(f.calls, execCall{sql: sql, args: args})
	return pgconn.NewCommandTag("INSERT 0 1"), f.err
}

func (f *fakePool) Ping(context.Context) error { return f.err }

func (f *fakePool) Close() { f.closed = true }

var errDB = errors.New("connection refused")

func TestMigrateCreatesTheVotesTable(t *testing.T) {
	f := &fakePool{}

	if err := (&Postgres{pool: f}).Migrate(t.Context()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	if len(f.calls) != 1 {
		t.Fatalf("Exec called %d times, want 1", len(f.calls))
	}
	sql := f.calls[0].sql
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS votes",
		"id   VARCHAR(255) NOT NULL UNIQUE",
		"vote VARCHAR(255) NOT NULL",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("DDL %q does not contain %q", sql, want)
		}
	}
}

func TestSaveUpsertsTheVote(t *testing.T) {
	f := &fakePool{}

	err := (&Postgres{pool: f}).Save(t.Context(), vote.Vote{VoterID: "v1", Vote: "b"})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	if len(f.calls) != 1 {
		t.Fatalf("Exec called %d times, want 1", len(f.calls))
	}
	call := f.calls[0]
	if !strings.Contains(call.sql, "INSERT INTO votes (id, vote) VALUES ($1, $2)") ||
		!strings.Contains(call.sql, "ON CONFLICT (id) DO UPDATE SET vote = EXCLUDED.vote") {
		t.Errorf("SQL = %q, want the upsert", call.sql)
	}
	if want := []any{"v1", "b"}; !slices.Equal(call.args, want) {
		t.Errorf("args = %v, want %v", call.args, want)
	}
}

func TestErrorsAreWrapped(t *testing.T) {
	p := &Postgres{pool: &fakePool{err: errDB}}

	tests := []struct {
		name   string
		call   func() error
		prefix string
	}{
		{name: "Migrate", call: func() error { return p.Migrate(t.Context()) }, prefix: "create votes table: "},
		{name: "Save", call: func() error { return p.Save(t.Context(), vote.Vote{VoterID: "v1", Vote: "a"}) }, prefix: "save vote: "},
		{name: "Ping", call: func() error { return p.Ping(t.Context()) }, prefix: "postgres ping: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if !errors.Is(err, errDB) {
				t.Fatalf("error = %v, want it to wrap %v", err, errDB)
			}
			if !strings.HasPrefix(err.Error(), tt.prefix) {
				t.Errorf("error = %q, want prefix %q", err, tt.prefix)
			}
		})
	}
}

func TestPingSucceedsWhenThePoolAnswers(t *testing.T) {
	if err := (&Postgres{pool: &fakePool{}}).Ping(t.Context()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestCloseClosesThePool(t *testing.T) {
	f := &fakePool{}

	(&Postgres{pool: f}).Close()

	if !f.closed {
		t.Error("pool not closed")
	}
}

func TestNewDoesNotConnect(t *testing.T) {
	// Nothing listens on port 1; New must still succeed because it only
	// parses the configuration.
	p, err := New(t.Context(), "postgres://user@127.0.0.1:1/db")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.Close()
}

func TestNewRejectsAnInvalidConnectionString(t *testing.T) {
	_, err := New(t.Context(), "postgres://user@127.0.0.1:notaport/db")
	if err == nil || !strings.HasPrefix(err.Error(), "postgres config: ") {
		t.Fatalf("New error = %v, want a postgres config error", err)
	}
}
