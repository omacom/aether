package theme

import (
	"path/filepath"
	"testing"
)

func TestCandidatePathsHoldsOnlyOmarchyStateTheme(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	paths := candidatePaths()
	wantState := filepath.Join(home, ".local", "state", "omarchy", "current", "theme", "colors.toml")
	if len(paths) != 1 || paths[0] != wantState {
		t.Fatalf("candidatePaths() = %v, want [%q]", paths, wantState)
	}
}
