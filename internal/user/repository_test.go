package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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

func userRows() *pgxmock.Rows {
	return pgxmock.NewRows([]string{"id", "username", "password", "created_at"})
}

func TestRepoCreate(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("INSERT INTO users").
		WithArgs("alice", "hash").
		WillReturnRows(userRows().AddRow(int64(1), "alice", "hash", now))

	got, err := repo.Create(context.Background(), "alice", "hash")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.ID != 1 || got.Username != "alice" {
		t.Fatalf("unexpected user: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestRepoCreateDuplicate(t *testing.T) {
	repo, mock := newTestRepo(t)
	mock.ExpectQuery("INSERT INTO users").
		WithArgs("alice", "hash").
		WillReturnError(&pgconn.PgError{Code: uniqueViolation})

	_, err := repo.Create(context.Background(), "alice", "hash")
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("expected ErrUsernameTaken, got %v", err)
	}
}

func TestRepoGetByUsername(t *testing.T) {
	repo, mock := newTestRepo(t)
	now := time.Now()
	mock.ExpectQuery("SELECT id, username, password, created_at").
		WithArgs("bob").
		WillReturnRows(userRows().AddRow(int64(2), "bob", "hash", now))

	got, err := repo.GetByUsername(context.Background(), "bob")
	if err != nil {
		t.Fatalf("get by username: %v", err)
	}
	if got.ID != 2 || got.Username != "bob" {
		t.Fatalf("unexpected user: %+v", got)
	}
}

func TestRepoGetByUsernameNotFound(t *testing.T) {
	repo, mock := newTestRepo(t)
	mock.ExpectQuery("SELECT id, username, password, created_at").
		WithArgs("ghost").
		WillReturnRows(userRows())

	_, err := repo.GetByUsername(context.Background(), "ghost")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepoExists(t *testing.T) {
	repo, mock := newTestRepo(t)

	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(int64(1)).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := repo.Exists(context.Background(), 1)
	if err != nil || !ok {
		t.Fatalf("expected exists=true, got %v err=%v", ok, err)
	}

	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(int64(99)).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(false))
	ok, err = repo.Exists(context.Background(), 99)
	if err != nil || ok {
		t.Fatalf("expected exists=false, got %v err=%v", ok, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
