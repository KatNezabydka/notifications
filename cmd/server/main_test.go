package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"notifications-api/internal/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// testRouter builds the real composed router. Collaborators are nil because the
// routes exercised here (healthz and unauthenticated requests) never reach them.
func testRouter() *gin.Engine {
	return newRouter(auth.NewTokenManager("test-secret", time.Hour), nil, nil)
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody)
	rec := httptest.NewRecorder()
	testRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "ok")
	}
}

func TestNotificationRoutesRequireToken(t *testing.T) {
	router := testRouter()

	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/notifications"},
		{http.MethodPost, "/notifications"},
		{http.MethodGet, "/notifications/1"},
		{http.MethodPut, "/notifications/1"},
		{http.MethodDelete, "/notifications/1"},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, http.NoBody)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
		})
	}
}
