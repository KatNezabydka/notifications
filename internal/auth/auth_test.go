package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type allowAll struct{}

func (allowAll) Exists(_ context.Context, _ int64) (bool, error) { return true, nil }

func TestTokenRoundTrip(t *testing.T) {
	tm := NewTokenManager("secret", time.Hour)
	token, err := tm.Issue(42)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	id, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if id != 42 {
		t.Fatalf("expected id 42, got %d", id)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	token, _ := NewTokenManager("right", time.Hour).Issue(1)
	if _, err := NewTokenManager("wrong", time.Hour).Parse(token); err == nil {
		t.Fatal("expected error parsing token signed with a different secret")
	}
}

func TestParseRejectsExpired(t *testing.T) {
	tm := NewTokenManager("secret", -time.Minute)
	token, _ := tm.Issue(1)
	if _, err := tm.Parse(token); err == nil {
		t.Fatal("expected error parsing expired token")
	}
}

func TestRequireUser(t *testing.T) {
	tm := NewTokenManager("secret", time.Hour)
	router := gin.New()
	router.GET("/me", RequireUser(tm, allowAll{}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": UserID(c)})
	})

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"not bearer", "Basic abc", http.StatusUnauthorized},
		{"garbage token", "Bearer not-a-token", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/me", http.NoBody)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}

	token, _ := tm.Issue(7)
	req := httptest.NewRequest(http.MethodGet, "/me", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid token status = %d, want 200", rec.Code)
	}
}
