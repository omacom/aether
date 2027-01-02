package theme

import (
	"context"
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
	write("colors.toml", "", start.Add(time.Minute))
	if colors := watcher.changedColors(); colors != nil {
		t.Fatalf("empty colors.toml produced fallback colors: %v", colors)
	}

	// omarchy theme mode rewrites colors.toml.
	write("colors.toml", "background = \"#fafafa\"\nforeground = \"#111111\"\n", start.Add(time.Minute))
	if colors := watcher.changedColors(); colors["background"] != "#fafafa" {
		t.Errorf("after the mode switch: %v", colors)
	}
}

func TestWatcherDetectsOlderEqualSymlinkAndPartialWrites(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	colorsPath := candidatePaths()[0]
	dir := filepath.Dir(colorsPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	writeAt := func(path, content string, at time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}

	newer := time.Now().Truncate(time.Second)
	older := newer.Add(-24 * time.Hour)

	// Start with a freshly written theme.
	writeAt(colorsPath, "background = \"#111111\"\nforeground = \"#eeeeee\"\n", newer)
	watcher := NewThemeWatcher()
	if colors := watcher.changedColors(); colors["background"] != "#111111" {
		t.Fatalf("initial colors = %v, want #111111", colors)
	}
	if watcher.changedColors() != nil {
		t.Fatal("unchanged file reported twice")
	}

	// Switch to a symlink pointing at an older packaged theme file.
	packagedDir := t.TempDir()
	themeA := filepath.Join(packagedDir, "theme-a.toml")
	themeB := filepath.Join(packagedDir, "theme-b.toml")
	writeAt(themeA, "background = \"#222222\"\nforeground = \"#dddddd\"\n", older)
	writeAt(themeB, "background = \"#333333\"\nforeground = \"#cccccc\"\n", older)

	if err := os.Remove(colorsPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(themeA, colorsPath); err != nil {
		t.Fatal(err)
	}
	if colors := watcher.changedColors(); colors["background"] != "#222222" {
		t.Fatalf("older symlink target missed: %v", colors)
	}

	// Switch to another packaged theme with identical mtime and file size.
	if err := os.Remove(colorsPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(themeB, colorsPath); err != nil {
		t.Fatal(err)
	}
	if colors := watcher.changedColors(); colors["background"] != "#333333" {
		t.Fatalf("same-mtime/same-size symlink switch missed: %v", colors)
	}

	// A sibling theme.toml appearing changes fallback resolution even without touching colors.toml.
	themeTomlPath := filepath.Join(dir, "theme.toml")
	writeAt(themeTomlPath, "[colors]\n", older)
	if colors := watcher.changedColors(); colors["bright_white"] != "#cccccc" {
		t.Fatalf("sibling theme.toml addition missed: %v", colors)
	}
	if err := os.Remove(themeTomlPath); err != nil {
		t.Fatal(err)
	}
	if colors := watcher.changedColors(); colors == nil || colors["bright_white"] != "" {
		t.Fatalf("sibling theme.toml removal missed: %v", colors)
	}

	// A mid-write empty colors.toml must not poison cached state for the completed write.
	midWrite := newer.Add(time.Minute)
	if err := os.Remove(colorsPath); err != nil {
		t.Fatal(err)
	}
	writeAt(colorsPath, "", midWrite)
	if colors := watcher.changedColors(); colors != nil {
		t.Fatalf("empty mid-write file should return nil, got %v", colors)
	}
	writeAt(colorsPath, "background = \"#444444\"\nforeground = \"#bbbbbb\"\n", midWrite)
	if colors := watcher.changedColors(); colors["background"] != "#444444" {
		t.Fatalf("completed write at same mtime after empty read was missed: %v", colors)
	}
}

func TestWatcherPollStopsOnContextCancelAndDoubleStop(t *testing.T) {
	watcher := NewThemeWatcher()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watcher.poll(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("poll did not exit when context was canceled")
	}

	// Calling Stop repeatedly must not panic.
	watcher.Stop()
	watcher.Stop()
}
