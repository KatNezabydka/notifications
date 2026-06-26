package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"notifications-api/internal/db"
)

const uniqueViolation = "23505"

// Repository is the pgx-backed data access layer for users.
type Repository struct {
	db db.Querier
}

func NewRepository(pool db.Querier) *Repository {
	return &Repository{db: pool}
}

// Create inserts a new user. passwordHash must already be hashed.
func (r *Repository) Create(ctx context.Context, username, passwordHash string) (*User, error) {
	const q = `
		INSERT INTO users (username, password)
		VALUES ($1, $2)
		RETURNING id, username, password, created_at`

	rows, err := r.db.Query(ctx, q, username, passwordHash)
	if err != nil {
		return nil, mapCreateError(err)
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[User])
	if err != nil {
		return nil, mapCreateError(err)
	}
	return u, nil
}

// mapCreateError translates a unique-violation into ErrUsernameTaken. The
// violation may surface either when the query is sent or when its row is read,
// so both call sites funnel through here.
func mapCreateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return ErrUsernameTaken
	}
	return fmt.Errorf("create user: %w", err)
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	const q = `
		SELECT id, username, password, created_at
		FROM users
		WHERE username = $1`

	rows, err := r.db.Query(ctx, q, username)
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return u, nil
}

// Exists reports whether a user with the given id exists.
func (r *Repository) Exists(ctx context.Context, id int64) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`

	var exists bool
	if err := r.db.QueryRow(ctx, q, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("user exists: %w", err)
	}
	return exists, nil
}
