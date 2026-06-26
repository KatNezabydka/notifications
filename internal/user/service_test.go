package user

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// fakeRepo is an in-memory repository for service tests.
type fakeRepo struct {
	byName map[string]*User
	byID   map[int64]*User
	nextID int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byName: map[string]*User{}, byID: map[int64]*User{}, nextID: 1}
}

func (f *fakeRepo) Create(_ context.Context, username, passwordHash string) (*User, error) {
	if _, ok := f.byName[username]; ok {
		return nil, ErrUsernameTaken
	}
	u := &User{ID: f.nextID, Username: username, Password: passwordHash}
	f.byName[username] = u
	f.byID[u.ID] = u
	f.nextID++
	return u, nil
}

func (f *fakeRepo) GetByUsername(_ context.Context, username string) (*User, error) {
	u, ok := f.byName[username]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (f *fakeRepo) Exists(_ context.Context, id int64) (bool, error) {
	_, ok := f.byID[id]
	return ok, nil
}

type stubIssuer struct{}

func (stubIssuer) Issue(int64) (string, error) { return "token", nil }

func newService() *Service { return NewService(newFakeRepo(), stubIssuer{}) }

func TestServiceSignUpHashesPassword(t *testing.T) {
	svc := newService()
	repo := svc.repo.(*fakeRepo)

	u, token, err := svc.SignUp(context.Background(), Credentials{Username: "alice", Password: "secret1"})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}
	if token == "" || u.ID == 0 {
		t.Fatalf("expected user+token, got %+v token=%q", u, token)
	}
	stored := repo.byName["alice"].Password
	if stored == "secret1" {
		t.Fatal("password stored in plaintext")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored), []byte("secret1")) != nil {
		t.Fatal("stored value is not a bcrypt hash of the password")
	}
}

func TestServiceSignUpDuplicate(t *testing.T) {
	svc := newService()
	creds := Credentials{Username: "alice", Password: "secret1"}
	if _, _, err := svc.SignUp(context.Background(), creds); err != nil {
		t.Fatalf("first signup: %v", err)
	}
	if _, _, err := svc.SignUp(context.Background(), creds); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("expected ErrUsernameTaken, got %v", err)
	}
}

func TestServiceLogIn(t *testing.T) {
	svc := newService()
	creds := Credentials{Username: "alice", Password: "secret1"}
	if _, _, err := svc.SignUp(context.Background(), creds); err != nil {
		t.Fatalf("signup: %v", err)
	}

	if _, token, err := svc.LogIn(context.Background(), creds); err != nil || token == "" {
		t.Fatalf("login: token=%q err=%v", token, err)
	}

	bad := Credentials{Username: "alice", Password: "wrongpw"}
	if _, _, err := svc.LogIn(context.Background(), bad); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: expected ErrInvalidCredentials, got %v", err)
	}

	unknown := Credentials{Username: "ghost", Password: "secret1"}
	if _, _, err := svc.LogIn(context.Background(), unknown); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("unknown user: expected ErrInvalidCredentials, got %v", err)
	}
}

func TestServiceExists(t *testing.T) {
	svc := newService()
	if _, _, err := svc.SignUp(context.Background(), Credentials{Username: "alice", Password: "secret1"}); err != nil {
		t.Fatalf("signup: %v", err)
	}
	if ok, _ := svc.Exists(context.Background(), 1); !ok {
		t.Fatal("expected user 1 to exist")
	}
	if ok, _ := svc.Exists(context.Background(), 999); ok {
		t.Fatal("expected user 999 to not exist")
	}
}
