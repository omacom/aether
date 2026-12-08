package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args      []string
		wantCmd   string
		wantTheme string
	}{
		{nil, "gui", ""},
		{[]string{"mcp"}, "mcp", ""},
		{[]string{"--help"}, "help", ""},
		{[]string{"-v"}, "version", ""},
		{[]string{"--theme", "heavy-cream"}, "gui", "heavy-cream"},
		{[]string{"-t", "/tmp/my-theme"}, "gui", "/tmp/my-theme"},
	}
	for _, tt := range tests {
		cmd, theme := parseArgs(tt.args)
		if cmd != tt.wantCmd || theme != tt.wantTheme {
			t.Errorf("parseArgs(%q) = (%q, %q), want (%q, %q)", tt.args, cmd, theme, tt.wantCmd, tt.wantTheme)
		}
	}
}
