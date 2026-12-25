package update

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func writeFakeCommand(t *testing.T, dir, name string, exitCode int) {
	t.Helper()
	script := []byte(fmt.Sprintf("#!/bin/sh\nexit %d\n", exitCode))
	if err := os.WriteFile(filepath.Join(dir, name), script, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestDetectPackageUpdateCommand(t *testing.T) {
	tests := []struct {
		name   string
		pacman int // -1 means no pacman on PATH
		want   string
	}{
		{"no pacman", -1, ""},
		{"not owned by a package", 1, ""},
		{"owned by a package", 0, "omarchy-update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			if tt.pacman >= 0 {
				writeFakeCommand(t, dir, "pacman", tt.pacman)
			}
			if got := detectPackageUpdateCommand(); got != tt.want {
				t.Fatalf("detectPackageUpdateCommand() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpdateCommandPrefersBuildSetting(t *testing.T) {
	previous := packageUpdateCommand
	packageUpdateCommand = "apt upgrade"
	t.Cleanup(func() { packageUpdateCommand = previous })

	if got := UpdateCommand(); got != "apt upgrade" {
		t.Fatalf("UpdateCommand() = %q, want %q", got, "apt upgrade")
	}
}
