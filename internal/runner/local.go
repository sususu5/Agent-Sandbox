package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// ErrEmptyCommand is returned when a run request has no command.
var ErrEmptyCommand = errors.New("command must not be empty")

// LocalRunner executes commands directly on the host via os/exec.
type LocalRunner struct{}

// NewLocalRunner creates a LocalRunner.
func NewLocalRunner() *LocalRunner {
	return &LocalRunner{}
}

// Run executes req until completion or ctx cancellation.
func (r *LocalRunner) Run(ctx context.Context, req Request) (Result, error) {
	if req.Command == "" {
		return Result{}, ErrEmptyCommand
	}

	start := time.Now()
	cmd := exec.CommandContext(ctx, req.Command, req.Args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := Result{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: time.Since(start),
	}

	// Must check ctx.Err() before ExitError, because timeout kills the process
	// and surfaces as an ExitError ("signal: killed").
	if err != nil {
		if ctx.Err() != nil {
			return res, fmt.Errorf("run %q: %w", req.Command, ctx.Err())
		}

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, nil
		}
		return res, fmt.Errorf("run %q: %w", req.Command, err)
	}

	return res, nil
}
