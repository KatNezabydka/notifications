package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Connect opens a Postgres connection pool and verifies it with a ping,
// retrying for a short window so it tolerates the database starting up.
func Connect(ctx context.Context, dsn string) (*sql.DB, error) {
	pool, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(time.Hour)

	deadline := time.Now().Add(30 * time.Second)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = pool.PingContext(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if time.Now().After(deadline) {
			_ = pool.Close()
			return nil, fmt.Errorf("ping db: %w", err)
		}
		select {
		case <-ctx.Done():
			_ = pool.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// Migrate ensures the notifications table exists.
func Migrate(ctx context.Context, pool *sql.DB) error {
	const schema = `
		CREATE TABLE IF NOT EXISTS notifications (
			id        BIGSERIAL PRIMARY KEY,
			text      TEXT        NOT NULL,
			status    TEXT        NOT NULL DEFAULT 'unread',
			user_id   BIGINT      NOT NULL,
			timestamp TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications (user_id);`

	if _, err := pool.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
