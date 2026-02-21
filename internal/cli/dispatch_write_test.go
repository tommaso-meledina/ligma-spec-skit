package cli

import (
	"context"
	"testing"

	"ligma/internal/exitcode"
	"ligma/internal/writeout"
)

func TestDispatchWriteValidationAndSuccess(t *testing.T) {
	d, _, writer := newHappyDispatcher()

	result := d.Dispatch(context.Background(), []string{"write", "MIT", "/tmp"})
	if result.ExitCode != exitcode.Success {
		t.Fatalf("expected success, got %d", result.ExitCode)
	}
	if writer.lastDir != "/tmp" || writer.lastID != "MIT" {
		t.Fatalf("unexpected write inputs: dir=%q id=%q", writer.lastDir, writer.lastID)
	}
}

func TestDispatchWriteInvalidTargetMapsToExitCode4(t *testing.T) {
	d, _, writer := newHappyDispatcher()
	writer.err = writeout.ErrInvalidTarget

	result := d.Dispatch(context.Background(), []string{"write", "MIT", "/nope"})
	if result.ExitCode != exitcode.WriteFailure {
		t.Fatalf("expected write-failure exit, got %d", result.ExitCode)
	}
}

func TestDispatchWriteUsageErrors(t *testing.T) {
	d, _, _ := newHappyDispatcher()
	for _, args := range [][]string{
		{"write"},
		{"write", "MIT", "a", "b"},
	} {
		result := d.Dispatch(context.Background(), args)
		if result.ExitCode != exitcode.InvalidUsage {
			t.Fatalf("args=%v expected usage exit code, got %d", args, result.ExitCode)
		}
	}
}
