package cli

import (
	"context"
	"testing"

	"ligma/internal/exitcode"
	"ligma/internal/spdx"
	"ligma/internal/writeout"
)

func TestDispatchErrorMessagesAreDeterministic(t *testing.T) {
	d, s, w := newHappyDispatcher()

	usage := d.Dispatch(context.Background(), []string{"unknown"})
	if usage.ExitCode != exitcode.InvalidUsage {
		t.Fatalf("expected usage error")
	}

	s.resolveErr = spdx.ErrUnknownID
	unknown := d.Dispatch(context.Background(), []string{"get", "nope"})
	if unknown.ExitCode != exitcode.UnknownID || unknown.Stderr != "unknown license ID" {
		t.Fatalf("unexpected unknown-id output: %#v", unknown)
	}

	s.resolveErr = nil
	s.detailErr = errSource
	source := d.Dispatch(context.Background(), []string{"get", "MIT"})
	if source.ExitCode != exitcode.SourceFailure {
		t.Fatalf("expected source failure")
	}

	s.detailErr = nil
	w.err = writeout.ErrInvalidTarget
	write := d.Dispatch(context.Background(), []string{"write", "MIT", "/bad"})
	if write.ExitCode != exitcode.WriteFailure || write.Stderr != "file write failure: invalid target directory" {
		t.Fatalf("unexpected write failure output: %#v", write)
	}
}
