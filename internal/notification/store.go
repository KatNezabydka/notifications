package notification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Store provides persistence operations for notifications.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, in CreateInput) (*Notification, error) {
	status := in.Status
	if status == "" {
		status = StatusUnread
	}

	const q = `
		INSERT INTO notifications (text, status, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, text, status, user_id, timestamp`

	var n Notification
	err := s.db.QueryRowContext(ctx, q, in.Text, status, in.UserID).
		Scan(&n.ID, &n.Text, &n.Status, &n.UserID, &n.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return &n, nil
}

func (s *Store) Get(ctx context.Context, id int64) (*Notification, error) {
	const q = `
		SELECT id, text, status, user_id, timestamp
		FROM notifications
		WHERE id = $1`

	var n Notification
	err := s.db.QueryRowContext(ctx, q, id).
		Scan(&n.ID, &n.Text, &n.Status, &n.UserID, &n.Timestamp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get notification: %w", err)
	}
	return &n, nil
}

func (s *Store) List(ctx context.Context) ([]Notification, error) {
	const q = `
		SELECT id, text, status, user_id, timestamp
		FROM notifications
		ORDER BY id`

	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	notifications := make([]Notification, 0)
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Text, &n.Status, &n.UserID, &n.Timestamp); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notifications: %w", err)
	}
	return notifications, nil
}

func (s *Store) Update(ctx context.Context, id int64, in UpdateInput) (*Notification, error) {
	const q = `
		UPDATE notifications
		SET text = $1, status = $2
		WHERE id = $3
		RETURNING id, text, status, user_id, timestamp`

	var n Notification
	err := s.db.QueryRowContext(ctx, q, in.Text, in.Status, id).
		Scan(&n.ID, &n.Text, &n.Status, &n.UserID, &n.Timestamp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update notification: %w", err)
	}
	return &n, nil
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM notifications WHERE id = $1`

	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
