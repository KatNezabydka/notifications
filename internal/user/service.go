package user

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// repository is the persistence contract the service depends on.
type repository interface {
	Create(ctx context.Context, username, passwordHash string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	Exists(ctx context.Context, id int64) (bool, error)
}

// TokenIssuer mints a bearer token for an authenticated user.
type TokenIssuer interface {
	Issue(userID int64) (string, error)
}

// Service holds account business logic: password hashing, credential
// verification, and token issuance.
type Service struct {
	repo   repository
	tokens TokenIssuer
}

func NewService(repo repository, tokens TokenIssuer) *Service {
	return &Service{repo: repo, tokens: tokens}
}

// SignUp creates an account and returns it with a freshly issued token.
func (s *Service) SignUp(ctx context.Context, creds Credentials) (*User, string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("hash password: %w", err)
	}

	u, err := s.repo.Create(ctx, creds.Username, string(hash))
	if err != nil {
		return nil, "", err
	}
	return s.withToken(u)
}

// LogIn verifies credentials and returns the user with a freshly issued token.
// Both unknown users and bad passwords yield ErrInvalidCredentials.
func (s *Service) LogIn(ctx context.Context, creds Credentials) (*User, string, error) {
	u, err := s.repo.GetByUsername(ctx, creds.Username)
	if errors.Is(err, ErrNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(creds.Password)) != nil {
		return nil, "", ErrInvalidCredentials
	}
	return s.withToken(u)
}

// Exists reports whether a user id maps to an existing account, satisfying the
// auth middleware's Authenticator.
func (s *Service) Exists(ctx context.Context, id int64) (bool, error) {
	return s.repo.Exists(ctx, id)
}

func (s *Service) withToken(u *User) (*User, string, error) {
	token, err := s.tokens.Issue(u.ID)
	if err != nil {
		return nil, "", fmt.Errorf("issue token: %w", err)
	}
	return u, token, nil
}
