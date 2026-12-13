package runner

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLocalRunner_Run(t *testing.T) {
	r := NewLocalRunner()

	tests := []struct {
		name         string
		req          Request
		timeout      time.Duration
		wantStdout   string
		wantStderr   string
		wantExitCode int
		wantErr      error
	}{
		{
			name:         "success echo",
			req:          Request{Command: "echo", Args: []string{"hello sandbox"}},
			timeout:      2 * time.Second,
			wantStdout:   "hello sandbox",
			wantExitCode: 0,
		},
		{
			name:         "non-zero exit code is returned in Result",
			req:          Request{Command: "sh", Args: []string{"-c", "echo boom >&2; exit 42"}},
			timeout:      2 * time.Second,
			wantStderr:   "boom",
			wantExitCode: 42,
		},
		{
			name:    "empty command returns sentinel error",
			req:     Request{},
			timeout: time.Second,
			wantErr: ErrEmptyCommand,
		},
		{
			name:    "exceeds timeout returns DeadlineExceeded",
			req:     Request{Command: "sleep", Args: []string{"5"}},
			timeout: 80 * time.Millisecond,
			wantErr: context.DeadlineExceeded,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()

			got, err := r.Run(ctx, tc.req)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Run() error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Run() unexpected error: %v", err)
			}
			if got.ExitCode != tc.wantExitCode {
				t.Errorf("ExitCode = %d, want %d", got.ExitCode, tc.wantExitCode)
			}
			if tc.wantStdout != "" && !strings.Contains(got.Stdout, tc.wantStdout) {
				t.Errorf("Stdout = %q, want substring %q", got.Stdout, tc.wantStdout)
			}
			if tc.wantStderr != "" && !strings.Contains(got.Stderr, tc.wantStderr) {
				t.Errorf("Stderr = %q, want substring %q", got.Stderr, tc.wantStderr)
			}
		})
	}
}