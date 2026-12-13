package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sususu5/agent-sandbox/internal/task"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// Handler exposes HTTP endpoints for the sandbox control plane.
type Handler struct {
	tasks *task.Service
}

// NewHandler wires HTTP routes to the given task.Service and returns an http.Handler.
func NewHandler(tasks *task.Service) http.Handler {
	h := &Handler{tasks: tasks}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.handleHealth)
	mux.HandleFunc("POST /api/tasks", h.handleCreateTask)
	mux.HandleFunc("GET /api/tasks", h.handleListTasks)
	mux.HandleFunc("GET /api/tasks/{id}", h.handleGetTask)
	return mux
}

type createTaskRequest struct {
	Command   string   `json:"command"`
	Args      []string `json:"args"`
	TimeoutMs int64    `json:"timeout_ms"`
}

type listTasksResponse struct {
	Tasks []task.Task `json:"tasks"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createTaskRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	t, err := h.tasks.Submit(r.Context(), task.SubmitInput{
		Command:   req.Command,
		Args:      req.Args,
		TimeoutMs: req.TimeoutMs,
	})
	if err != nil {
		if errors.Is(err, task.ErrInvalidCommand) || errors.Is(err, task.ErrInvalidTimeout) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to submit task")
		return
	}

	writeJSON(w, http.StatusCreated, t)
}

func (h *Handler) handleListTasks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, listTasksResponse{
		Tasks: h.tasks.List(),
	})
}

func (h *Handler) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := h.tasks.Get(id)
	if err != nil {
		if errors.Is(err, task.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get task")
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
