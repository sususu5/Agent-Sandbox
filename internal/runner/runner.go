package runner

import (
	"context"
	"time"
)

// Request describes a single command execution inside a sandbox.
type Request struct {
	Command string
	Args    []string
}

// Result holds the captured output and status of a completed command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
}

// Runner executes commands in an isolated (or local/mock) environment.
type Runner interface {
	Run(ctx context.Context, req Request) (Result, error)
}