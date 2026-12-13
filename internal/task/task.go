package task

import "time"

// Status represents the lifecycle state of a command execution task.
type Status string

const (
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusTimedOut  Status = "timed_out"
	StatusFailed    Status = "failed"
)

// SubmitInput holds parameters for submitting a new task.
type SubmitInput struct {
	Command   string
	Args      []string
	TimeoutMs int64 // 0 uses the service default.
}

// Task records metadata and execution results for a single run.
type Task struct {
	ID         string     `json:"id"`
	Command    string     `json:"command"`
	Args       []string   `json:"args"`
	Status     Status     `json:"status"`
	Stdout     string     `json:"stdout"`
	Stderr     string     `json:"stderr"`
	ExitCode   int        `json:"exit_code"`
	Error      string     `json:"error,omitempty"`
	DurationMs int64      `json:"duration_ms"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}
