// Package queue reads vote messages from a Redis list.
package queue

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/jorgealves-learning/cloud-computing-syllabus/app/worker/internal/worker"
)

// List is the Redis list the vote service pushes votes to.
const List = "votes"

// Redis is a worker.Queue backed by the Redis list List.
type Redis struct {
	client *redis.Client
}

// NewRedis returns a Redis queue. It does not connect until first used.
func NewRedis(addr, password string) *Redis {
	return &Redis{client: redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
	})}
}

// Ping checks that Redis answers.
func (r *Redis) Ping(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping: %w", err)
	}
	return nil
}

// Pop removes the first message of the list with BLPOP, waiting up to
// timeout. It returns worker.ErrEmpty when nothing arrived.
func (r *Redis) Pop(ctx context.Context, timeout time.Duration) (string, error) {
	res, err := r.client.BLPop(ctx, timeout, List).Result()
	if errors.Is(err, redis.Nil) {
		return "", worker.ErrEmpty
	}
	if err != nil {
		return "", fmt.Errorf("redis blpop: %w", err)
	}
	// BLPOP returns [list name, value].
	if len(res) != 2 {
		return "", fmt.Errorf("redis blpop: unexpected reply with %d elements", len(res))
	}
	return res[1], nil
}

// Requeue puts msg back at the front of the list with LPUSH, so it is the
// next message popped.
func (r *Redis) Requeue(ctx context.Context, msg string) error {
	if err := r.client.LPush(ctx, List, msg).Err(); err != nil {
		return fmt.Errorf("redis lpush: %w", err)
	}
	return nil
}

// Close closes the connections to Redis.
func (r *Redis) Close() error {
	return r.client.Close()
}
