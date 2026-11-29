package main

import "testing"

func TestIsCLIArgs(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"--list-blueprints"}, true},
		{[]string{"--handle-url", "aether://apply"}, true},
		{[]string{"--generate", "wall.png"}, true},
		{[]string{"status"}, true},
		{[]string{"apply"}, true},
		{[]string{"upgrade"}, true},
		{nil, false},
		{[]string{}, false},
		{[]string{"--tab", "settings"}, false},
		{[]string{"foo"}, false},
		{[]string{"-x"}, false},
	}
	for _, tt := range tests {
		if got := isCLIArgs(tt.args); got != tt.want {
			t.Errorf("isCLIArgs(%q) = %v, want %v", tt.args, got, tt.want)
		}
	}
}
