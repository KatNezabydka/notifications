package notification

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"notifications-api/internal/db"
)

// Repository is the pgx-backed data access layer for notifications. All queries
// are scoped to a user id so ownership is enforced in SQL.
type Repository struct {
	db db.Querier
}

func NewRepository(pool db.Querier) *Repository {
	return &Repository{db: pool}
}

func (r *Repository) Create(ctx context.Context, n Notification) (*Notification, error) {
	const q = `
		INSERT INTO notifications (text, status, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, text, status, user_id, timestamp`

	rows, err := r.db.Query(ctx, q, n.Text, n.Status, n.UserID)
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	created, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[Notification])
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return created, nil
}

func (r *Repository) Get(ctx context.Context, userID, id int64) (*Notification, error) {
	const q = `
		SELECT id, text, status, user_id, timestamp
		FROM notifications
		WHERE id = $1 AND user_id = $2`

	return r.queryOne(ctx, q, id, userID)
}

func (r *Repository) List(ctx context.Context, userID int64) ([]Notification, error) {
	const q = `
		SELECT id, text, status, user_id, timestamp
		FROM notifications
		WHERE user_id = $1
		ORDER BY id`

	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByName[Notification])
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	return list, nil
}

func (r *Repository) Update(ctx context.Context, userID, id int64, in UpdateInput) (*Notification, error) {
	const q = `
		UPDATE notifications
		SET text = $1, status = $2
		WHERE id = $3 AND user_id = $4
		RETURNING id, text, status, user_id, timestamp`

	return r.queryOne(ctx, q, in.Text, in.Status, id, userID)
}

func (r *Repository) Delete(ctx context.Context, userID, id int64) error {
	const q = `DELETE FROM notifications WHERE id = $1 AND user_id = $2`

	tag, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// queryOne runs a query expected to return a single notification, mapping the
// no-rows case to ErrNotFound.
func (r *Repository) queryOne(ctx context.Context, q string, args ...any) (*Notification, error) {
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query notification: %w", err)
	}
	n, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[Notification])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query notification: %w", err)
	}
	return n, nil
}
