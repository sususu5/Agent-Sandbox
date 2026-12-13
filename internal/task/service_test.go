package task

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/sususu5/agent-sandbox/internal/runner"
)

type fakeRunner func(ctx context.Context, req runner.Request) (runner.Result, error)

func (f fakeRunner) Run(ctx context.Context, req runner.Request) (runner.Result, error) {
	return f(ctx, req)
}

func TestService_Submit(t *testing.T) {
	tests := []struct {
		name       string
		in         SubmitInput
		fake       fakeRunner
		wantStatus Status
		wantExit   int
		wantErr    error
	}{
		{
			name: "completed with zero exit",
			in:   SubmitInput{Command: "echo", Args: []string{"hi"}},
			fake: func(context.Context, runner.Request) (runner.Result, error) {
				return runner.Result{Stdout: "hi\n", ExitCode: 0, Duration: 10 * time.Millisecond}, nil
			},
			wantStatus: StatusCompleted,
			wantExit:   0,
		},
		{
			name: "completed with non-zero exit",
			in:   SubmitInput{Command: "false"},
			fake: func(context.Context, runner.Request) (runner.Result, error) {
				return runner.Result{Stderr: "err", ExitCode: 2}, nil
			},
			wantStatus: StatusCompleted,
			wantExit:   2,
		},
		{
			name: "timed out",
			in:   SubmitInput{Command: "sleep", Args: []string{"10"}, TimeoutMs: 50},
			fake: func(context.Context, runner.Request) (runner.Result, error) {
				return runner.Result{}, context.DeadlineExceeded
			},
			wantStatus: StatusTimedOut,
		},
		{
			name: "runner failure",
			in:   SubmitInput{Command: "missing"},
			fake: func(context.Context, runner.Request) (runner.Result, error) {
				return runner.Result{}, errors.New("binary not found")
			},
			wantStatus: StatusFailed,
		},
		{
			name:    "empty command rejected",
			in:      SubmitInput{Command: "   "},
			wantErr: ErrInvalidCommand,
		},
		{
			name:    "timeout above max rejected",
			in:      SubmitInput{Command: "echo", TimeoutMs: 60000},
			wantErr: ErrInvalidTimeout,
		},
		{
			name:    "int64 max timeout rejected without overflow",
			in:      SubmitInput{Command: "echo", TimeoutMs: math.MaxInt64},
			wantErr: ErrInvalidTimeout,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(tc.fake)
			got, err := svc.Submit(context.Background(), tc.in)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Submit() error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Submit() unexpected error: %v", err)
			}
			if got.Status != tc.wantStatus {
				t.Errorf("Status = %q, want %q", got.Status, tc.wantStatus)
			}
			if got.ExitCode != tc.wantExit {
				t.Errorf("ExitCode = %d, want %d", got.ExitCode, tc.wantExit)
			}
			if got.FinishedAt == nil {
				t.Error("FinishedAt = nil, want non-nil")
			}
		})
	}
}

func TestService_ConcurrentSubmitAndList(t *testing.T) {
	svc := NewService(fakeRunner(func(context.Context, runner.Request) (runner.Result, error) {
		return runner.Result{Stdout: "ok"}, nil
	}))

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			if _, err := svc.Submit(context.Background(), SubmitInput{Command: "echo"}); err != nil {
				t.Errorf("Submit() error = %v", err)
			}
			_ = svc.List()
		}()
	}
	wg.Wait()

	if got := len(svc.List()); got != workers {
		t.Fatalf("len(List()) = %d, want %d", got, workers)
	}
}
