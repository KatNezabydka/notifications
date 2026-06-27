package notification

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"

	"notifications-api/internal/db/sqlc"
)

// Repository adapts the sqlc-generated queries to the notification domain,
// scoping every operation to a user id (ownership is enforced in SQL).
type Repository struct {
	q *sqlc.Queries
}

func NewRepository(db sqlc.DBTX) *Repository {
	return &Repository{q: sqlc.New(db)}
}

func (r *Repository) Create(ctx context.Context, n Notification) (*Notification, error) {
	row, err := r.q.CreateNotification(ctx, sqlc.CreateNotificationParams{
		Text:   n.Text,
		Status: string(n.Status),
		UserID: n.UserID,
	})
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return toDomain(row), nil
}

func (r *Repository) Get(ctx context.Context, userID, id int64) (*Notification, error) {
	row, err := r.q.GetNotification(ctx, sqlc.GetNotificationParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get notification: %w", err)
	}
	return toDomain(row), nil
}

func (r *Repository) List(ctx context.Context, userID int64, limit, offset int) ([]Notification, error) {
	rows, err := r.q.ListNotifications(ctx, sqlc.ListNotificationsParams{
		UserID: userID,
		Limit:  toInt32(limit),
		Offset: toInt32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	out := make([]Notification, len(rows))
	for i, row := range rows {
		out[i] = *toDomain(row)
	}
	return out, nil
}

func (r *Repository) Update(ctx context.Context, userID, id int64, in UpdateInput) (*Notification, error) {
	row, err := r.q.UpdateNotification(ctx, sqlc.UpdateNotificationParams{
		Text:   in.Text,
		Status: string(in.Status),
		ID:     id,
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update notification: %w", err)
	}
	return toDomain(row), nil
}

func (r *Repository) Delete(ctx context.Context, userID, id int64) error {
	affected, err := r.q.DeleteNotification(ctx, sqlc.DeleteNotificationParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// toInt32 clamps a pagination value into the int32 range pgx expects.
func toInt32(v int) int32 {
	switch {
	case v < 0:
		return 0
	case v > math.MaxInt32:
		return math.MaxInt32
	default:
		return int32(v)
	}
}

func toDomain(row sqlc.Notification) *Notification {
	return &Notification{
		ID:        row.ID,
		Text:      row.Text,
		Status:    Status(row.Status),
		UserID:    row.UserID,
		Timestamp: Date(row.Timestamp),
	}
}
