package exitcode

import "testing"

func TestDescription(t *testing.T) {
	tests := []struct {
		name string
		code int
		want string
	}{
		{"success", Success, "success"},
		{"usage", InvalidUsage, "invalid usage"},
		{"unknown-id", UnknownID, "unknown license ID"},
		{"source", SourceFailure, "source access failure"},
		{"write", WriteFailure, "file write failure"},
		{"unknown", 99, "unknown exit code"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Description(tc.code); got != tc.want {
				t.Fatalf("Description(%d) = %q, want %q", tc.code, got, tc.want)
			}
		})
	}
}

func TestIsKnown(t *testing.T) {
	for _, code := range []int{Success, InvalidUsage, UnknownID, SourceFailure, WriteFailure} {
		if !IsKnown(code) {
			t.Fatalf("expected code %d to be known", code)
		}
	}
	if IsKnown(123) {
		t.Fatalf("unexpected known status for unknown code")
	}
}
