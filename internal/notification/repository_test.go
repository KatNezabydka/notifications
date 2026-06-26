package notification

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
)

func newTestRepo(t *testing.T) (*Repository, pgxmock.PgxPoolIface) {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("new pgxmock pool: %v", err)
	}
	t.Cleanup(mock.Close)
	return NewRepository(mock), mock
}

func notifRows() *pgxmock.Rows {
	return pgxmock.NewRows([]string{"id", "text", "status", "user_id", "timestamp"})
}

func TestRepoCreate(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("INSERT INTO notifications").
		WithArgs("hello", StatusUnread, int64(42)).
		WillReturnRows(notifRows().AddRow(int64(1), "hello", StatusUnread, int64(42), now))

	got, err := repo.Create(context.Background(), Notification{Text: "hello", Status: StatusUnread, UserID: 42})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.ID != 1 || got.Status != StatusUnread || got.UserID != 42 {
		t.Fatalf("unexpected notification: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestRepoGet(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("SELECT id, text, status, user_id, timestamp").
		WithArgs(int64(3), int64(7)).
		WillReturnRows(notifRows().AddRow(int64(3), "hi", StatusRead, int64(7), now))

	got, err := repo.Get(context.Background(), 7, 3)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != 3 || got.UserID != 7 || got.Status != StatusRead {
		t.Fatalf("unexpected notification: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestRepoGetNotFound(t *testing.T) {
	repo, mock := newTestRepo(t)
	mock.ExpectQuery("SELECT id, text, status, user_id, timestamp").
		WithArgs(int64(99), int64(7)).
		WillReturnRows(notifRows())

	_, err := repo.Get(context.Background(), 7, 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepoList(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("SELECT id, text, status, user_id, timestamp").
		WithArgs(int64(1)).
		WillReturnRows(notifRows().
			AddRow(int64(1), "a", StatusUnread, int64(1), now).
			AddRow(int64(2), "b", StatusRead, int64(1), now))

	list, err := repo.List(context.Background(), 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(list))
	}
}

func TestRepoUpdate(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("UPDATE notifications").
		WithArgs("new", StatusRead, int64(5), int64(7)).
		WillReturnRows(notifRows().AddRow(int64(5), "new", StatusRead, int64(7), now))

	got, err := repo.Update(context.Background(), 7, 5, UpdateInput{Text: "new", Status: StatusRead})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.Text != "new" || got.Status != StatusRead {
		t.Fatalf("unexpected notification: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestRepoUpdateNotFound(t *testing.T) {
	repo, mock := newTestRepo(t)
	mock.ExpectQuery("UPDATE notifications").
		WithArgs("x", StatusRead, int64(5), int64(7)).
		WillReturnRows(notifRows())

	_, err := repo.Update(context.Background(), 7, 5, UpdateInput{Text: "x", Status: StatusRead})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepoDelete(t *testing.T) {
	repo, mock := newTestRepo(t)

	mock.ExpectExec("DELETE FROM notifications").
		WithArgs(int64(1), int64(7)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	if err := repo.Delete(context.Background(), 7, 1); err != nil {
		t.Fatalf("delete: %v", err)
	}

	mock.ExpectExec("DELETE FROM notifications").
		WithArgs(int64(2), int64(7)).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))
	if err := repo.Delete(context.Background(), 7, 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
