package cli

import (
	"context"
	"strings"
	"testing"

	"ligma/internal/exitcode"
	"ligma/internal/spdx"
)

func TestDispatchGetUsageValidation(t *testing.T) {
	d, _, _ := newHappyDispatcher()

	cases := [][]string{
		{"get"},
		{"get", ""},
		{"get", "MIT", "extra"},
	}
	for _, args := range cases {
		result := d.Dispatch(context.Background(), args)
		if result.ExitCode != exitcode.InvalidUsage {
			t.Fatalf("args=%v expected usage exit, got %d", args, result.ExitCode)
		}
		if !strings.Contains(result.Stderr, "invalid usage") {
			t.Fatalf("args=%v expected usage message, got %q", args, result.Stderr)
		}
	}
}

func TestDispatchGetUnknownID(t *testing.T) {
	d, s, _ := newHappyDispatcher()
	s.resolveErr = spdx.ErrUnknownID

	result := d.Dispatch(context.Background(), []string{"get", "NOPE"})
	if result.ExitCode != exitcode.UnknownID {
		t.Fatalf("expected unknown-id exit, got %d", result.ExitCode)
	}
}
