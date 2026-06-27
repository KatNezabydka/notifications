package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"notifications-api/internal/db/sqlc"
)

const uniqueViolation = "23505"

// Repository adapts the sqlc-generated queries to the user domain.
type Repository struct {
	q *sqlc.Queries
}

func NewRepository(db sqlc.DBTX) *Repository {
	return &Repository{q: sqlc.New(db)}
}

// Create inserts a new user. passwordHash must already be hashed.
func (r *Repository) Create(ctx context.Context, username, passwordHash string) (*User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{Username: username, Password: passwordHash})
	if err != nil {
		return nil, mapCreateError(err)
	}
	return toDomain(row), nil
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	row, err := r.q.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return toDomain(row), nil
}

// Exists reports whether a user with the given id exists.
func (r *Repository) Exists(ctx context.Context, id int64) (bool, error) {
	exists, err := r.q.UserExists(ctx, id)
	if err != nil {
		return false, fmt.Errorf("user exists: %w", err)
	}
	return exists, nil
}

func toDomain(row sqlc.User) *User {
	return &User{
		ID:        row.ID,
		Username:  row.Username,
		Password:  row.Password,
		CreatedAt: row.CreatedAt,
	}
}

// mapCreateError translates a unique-violation into ErrUsernameTaken.
func mapCreateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return ErrUsernameTaken
	}
	return fmt.Errorf("create user: %w", err)
}
