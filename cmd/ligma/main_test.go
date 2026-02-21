package main

import (
	"bytes"
	"context"
	"testing"

	"ligma/internal/cli"
	"ligma/internal/exitcode"
	"ligma/internal/spdx"
)

type stubSPDX struct{}

func (s *stubSPDX) FetchIndex(context.Context) (spdx.LicenseIndex, error) {
	return spdx.LicenseIndex{
		Licenses: []spdx.LicenseIndexEntry{
			{LicenseID: "MIT"},
			{LicenseID: "Apache-2.0"},
		},
	}, nil
}

func (s *stubSPDX) ResolveCanonicalID(context.Context, string) (string, error) {
	return "MIT", nil
}

func (s *stubSPDX) FetchDetail(context.Context, string) (spdx.LicenseDocument, error) {
	return spdx.LicenseDocument{
		LicenseID:   "MIT",
		LicenseText: "Permission is hereby granted...",
	}, nil
}

type stubWriter struct{}

func (w *stubWriter) WriteLicenseText(dirArg string, canonicalID string, text string) (string, error) {
	return "/tmp/" + canonicalID + ".txt", nil
}

func TestExecuteCommandFlows(t *testing.T) {
	dispatcher := cli.NewDispatcher(&stubSPDX{}, &stubWriter{})

	tests := []struct {
		name     string
		args     []string
		wantExit int
		outHas   string
		errHas   string
	}{
		{name: "ls", args: []string{"ls"}, wantExit: exitcode.Success, outHas: "Apache-2.0\nMIT"},
		{name: "get", args: []string{"get", "mit"}, wantExit: exitcode.Success, outHas: "Permission is hereby granted..."},
		{name: "write", args: []string{"write", "MIT"}, wantExit: exitcode.Success, outHas: "/tmp/MIT.txt"},
		{name: "help", args: []string{"help"}, wantExit: exitcode.Success, outHas: "Usage: ligma <command> [arguments]"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			gotExit := execute(tc.args, dispatcher, &stdout, &stderr)
			if gotExit != tc.wantExit {
				t.Fatalf("exit = %d, want %d", gotExit, tc.wantExit)
			}
			if tc.outHas != "" && !bytes.Contains(stdout.Bytes(), []byte(tc.outHas)) {
				t.Fatalf("stdout = %q, expected to contain %q", stdout.String(), tc.outHas)
			}
			if tc.errHas != "" && !bytes.Contains(stderr.Bytes(), []byte(tc.errHas)) {
				t.Fatalf("stderr = %q, expected to contain %q", stderr.String(), tc.errHas)
			}
		})
	}
}

func TestExecuteWritesStderrForUsageError(t *testing.T) {
	dispatcher := cli.NewDispatcher(&stubSPDX{}, &stubWriter{})
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exit := execute([]string{}, dispatcher, &stdout, &stderr)
	if exit != exitcode.InvalidUsage {
		t.Fatalf("expected invalid usage exit code, got %d", exit)
	}
	if stderr.Len() == 0 {
		t.Fatalf("expected stderr output for usage error")
	}
}
