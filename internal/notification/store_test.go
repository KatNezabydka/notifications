package notification

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newTestStore(t *testing.T) (*Store, sqlmock.Sqlmock) {
	t.Helper()
	dbConn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("open sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = dbConn.Close() })
	return NewStore(dbConn), mock
}

func TestStoreCreate(t *testing.T) {
	store, mock := newTestStore(t)
	now := time.Now()

	rows := sqlmock.NewRows([]string{"id", "text", "status", "user_id", "timestamp"}).
		AddRow(int64(1), "hello", "unread", int64(42), now)
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO notifications")).
		WithArgs("hello", StatusUnread, int64(42)).
		WillReturnRows(rows)

	got, err := store.Create(context.Background(), CreateInput{Text: "hello", UserID: 42})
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

func TestStoreGetNotFound(t *testing.T) {
	store, mock := newTestStore(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, text, status, user_id, timestamp")).
		WithArgs(int64(99)).
		WillReturnError(sql.ErrNoRows)

	_, err := store.Get(context.Background(), 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStoreList(t *testing.T) {
	store, mock := newTestStore(t)
	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "text", "status", "user_id", "timestamp"}).
		AddRow(int64(1), "a", "unread", int64(1), now).
		AddRow(int64(2), "b", "read", int64(2), now)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, text, status, user_id, timestamp")).
		WillReturnRows(rows)

	list, err := store.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(list))
	}
}

func TestStoreUpdateNotFound(t *testing.T) {
	store, mock := newTestStore(t)
	mock.ExpectQuery(regexp.QuoteMeta("UPDATE notifications")).
		WithArgs("x", StatusRead, int64(5)).
		WillReturnError(sql.ErrNoRows)

	_, err := store.Update(context.Background(), 5, UpdateInput{Text: "x", Status: StatusRead})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStoreDelete(t *testing.T) {
	store, mock := newTestStore(t)

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM notifications")).
		WithArgs(int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := store.Delete(context.Background(), 1); err != nil {
		t.Fatalf("delete: %v", err)
	}

	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM notifications")).
		WithArgs(int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := store.Delete(context.Background(), 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
