package cli

import (
	"strings"
	"testing"
)

func TestHelpTextListsCommandsAndExamples(t *testing.T) {
	help := HelpText("ligma")
	for _, want := range []string{
		"ligma ls",
		"ligma get <ID>",
		"ligma write <ID> [path]",
		"ligma help",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help text missing %q", want)
		}
	}
}

func TestHelpTextIncludesExitCodes(t *testing.T) {
	help := HelpText("ligma")
	for _, want := range []string{
		"0: success",
		"1: invalid usage",
		"2: unknown license ID",
		"3: source access failure",
		"4: file write failure",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help text missing %q", want)
		}
	}
}
