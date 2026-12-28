package theme

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestWatcherFollowsThemeTomlTheme(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := filepath.Dir(candidatePaths()[0])
	write := func(name, content string, at time.Time) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now().Add(-time.Hour)
	write("theme.toml", "[colors]\n", start)
	write("colors.toml", "background = \"#101010\"\nforeground = \"#eeeeee\"\nred = \"#800000\"\n", start)

	watcher := NewThemeWatcher()
	colors := watcher.changedColors()
	// Omarchy's fallbacks for the keys the theme leaves out.
	for key, want := range map[string]string{
		"color0": "#101010", "bright_red": "#993333", "color9": "#993333",
		"accent": "", "bright_white": "#eeeeee",
	} {
		if colors[key] != want {
			t.Errorf("%s = %q, want %q", key, colors[key], want)
		}
	}
	if watcher.changedColors() != nil {
		t.Error("an unchanged file was reported again")
	}
	// omarchy theme mode rewrites colors.toml.
	write("colors.toml", "background = \"#fafafa\"\nforeground = \"#111111\"\n", start.Add(time.Minute))
	if colors := watcher.changedColors(); colors["background"] != "#fafafa" {
		t.Errorf("after the mode switch: %v", colors)
	}
}
