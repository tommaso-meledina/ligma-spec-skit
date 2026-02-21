package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ligma/internal/exitcode"
)

func TestDispatchTopLevelValidationAndErrors(t *testing.T) {
	d, s, w := newHappyDispatcher()

	noArgs := d.Dispatch(context.Background(), nil)
	if noArgs.ExitCode != exitcode.InvalidUsage {
		t.Fatalf("expected usage error for no args")
	}

	helpArgs := d.Dispatch(context.Background(), []string{"help", "extra"})
	if helpArgs.ExitCode != exitcode.InvalidUsage {
		t.Fatalf("expected usage error for help extra args")
	}

	s.indexErr = errSource
	lsErr := d.Dispatch(context.Background(), []string{"ls"})
	if lsErr.ExitCode != exitcode.SourceFailure || !strings.Contains(lsErr.Stderr, "source access failure") {
		t.Fatalf("unexpected ls source error result: %#v", lsErr)
	}

	s.indexErr = nil
	s.resolveErr = errors.New("boom")
	getErr := d.Dispatch(context.Background(), []string{"get", "MIT"})
	if getErr.ExitCode != exitcode.SourceFailure {
		t.Fatalf("expected source failure for resolve error")
	}

	s.resolveErr = nil
	w.err = errors.New("disk full")
	writeErr := d.Dispatch(context.Background(), []string{"write", "MIT"})
	if writeErr.ExitCode != exitcode.WriteFailure || writeErr.Stderr != "file write failure" {
		t.Fatalf("unexpected generic write error result: %#v", writeErr)
	}
}
