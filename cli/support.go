package cli

import (
	"fmt"
	"io"

	"aether/internal/omarchy"
)

// IsMetaCommand reports whether arg is a command that reads no system state.
// These commands run on every system.
func IsMetaCommand(arg string) bool {
	switch arg {
	case "--help", "-h", "--version", "-v":
		return true
	}
	return false
}

// PrintSupportMessage writes the 3 lines of the blocking message to w.
func PrintSupportMessage(w io.Writer, s omarchy.Support) {
	for _, line := range s.Lines {
		fmt.Fprintln(w, line)
	}
}
