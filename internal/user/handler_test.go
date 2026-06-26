package user

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// fakeService is a configurable service stub for handler status-code tests.
type fakeService struct {
	signUpErr error
	logInErr  error
}

func (f *fakeService) SignUp(_ context.Context, creds Credentials) (*User, string, error) {
	if f.signUpErr != nil {
		return nil, "", f.signUpErr
	}
	return &User{ID: 1, Username: creds.Username}, "token-xyz", nil
}

func (f *fakeService) LogIn(_ context.Context, creds Credentials) (*User, string, error) {
	if f.logInErr != nil {
		return nil, "", f.logInErr
	}
	return &User{ID: 1, Username: creds.Username}, "token-xyz", nil
}

func testServer(svc *fakeService) *gin.Engine {
	router := gin.New()
	NewHandler(svc).Register(router)
	return router
}

func do(t *testing.T, router *gin.Engine, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestSignupAndLogin(t *testing.T) {
	router := testServer(&fakeService{})

	rec := do(t, router, "/signup", `{"username":"alice","password":"secret1"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"password"`) {
		t.Fatalf("response leaked password field: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"token"`) {
		t.Fatalf("signup response missing token: %s", rec.Body.String())
	}

	rec = do(t, router, "/login", `{"username":"alice","password":"secret1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"token"`) {
		t.Fatalf("login response missing token: %s", rec.Body.String())
	}
}

func TestSignupValidation(t *testing.T) {
	router := testServer(&fakeService{})
	rec := do(t, router, "/signup", `{"username":"alice","password":"short"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestSignupDuplicate(t *testing.T) {
	router := testServer(&fakeService{signUpErr: ErrUsernameTaken})
	rec := do(t, router, "/signup", `{"username":"alice","password":"secret1"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	router := testServer(&fakeService{logInErr: ErrInvalidCredentials})
	rec := do(t, router, "/login", `{"username":"alice","password":"wrongpw"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
