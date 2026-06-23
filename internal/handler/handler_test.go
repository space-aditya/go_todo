package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/space-aditya/go_todo/internal/model"
)

type fakeStore struct {
	createItem model.TodoItem
	createErr  error

	getItem model.TodoItem
	getOk   bool
	getErr  error

	listItems []model.TodoItem
	listErr   error

	updateItem model.TodoItem
	updateOk   bool
	updateErr  error

	deleteOk  bool
	deleteErr error
}

func (f *fakeStore) Create(task string, dueDate time.Time) (model.TodoItem, error) {
	return f.createItem, f.createErr
}

func (f *fakeStore) Get(id int64) (model.TodoItem, bool, error) {
	return f.getItem, f.getOk, f.getErr
}

func (f *fakeStore) List(includeCompleted bool) ([]model.TodoItem, error) {
	return f.listItems, f.listErr
}

func (f *fakeStore) Update(id int64, req model.UpdateRequest) (model.TodoItem, bool, error) {
	return f.updateItem, f.updateOk, f.updateErr
}

func (f *fakeStore) Delete(id int64) (bool, error) {
	return f.deleteOk, f.deleteErr
}

func makeRequest(t *testing.T, method, url string, body []byte) *http.Request {
	t.Helper()
	return httptest.NewRequest(method, url, bytes.NewReader(body))
}

func withURLParam(req *http.Request, key, value string) *http.Request {
	ctx := chi.NewRouteContext()
	ctx.URLParams.Add(key, value)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, ctx))
}

func TestHandler_Create_ValidatesPayload(t *testing.T) {
	handler := New(&fakeStore{}, zap.NewNop().Sugar())

	tests := []struct {
		name       string
		body       []byte
		wantStatus int
	}{
		{name: "invalid json", body: []byte("{bad}"), wantStatus: http.StatusBadRequest},
		{name: "missing task", body: []byte(`{"task":"","due_date":"2026-06-23"}`), wantStatus: http.StatusBadRequest},
		{name: "invalid due_date", body: []byte(`{"task":"task","due_date":"bad"}`), wantStatus: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := makeRequest(t, http.MethodPost, "/todos", tc.body)
			rec := httptest.NewRecorder()

			handler.Create(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
		})
	}
}

func TestHandler_Create_Succeeds(t *testing.T) {
	item := model.TodoItem{ID: 1, Task: "task", DueDate: time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)}
	handler := New(&fakeStore{createItem: item}, zap.NewNop().Sugar())

	body := []byte(`{"task":"task","due_date":"2026-06-23"}`)
	req := makeRequest(t, http.MethodPost, "/todos", body)
	rec := httptest.NewRecorder()

	handler.Create(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var resp model.Response
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Task != item.Task {
		t.Fatalf("expected task %q, got %q", item.Task, resp.Task)
	}
}

func TestHandler_Get_NotFoundAndSuccess(t *testing.T) {
	handler := New(&fakeStore{getOk: false}, zap.NewNop().Sugar())
	req := withURLParam(makeRequest(t, http.MethodGet, "/todos/1", nil), "id", "1")
	rec := httptest.NewRecorder()

	handler.Get(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	item := model.TodoItem{ID: 1, Task: "task", DueDate: time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)}
	handler = New(&fakeStore{getItem: item, getOk: true}, zap.NewNop().Sugar())
	req = withURLParam(makeRequest(t, http.MethodGet, "/todos/1", nil), "id", "1")
	rec = httptest.NewRecorder()

	handler.Get(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandler_Update_InvalidPayloadAndNotFound(t *testing.T) {
	handler := New(&fakeStore{updateOk: false}, zap.NewNop().Sugar())
	req := withURLParam(makeRequest(t, http.MethodPut, "/todos/1", []byte("{bad}")), "id", "1")
	rec := httptest.NewRecorder()

	handler.Update(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	req = withURLParam(makeRequest(t, http.MethodPut, "/todos/1", []byte(`{"task":"updated"}`)), "id", "1")
	rec = httptest.NewRecorder()
	handler.Update(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestHandler_Delete_NotFoundAndNoContent(t *testing.T) {
	handler := New(&fakeStore{deleteOk: false}, zap.NewNop().Sugar())
	req := withURLParam(makeRequest(t, http.MethodDelete, "/todos/1", nil), "id", "1")
	rec := httptest.NewRecorder()

	handler.Delete(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	handler = New(&fakeStore{deleteOk: true}, zap.NewNop().Sugar())
	req = withURLParam(makeRequest(t, http.MethodDelete, "/todos/1", nil), "id", "1")
	rec = httptest.NewRecorder()

	handler.Delete(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}
