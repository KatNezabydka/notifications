package notification

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"notifications-api/internal/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// allowAll is an auth.Authenticator that accepts every user id.
type allowAll struct{}

func (allowAll) Exists(_ context.Context, _ int64) (bool, error) { return true, nil }

var testTokens = auth.NewTokenManager("test-secret", time.Hour)

// fakeService is an in-memory Service implementation for handler tests.
type fakeService struct {
	items  map[int64]*Notification
	nextID int64
}

func newFakeService() *fakeService {
	return &fakeService{items: make(map[int64]*Notification), nextID: 1}
}

func (f *fakeService) Create(_ context.Context, userID int64, in CreateInput) (*Notification, error) {
	status := in.Status
	if status == "" {
		status = StatusUnread
	}
	n := &Notification{ID: f.nextID, Text: in.Text, Status: status, UserID: userID, Timestamp: Date(time.Now())}
	f.items[n.ID] = n
	f.nextID++
	return n, nil
}

func (f *fakeService) Get(_ context.Context, userID, id int64) (*Notification, error) {
	n, ok := f.items[id]
	if !ok || n.UserID != userID {
		return nil, ErrNotFound
	}
	return n, nil
}

func (f *fakeService) List(_ context.Context, userID int64, _, _ int) ([]Notification, error) {
	out := make([]Notification, 0, len(f.items))
	for _, n := range f.items {
		if n.UserID == userID {
			out = append(out, *n)
		}
	}
	return out, nil
}

func (f *fakeService) Update(_ context.Context, userID, id int64, in UpdateInput) (*Notification, error) {
	n, ok := f.items[id]
	if !ok || n.UserID != userID {
		return nil, ErrNotFound
	}
	n.Text = in.Text
	n.Status = in.Status
	return n, nil
}

func (f *fakeService) Delete(_ context.Context, userID, id int64) error {
	n, ok := f.items[id]
	if !ok || n.UserID != userID {
		return ErrNotFound
	}
	delete(f.items, id)
	return nil
}

func testServer() *gin.Engine {
	router := gin.New()
	g := router.Group("/", auth.RequireUser(testTokens, allowAll{}))
	NewHandler(newFakeService()).Register(g)
	return router
}

func do(t *testing.T, router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	token, err := testTokens.Issue(1)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// decodeData asserts a success envelope and unmarshals its data block.
func decodeData(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	var e struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode envelope: %v (body=%s)", err, rec.Body.String())
	}
	if e.Status != "ok" {
		t.Fatalf("expected status ok, got %q (body=%s)", e.Status, rec.Body.String())
	}
	if dst != nil {
		if err := json.Unmarshal(e.Data, dst); err != nil {
			t.Fatalf("decode data: %v", err)
		}
	}
}

func TestCreateAndGet(t *testing.T) {
	mux := testServer()

	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":"hi"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Notification Notification `json:"notification"`
	}
	decodeData(t, rec, &created)
	if created.Notification.Status != StatusUnread {
		t.Fatalf("expected default status unread, got %s", created.Notification.Status)
	}

	rec = do(t, mux, http.MethodGet, "/notifications/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
}

func TestCreateValidation(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateInvalidStatus(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":"hi","status":"bogus"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestGetNotFound(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodGet, "/notifications/123", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpdate(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"hi"}`)

	rec := do(t, mux, http.MethodPut, "/notifications/1", `{"text":"bye","status":"read"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var updated struct {
		Notification Notification `json:"notification"`
	}
	decodeData(t, rec, &updated)
	if updated.Notification.Text != "bye" || updated.Notification.Status != StatusRead {
		t.Fatalf("unexpected update result: %+v", updated.Notification)
	}
}

func TestUpdateNotFound(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodPut, "/notifications/999", `{"text":"bye","status":"read"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateValidation(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"hi"}`)

	cases := map[string]string{
		"empty text":     `{"text":"","status":"read"}`,
		"invalid status": `{"text":"bye","status":"bogus"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := do(t, mux, http.MethodPut, "/notifications/1", body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
		})
	}
}

func TestInvalidID(t *testing.T) {
	mux := testServer()
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		rec := do(t, mux, method, "/notifications/abc", `{"text":"x","status":"read"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s invalid id: expected 400, got %d", method, rec.Code)
		}
	}
}

func TestDelete(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"hi"}`)

	rec := do(t, mux, http.MethodDelete, "/notifications/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d", rec.Code)
	}
	rec = do(t, mux, http.MethodDelete, "/notifications/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on second delete, got %d", rec.Code)
	}
}

func TestList(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"a"}`)
	do(t, mux, http.MethodPost, "/notifications", `{"text":"b"}`)

	rec := do(t, mux, http.MethodGet, "/notifications", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d", rec.Code)
	}
	var resp struct {
		Notifications []Notification `json:"notifications"`
		Pagination    struct {
			Limit  int `json:"limit"`
			Offset int `json:"offset"`
		} `json:"pagination"`
	}
	decodeData(t, rec, &resp)
	if len(resp.Notifications) != 2 {
		t.Fatalf("expected 2, got %d", len(resp.Notifications))
	}
	if resp.Pagination.Limit != 50 || resp.Pagination.Offset != 0 {
		t.Fatalf("unexpected pagination: %+v", resp.Pagination)
	}
}
