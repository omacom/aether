package omarchy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveColorsTomlPreservesCommentsAndNativeKeys(t *testing.T) {
	dir := t.TempDir()
	colorsPath := filepath.Join(dir, "colors.toml")

	initial := `# Infrared Snooze
# Custom comment header
mode = "dark"

# Ember red accent
accent = "#cc432e" # inline note
background = "#150b0b"
dark_background = "#0f0808"
foreground = "#c2a08e"
red = "#c2445f"

# Shared border gradient
hyprland_active_border = "rgba(9e2418dd) rgba(cc432edd) 45deg"
`
	if err := os.WriteFile(colorsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	updatedColors := map[string]string{
		"accent":          "#d44b32",
		"background":      "#180d0d",
		"dark_background": "#100808",
		"foreground":      "#c2a08e",
		"red":             "#c2445f",
	}
	native := map[string]string{
		"hyprland_active_border": "rgba(9e2418dd) rgba(cc432edd) 45deg",
	}

	backupPath, err := SaveColorsToml(colorsPath, "dark", updatedColors, native, map[string]bool{}, true)
	if err != nil {
		t.Fatalf("SaveColorsToml failed: %v", err)
	}
	if backupPath == "" {
		t.Fatalf("expected archive backup path")
	}
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}

	raw, err := os.ReadFile(colorsPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)

	for _, want := range []string{
		"# Infrared Snooze",
		"# Custom comment header",
		`accent = "#d44b32" # inline note`,
		`background = "#180d0d"`,
		`hyprland_active_border = "rgba(9e2418dd) rgba(cc432edd) 45deg"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("saved colors.toml missing %q:\n%s", want, got)
		}
	}
}

func TestSaveColorsTomlThroughSymlinkPreservesSymlink(t *testing.T) {
	realDir := t.TempDir()
	linkParent := t.TempDir()
	realColors := filepath.Join(realDir, "colors.toml")
	if err := os.WriteFile(realColors, []byte("mode = \"light\"\nbackground = \"#f5e2b9\"\nforeground = \"#413a30\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(linkParent, "heavy-cream")
	if err := os.Symlink(realDir, linkDir); err != nil {
		t.Fatal(err)
	}

	_, err := SaveColorsToml(filepath.Join(linkDir, "colors.toml"), "light", map[string]string{
		"background": "#f7ecd4",
		"foreground": "#413a30",
	}, nil, map[string]bool{}, false)
	if err != nil {
		t.Fatalf("SaveColorsToml through symlink failed: %v", err)
	}

	info, err := os.Lstat(linkDir)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected symlink to remain intact")
	}

	raw, err := os.ReadFile(realColors)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `background = "#f7ecd4"`) {
		t.Fatalf("real repo colors.toml not updated: %s", string(raw))
	}
}

func TestLoadEditorThemeFromDirectory(t *testing.T) {
	dir := t.TempDir()
	content := `mode = "light"
accent = "#9b6d00"
selection = "#f3c460"
muted = "#8e7f68"
background = "#f5e2b9"
dark_background = "#ebd39f"
darker_background = "#dec185"
lighter_background = "#fbefd2"
foreground = "#413a30"
red = "#ce0000"
`
	if err := os.WriteFile(filepath.Join(dir, "colors.toml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	bgDir := filepath.Join(dir, "backgrounds")
	if err := os.MkdirAll(bgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bgDir, "01-cream.jpg"), []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadEditorTheme(dir)
	if err != nil {
		t.Fatalf("LoadEditorTheme failed: %v", err)
	}
	if loaded.Mode != "light" {
		t.Fatalf("expected light mode, got %s", loaded.Mode)
	}
	if loaded.Colors["dark_background"] != "#ebd39f" {
		t.Fatalf("expected dark_background #ebd39f, got %s", loaded.Colors["dark_background"])
	}
	if loaded.Colors["accent"] != "#9b6d00" {
		t.Fatalf("expected accent #9b6d00, got %s", loaded.Colors["accent"])
	}
	if len(loaded.Wallpapers) != 1 {
		t.Fatalf("expected 1 wallpaper, got %d", len(loaded.Wallpapers))
	}
}
