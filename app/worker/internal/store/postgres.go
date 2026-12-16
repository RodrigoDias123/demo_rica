// Package store saves votes in PostgreSQL.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/vote"
)

// The result service reads this table, so its shape is part of the contract.
const createTable = `CREATE TABLE IF NOT EXISTS votes (
	id   VARCHAR(255) NOT NULL UNIQUE,
	vote VARCHAR(255) NOT NULL
)`

// One row per voter: a voter who votes again changes their vote.
const upsertVote = `INSERT INTO votes (id, vote) VALUES ($1, $2)
ON CONFLICT (id) DO UPDATE SET vote = EXCLUDED.vote`

// pool is the part of *pgxpool.Pool that Postgres uses. Tests replace it
// with a fake.
type pool interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Ping(ctx context.Context) error
	Close()
}

// Postgres is a worker.Store backed by a pgx connection pool.
type Postgres struct {
	pool pool
}

// New creates a connection pool. It does not connect yet. With an empty
// connString, pgx reads the PG* environment variables (PGHOST, PGPORT,
// PGUSER, PGPASSWORD, PGDATABASE, ...).
func New(ctx context.Context, connString string) (*Postgres, error) {
	p, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("postgres config: %w", err)
	}
	return &Postgres{pool: p}, nil
}

// Ping checks that PostgreSQL accepts a connection.
func (p *Postgres) Ping(ctx context.Context) error {
	if err := p.pool.Ping(ctx); err != nil {
		return fmt.Errorf("postgres ping: %w", err)
	}
	return nil
}

// Migrate creates the votes table if it does not exist.
func (p *Postgres) Migrate(ctx context.Context) error {
	if _, err := p.pool.Exec(ctx, createTable); err != nil {
		return fmt.Errorf("create votes table: %w", err)
	}
	return nil
}

// Save inserts the vote, or updates it if the voter already voted.
func (p *Postgres) Save(ctx context.Context, v vote.Vote) error {
	if _, err := p.pool.Exec(ctx, upsertVote, v.VoterID, v.Vote); err != nil {
		return fmt.Errorf("save vote: %w", err)
	}
	return nil
}

// Close closes all connections in the pool.
func (p *Postgres) Close() {
	p.pool.Close()
}
