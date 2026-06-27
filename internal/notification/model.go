package notification

import (
	"errors"
	"strconv"
	"time"
)

const dateLayout = "2006-01-02"

// Date is a timestamp that marshals to / parses from a YYYY-MM-DD JSON string.
type Date time.Time

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(time.Time(d).Format(dateLayout))), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}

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

// Notification is the core domain entity. UserID is internal (used for
// ownership scoping) and never serialized; Timestamp renders as YYYY-MM-DD.
type Notification struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Status    Status `json:"status"`
	UserID    int64  `json:"-"`
	Timestamp Date   `json:"timestamp"`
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
