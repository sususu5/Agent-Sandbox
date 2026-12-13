package task

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sususu5/agent-sandbox/internal/runner"
)

const (
	defaultTimeout = 5 * time.Second
	maxTimeout     = 30 * time.Second
)

var (
	ErrInvalidCommand = errors.New("command must not be empty")
	ErrInvalidTimeout = errors.New("timeout_ms must be between 0 and 30000")
	ErrNotFound       = errors.New("task not found")
)

// Service manages task submission, execution, and in-memory history.
type Service struct {
	runner runner.Runner

	mu     sync.RWMutex
	nextID uint64
	tasks  []Task
	index  map[string]int
}

// NewService creates a Service backed by the given Runner.
func NewService(r runner.Runner) *Service {
	return &Service{
		runner: r,
		index:  make(map[string]int),
	}
}

// Submit validates, executes, and records a task synchronously.
func (s *Service) Submit(ctx context.Context, in SubmitInput) (Task, error) {
	cmd := strings.TrimSpace(in.Command)
	if cmd == "" {
		return Task{}, ErrInvalidCommand
	}

	timeout := defaultTimeout
	if in.TimeoutMs < 0 || time.Duration(in.TimeoutMs)*time.Millisecond > maxTimeout {
		return Task{}, ErrInvalidTimeout
	}
	if in.TimeoutMs > 0 {
		timeout = time.Duration(in.TimeoutMs) * time.Millisecond
	}

	// Copy Args so caller mutations cannot race with stored state.
	argsCopy := append([]string(nil), in.Args...)

	// 1. Create and store the initial running record under lock.
	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("task-%d", s.nextID)
	t := Task{
		ID:        id,
		Command:   cmd,
		Args:      argsCopy,
		Status:    StatusRunning,
		CreatedAt: time.Now().UTC(),
	}
	s.index[id] = len(s.tasks)
	s.tasks = append(s.tasks, t)
	s.mu.Unlock()

	// 2. Run the command WITHOUT holding s.mu so other requests aren't blocked.
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	res, runErr := s.runner.Run(runCtx, runner.Request{
		Command: cmd,
		Args:    argsCopy,
	})

	// 3. Re-acquire lock to finalize the task state.
	finished := time.Now().UTC()
	s.mu.Lock()
	idx := s.index[id]
	updated := s.tasks[idx]
	updated.Stdout = res.Stdout
	updated.Stderr = res.Stderr
	updated.ExitCode = res.ExitCode
	updated.DurationMs = res.Duration.Milliseconds()
	updated.FinishedAt = &finished

	switch {
	case runErr == nil:
		updated.Status = StatusCompleted
	case errors.Is(runErr, context.DeadlineExceeded):
		updated.Status = StatusTimedOut
		updated.Error = runErr.Error()
	default:
		updated.Status = StatusFailed
		updated.Error = runErr.Error()
	}

	s.tasks[idx] = updated
	s.mu.Unlock()

	return updated, nil
}

// List returns all tasks ordered from newest to oldest.
func (s *Service) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Task, len(s.tasks))
	for i := range s.tasks {
		out[i] = s.tasks[len(s.tasks)-1-i]
	}
	return out
}

// Get returns a single task by ID.
func (s *Service) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	idx, ok := s.index[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return s.tasks[idx], nil
}
