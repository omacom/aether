package cli

import (
	"bytes"
	"testing"

	"aether/internal/omarchy"
)

func TestPrintSupportMessage(t *testing.T) {
	tests := []struct {
		name  string
		state omarchy.SupportState
		out   string
		want  string
	}{
		{
			"old", omarchy.SupportOld, "4.0.6-1",
			"Aether needs Omarchy 4.5 or later\n" +
				"This system has Omarchy 4.0.6-1.\n" +
				"To update Omarchy, run omarchy-update in a terminal. Then start Aether again.\n",
		},
		{
			"unreadable", omarchy.SupportUnreadable, "",
			"Aether needs Omarchy 4.5 or later\n" +
				"Aether cannot read the Omarchy version.\n" +
				"To update Omarchy, run omarchy-update in a terminal. Then start Aether again.\n",
		},
		{
			"not found", omarchy.SupportNotFound, "",
			"Aether needs Omarchy 4.5 or later\n" +
				"Aether cannot find Omarchy on this system.\n" +
				"Install Omarchy 4.5 or later. Then start Aether again.\n",
		},
		{
			"unverified", omarchy.SupportUnverified, "dev (37c13fc9b1)",
			"Aether needs Omarchy 4.5 or later\n" +
				"Aether cannot verify compatibility for the linked Omarchy checkout.\n" +
				"Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again.\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			PrintSupportMessage(&buf, omarchy.Support{
				State: tt.state, Output: tt.out, Lines: omarchy.SupportMessage(tt.state, tt.out),
			})
			if buf.String() != tt.want {
				t.Errorf("got %q, want %q", buf.String(), tt.want)
			}
		})
	}
}

func TestIsMetaCommand(t *testing.T) {
	for _, arg := range []string{"--help", "-h", "--version", "-v"} {
		if !IsMetaCommand(arg) {
			t.Errorf("IsMetaCommand(%q) = false, want true", arg)
		}
	}
	for _, arg := range []string{"", "--generate", "upgrade", "-x", "--tab", "help"} {
		if IsMetaCommand(arg) {
			t.Errorf("IsMetaCommand(%q) = true, want false", arg)
		}
	}
}
