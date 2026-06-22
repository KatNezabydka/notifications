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
)

func init() {
	gin.SetMode(gin.TestMode)
}

// fakeService is an in-memory Service implementation for handler tests.
type fakeService struct {
	items  map[int64]*Notification
	nextID int64
}

func newFakeService() *fakeService {
	return &fakeService{items: make(map[int64]*Notification), nextID: 1}
}

func (f *fakeService) Create(_ context.Context, in CreateInput) (*Notification, error) {
	status := in.Status
	if status == "" {
		status = StatusUnread
	}
	n := &Notification{ID: f.nextID, Text: in.Text, Status: status, UserID: in.UserID, Timestamp: time.Now()}
	f.items[n.ID] = n
	f.nextID++
	return n, nil
}

func (f *fakeService) Get(_ context.Context, id int64) (*Notification, error) {
	n, ok := f.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return n, nil
}

func (f *fakeService) List(_ context.Context) ([]Notification, error) {
	out := make([]Notification, 0, len(f.items))
	for _, n := range f.items {
		out = append(out, *n)
	}
	return out, nil
}

func (f *fakeService) Update(_ context.Context, id int64, in UpdateInput) (*Notification, error) {
	n, ok := f.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	n.Text = in.Text
	n.Status = in.Status
	return n, nil
}

func (f *fakeService) Delete(_ context.Context, id int64) error {
	if _, ok := f.items[id]; !ok {
		return ErrNotFound
	}
	delete(f.items, id)
	return nil
}

func testServer() *gin.Engine {
	router := gin.New()
	NewHandler(newFakeService()).Register(router)
	return router
}

func do(t *testing.T, router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	reader := strings.NewReader(body)
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGet(t *testing.T) {
	mux := testServer()

	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":"hi","user_id":7}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created Notification
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Status != StatusUnread {
		t.Fatalf("expected default status unread, got %s", created.Status)
	}

	rec = do(t, mux, http.MethodGet, "/notifications/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
}

func TestCreateValidation(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":"","user_id":0}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateInvalidStatus(t *testing.T) {
	mux := testServer()
	rec := do(t, mux, http.MethodPost, "/notifications", `{"text":"hi","user_id":1,"status":"bogus"}`)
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
	do(t, mux, http.MethodPost, "/notifications", `{"text":"hi","user_id":1}`)

	rec := do(t, mux, http.MethodPut, "/notifications/1", `{"text":"bye","status":"read"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var updated Notification
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.Text != "bye" || updated.Status != StatusRead {
		t.Fatalf("unexpected update result: %+v", updated)
	}
}

func TestDelete(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"hi","user_id":1}`)

	rec := do(t, mux, http.MethodDelete, "/notifications/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", rec.Code)
	}
	rec = do(t, mux, http.MethodDelete, "/notifications/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on second delete, got %d", rec.Code)
	}
}

func TestList(t *testing.T) {
	mux := testServer()
	do(t, mux, http.MethodPost, "/notifications", `{"text":"a","user_id":1}`)
	do(t, mux, http.MethodPost, "/notifications", `{"text":"b","user_id":2}`)

	rec := do(t, mux, http.MethodGet, "/notifications", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d", rec.Code)
	}
	var list []Notification
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2, got %d", len(list))
	}
}
