package cli

import (
	"context"
	"strings"
	"testing"

	"ligma/internal/exitcode"
)

func TestDispatchLSSuccessSortedOutput(t *testing.T) {
	d, _, _ := newHappyDispatcher()

	result := d.Dispatch(context.Background(), []string{"ls"})
	if result.ExitCode != exitcode.Success {
		t.Fatalf("expected success, got %d", result.ExitCode)
	}
	if result.Stderr != "" {
		t.Fatalf("expected empty stderr, got %q", result.Stderr)
	}
	if result.Stdout != "Apache-2.0\nMIT" {
		t.Fatalf("unexpected stdout: %q", result.Stdout)
	}
}

func TestDispatchLSUsageError(t *testing.T) {
	d, _, _ := newHappyDispatcher()

	result := d.Dispatch(context.Background(), []string{"ls", "extra"})
	if result.ExitCode != exitcode.InvalidUsage {
		t.Fatalf("expected usage exit code, got %d", result.ExitCode)
	}
	if !strings.Contains(result.Stderr, "invalid usage") {
		t.Fatalf("expected usage message, got %q", result.Stderr)
	}
}
