package notification

import (
	"context"
	"testing"
)

// fakeRepo captures what the service passes down to persistence.
type fakeRepo struct {
	created Notification
}

func (f *fakeRepo) Create(_ context.Context, n Notification) (*Notification, error) {
	f.created = n
	n.ID = 1
	return &n, nil
}
func (f *fakeRepo) Get(context.Context, int64, int64) (*Notification, error) { return nil, ErrNotFound }
func (f *fakeRepo) List(context.Context, int64) ([]Notification, error)      { return nil, nil }
func (f *fakeRepo) Delete(context.Context, int64, int64) error               { return nil }
func (f *fakeRepo) Update(context.Context, int64, int64, UpdateInput) (*Notification, error) {
	return nil, ErrNotFound
}

func TestServiceCreateDefaultsStatus(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo)

	if _, err := svc.Create(context.Background(), 7, CreateInput{Text: "hi"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if repo.created.Status != StatusUnread {
		t.Fatalf("expected default status unread, got %q", repo.created.Status)
	}
	if repo.created.UserID != 7 {
		t.Fatalf("expected user id 7, got %d", repo.created.UserID)
	}
}

func TestServiceCreateKeepsStatus(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo)

	if _, err := svc.Create(context.Background(), 7, CreateInput{Text: "hi", Status: StatusArchived}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if repo.created.Status != StatusArchived {
		t.Fatalf("expected status archived, got %q", repo.created.Status)
	}
}
