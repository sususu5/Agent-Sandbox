package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sususu5/agent-sandbox/internal/runner"
	"github.com/sususu5/agent-sandbox/internal/task"
)

type fakeRunner func(ctx context.Context, req runner.Request) (runner.Result, error)

func (f fakeRunner) Run(ctx context.Context, req runner.Request) (runner.Result, error) {
	return f(ctx, req)
}

func TestHandler_Health(t *testing.T) {
	h := NewHandler(task.NewService(fakeRunner(nil)))
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHandler_CreateListAndGetTask(t *testing.T) {
	svc := task.NewService(fakeRunner(func(_ context.Context, req runner.Request) (runner.Result, error) {
		return runner.Result{Stdout: "ran:" + req.Command, ExitCode: 0}, nil
	}))
	h := NewHandler(svc)

	// 1. POST /api/tasks
	body := bytes.NewBufferString(`{"command":"echo","args":["hello"],"timeout_ms":1000}`)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d; body = %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var created task.Task
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID == "" || created.Status != task.StatusCompleted || created.Stdout != "ran:echo" {
		t.Fatalf("unexpected created task: %+v", created)
	}

	// 2. GET /api/tasks
	listReq := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("GET list status = %d, want %d", listRec.Code, http.StatusOK)
	}
	var listResp listTasksResponse
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResp.Tasks) != 1 || listResp.Tasks[0].ID != created.ID {
		t.Fatalf("unexpected list response: %+v", listResp)
	}

	// 3. GET /api/tasks/{id} (found)
	getReq := httptest.NewRequest(http.MethodGet, "/api/tasks/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("GET by id status = %d, want %d", getRec.Code, http.StatusOK)
	}

	// 4. GET /api/tasks/{id} (not found)
	missingReq := httptest.NewRequest(http.MethodGet, "/api/tasks/does-not-exist", nil)
	missingRec := httptest.NewRecorder()
	h.ServeHTTP(missingRec, missingReq)

	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("GET missing status = %d, want %d", missingRec.Code, http.StatusNotFound)
	}
}

func TestHandler_CreateTaskValidationErrors(t *testing.T) {
	h := NewHandler(task.NewService(fakeRunner(nil)))

	tests := []struct {
		name string
		body string
	}{
		{name: "malformed json", body: `{bad`},
		{name: "unknown field", body: `{"command":"echo","foo":"bar"}`},
		{name: "empty command", body: `{"command":"   "}`},
		{name: "timeout too large", body: `{"command":"echo","timeout_ms":99999}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}
