package notification

import (
	"errors"
	"time"
)

// Status enumerates the allowed notification states.
type Status string

const (
	StatusUnread   Status = "unread"
	StatusRead     Status = "read"
	StatusArchived Status = "archived"
)

func (s Status) Valid() bool {
	switch s {
	case StatusUnread, StatusRead, StatusArchived:
		return true
	default:
		return false
	}
}

// Notification is the core domain entity. The db tags drive pgx row mapping.
type Notification struct {
	ID        int64     `json:"id" db:"id"`
	Text      string    `json:"text" db:"text"`
	Status    Status    `json:"status" db:"status"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}

// ErrNotFound is returned when a notification does not exist.
var ErrNotFound = errors.New("notification not found")

// CreateInput is the payload accepted when creating a notification. The owning
// user is taken from the authenticated request, not the body.
type CreateInput struct {
	Text   string `json:"text"`
	Status Status `json:"status"`
}

func (in CreateInput) validate() error {
	if in.Text == "" {
		return errors.New("text is required")
	}
	if in.Status == "" {
		return nil
	}
	if !in.Status.Valid() {
		return errors.New("invalid status")
	}
	return nil
}

// UpdateInput is the payload accepted when updating a notification.
type UpdateInput struct {
	Text   string `json:"text"`
	Status Status `json:"status"`
}

func (in UpdateInput) validate() error {
	if in.Text == "" {
		return errors.New("text is required")
	}
	if !in.Status.Valid() {
		return errors.New("invalid status")
	}
	return nil
}
