package cli

import (
	"fmt"
	"strings"

	"ligma/internal/exitcode"
)

func HelpText(binary string) string {
	if binary == "" {
		binary = "ligma"
	}
	return strings.Join([]string{
		fmt.Sprintf("Usage: %s <command> [arguments]", binary),
		"",
		"Commands:",
		fmt.Sprintf("  %s ls", binary),
		fmt.Sprintf("  %s get <ID>", binary),
		fmt.Sprintf("  %s write <ID> [path]", binary),
		fmt.Sprintf("  %s help", binary),
		"",
		"Exit codes:",
		fmt.Sprintf("  %d: %s", exitcode.Success, exitcode.Description(exitcode.Success)),
		fmt.Sprintf("  %d: %s", exitcode.InvalidUsage, exitcode.Description(exitcode.InvalidUsage)),
		fmt.Sprintf("  %d: %s", exitcode.UnknownID, exitcode.Description(exitcode.UnknownID)),
		fmt.Sprintf("  %d: %s", exitcode.SourceFailure, exitcode.Description(exitcode.SourceFailure)),
		fmt.Sprintf("  %d: %s", exitcode.WriteFailure, exitcode.Description(exitcode.WriteFailure)),
	}, "\n")
}
