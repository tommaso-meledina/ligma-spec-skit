package cli

import (
	"strings"
	"testing"
)

func TestHelpTextDefaultsBinaryName(t *testing.T) {
	help := HelpText("")
	if !strings.Contains(help, "Usage: ligma <command> [arguments]") {
		t.Fatalf("expected default binary name in help text: %q", help)
	}
}
