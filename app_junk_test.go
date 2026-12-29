package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aether/cli"
	"aether/internal/blueprint"
)

// A blueprint with additional images that are no pictures applies in the CLI and
// over IPC, and names them.
func TestBlueprintWithUnusableAdditionalImagesApplies(t *testing.T) {
	home := themeTomlEnv(t, false)
	wall := filepath.Join(home, "good.png")
	writeThemeFile(t, wall, "\x89PNG\r\n\x1a\n")
	empty, notes := filepath.Join(home, "1-empty.png"), filepath.Join(home, "notes.txt")
	writeThemeFile(t, empty, "")
	writeThemeFile(t, notes, "private notes")
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	err := blueprint.NewService().Save("junk", blueprint.Blueprint{Palette: blueprint.PaletteData{
		Colors: colors, Wallpaper: wall, AdditionalImages: []string{empty, notes},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if code := cli.Run([]string{"--apply-blueprint", "junk"}, EmbeddedTemplates); code != 0 {
		t.Fatalf("CLI exit code = %d", code)
	}
	app := NewApp()
	result, notices, err := app.applyBlueprint("junk")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Unusable, []string{empty, notes}) {
		t.Errorf("unusable = %v", result.Unusable)
	}
	want := "These files are not usable pictures or videos, so they are left out: " + empty + ", " + notes + "."
	if !slices.Contains(notices, want) {
		t.Errorf("notices = %q", notices)
	}
	entries, err := os.ReadDir(filepath.Join(result.ThemePath, "backgrounds"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "empty") || strings.Contains(entry.Name(), "notes") {
			t.Errorf("copied %s", entry.Name())
		}
	}
}

// The editor takes the wallpapers of a system theme card as they are listed.
func TestSystemThemeListHasNoJunkWallpaper(t *testing.T) {
	themeTomlEnv(t, false)
	dir := installTheme(t, "mac", "")
	os.Remove(filepath.Join(dir, "theme.toml"))
	writeThemeFile(t, filepath.Join(dir, "colors.toml"), "background = \"#101010\"\n")
	writeThemeFile(t, filepath.Join(dir, "backgrounds", "._0-photo.jpg"), "\x00\x05\x16\x07")
	writeThemeFile(t, filepath.Join(dir, "backgrounds", "1-empty.png"), "")
	good := filepath.Join(dir, "backgrounds", "2-good.png")
	writeThemeFile(t, good, "\x89PNG\r\n\x1a\n")
	themes, err := NewApp().LoadOmarchyThemes()
	if err != nil {
		t.Fatal(err)
	}
	for _, listed := range themes {
		if listed.Name == "mac" {
			if !slices.Equal(listed.Wallpapers, []string{good}) {
				t.Errorf("wallpapers = %v", listed.Wallpapers)
			}
			return
		}
	}
	t.Fatal("theme not listed")
}
