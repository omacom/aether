package omarchy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestThemeSearchDirsExtraDirsFirst(t *testing.T) {
	t.Setenv(extraThemeDirsEnv, "/tmp/aether-test-themes:/opt/themes")

	dirs := themeSearchDirs()
	if len(dirs) < 5 {
		t.Fatalf("expected at least 5 dirs (2 extra + 3 default), got %d: %v", len(dirs), dirs)
	}
	if dirs[0] != "/tmp/aether-test-themes" {
		t.Errorf("first dir = %q, want /tmp/aether-test-themes", dirs[0])
	}
	if dirs[1] != "/opt/themes" {
		t.Errorf("second dir = %q, want /opt/themes", dirs[1])
	}

	home, _ := os.UserHomeDir()
	expectedDefaults := []string{
		filepath.Join(home, ".config", "omarchy", "themes"),
		filepath.Join("/usr/share/omarchy", "themes"),
		filepath.Join(home, ".config", "themes"),
	}
	for i, want := range expectedDefaults {
		got := dirs[2+i]
		if got != want {
			t.Errorf("default dir[%d] = %q, want %q", i, got, want)
		}
	}
}

func TestThemeSearchDirsEmptyEntries(t *testing.T) {
	t.Setenv(extraThemeDirsEnv, ":/foo::/bar:")

	dirs := themeSearchDirs()
	got := strings.Join(dirs, ",")
	if !strings.Contains(got, "/foo") || !strings.Contains(got, "/bar") {
		t.Errorf("expected /foo and /bar in dirs, got %v", dirs)
	}
	for _, d := range dirs {
		if d == "" {
			t.Errorf("empty entry leaked into dirs: %v", dirs)
		}
	}
}

func TestThemeSearchDirsNoEnv(t *testing.T) {
	t.Setenv(extraThemeDirsEnv, "")

	dirs := themeSearchDirs()
	if len(dirs) != 3 {
		t.Errorf("expected 3 default dirs without env, got %d: %v", len(dirs), dirs)
	}
}

func TestLoadAllThemesPreservesExtendedColors(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, "themes")
	themeDir := filepath.Join(root, "distinct-accent")
	if err := os.MkdirAll(themeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `accent = "#0fdfaf"
background = "#072626"
foreground = "#d3b58d"
red = "#504038"
green = "#3fdf1f"
yellow = "#d3b58d"
blue = "#000080"
magenta = "#add8e6"
cyan = "#0fdfaf"
bright_red = "#d3b58d"
bright_green = "#90ee90"
bright_yellow = "#b4eeb4"
bright_blue = "#0000ff"
bright_magenta = "#ffffff"
bright_cyan = "#add8e6"
`
	if err := os.WriteFile(filepath.Join(themeDir, "colors.toml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(extraThemeDirsEnv, root)

	themes, err := LoadAllThemes()
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range themes {
		if theme.Name != "distinct-accent" {
			continue
		}
		if got := theme.ExtendedColors["accent"]; got != "#0fdfaf" {
			t.Errorf("accent = %q, want #0fdfaf", got)
		}
		if got := theme.Colors[4]; got != "#000080" {
			t.Errorf("blue = %q, want #000080", got)
		}
		if theme.CanApply {
			t.Error("extra-root-only theme should be edit-only")
		}
		return
	}
	t.Fatal("distinct-accent theme not found")
}

func TestLoadAllThemesComposesNativeOverlay(t *testing.T) {
	home := t.TempDir()
	omarchyRoot := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", omarchyRoot)
	t.Setenv(extraThemeDirsEnv, "")

	stock := filepath.Join(omarchyRoot, "themes", "native")
	user := filepath.Join(home, ".config", "omarchy", "themes", "native")
	for _, dir := range []string{filepath.Join(stock, "backgrounds"), filepath.Join(user, "backgrounds")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	colors := `mode = "light"
background = "#eeeeee"
foreground = "#111111"
red = "#aa0000"
green = "#00aa00"
yellow = "#aaaa00"
blue = "#0000aa"
magenta = "#aa00aa"
cyan = "#00aaaa"
muted = "#777777"
bright_red = "#ff0000"
bright_green = "#00ff00"
bright_yellow = "#ffff00"
bright_blue = "#0000ff"
bright_magenta = "#ff00ff"
bright_cyan = "#00ffff"
bright_foreground = "#ffffff"
hyprland_active_border = "45deg #ff0000 #0000ff"
`
	if err := os.WriteFile(filepath.Join(stock, "colors.toml"), []byte(colors), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stock, "backgrounds", "same.png"), []byte("stock"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(user, "backgrounds", "same.png"), []byte("user"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(user, "backgrounds", "extra.webp"), []byte("user"), 0o644); err != nil {
		t.Fatal(err)
	}

	themes, err := LoadAllThemes()
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range themes {
		if theme.Name != "native" {
			continue
		}
		if !theme.IsOverlay || !theme.IsUserTheme {
			t.Errorf("overlay flags = overlay:%v user:%v", theme.IsOverlay, theme.IsUserTheme)
		}
		if !theme.CanApply {
			t.Error("native overlay theme should be applicable")
		}
		if theme.Mode != "light" {
			t.Errorf("mode = %q, want light", theme.Mode)
		}
		if got := theme.NativeColors["hyprland_active_border"]; got != "45deg #ff0000 #0000ff" {
			t.Errorf("native color = %q", got)
		}
		if len(theme.Wallpapers) != 2 {
			t.Fatalf("wallpapers = %v, want two merged images", theme.Wallpapers)
		}
		for _, path := range theme.Wallpapers {
			if filepath.Base(path) == "same.png" && path != filepath.Join(user, "backgrounds", "same.png") {
				t.Errorf("overlay wallpaper = %q, want user source", path)
			}
		}
		return
	}
	t.Fatal("native overlay theme not found")
}

func TestLoadAllThemesSkipsInvalidSymlinkTargets(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", t.TempDir())
	t.Setenv(extraThemeDirsEnv, "")
	userRoot := filepath.Join(home, ".config", "omarchy", "themes")
	if err := os.MkdirAll(userRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "missing"), filepath.Join(userRoot, "broken")); err != nil {
		t.Fatal(err)
	}
	fileTarget := filepath.Join(home, "theme-file")
	if err := os.WriteFile(fileTarget, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fileTarget, filepath.Join(userRoot, "file-link")); err != nil {
		t.Fatal(err)
	}

	themes, err := LoadAllThemes()
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range themes {
		if theme.Name == "broken" || theme.Name == "file-link" {
			t.Errorf("invalid symlink target was discovered: %s", theme.Name)
		}
	}
}

func TestModeWallpapers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	user, stock := t.TempDir(), t.TempDir()
	write := func(path string) {
		t.Helper()
		writeThemeName(t, path, path)
	}
	link := func(target, path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}
	at := func(root, name string) string { return filepath.Join(root, "backgrounds", name) }
	own := filepath.Join(home, ".config", "omarchy", "backgrounds", "both")

	write(at(stock, "1-shared.png"))
	write(at(stock, "2-override.png"))
	write(at(user, "2-override.png"))
	// A lower layer's mode file still beats a higher layer's shared one.
	write(at(stock, "light/2-override.png"))
	write(at(stock, "dark/3-dark.png"))
	link("../2-override.png", at(user, "dark/4-linked.png"))
	link("missing.png", at(user, "dark/5-broken.png"))
	link(at(stock, "1-shared.png"), at(user, "light/1-shared.png"))
	write(filepath.Join(own, "6-own.png"))
	write(filepath.Join(own, "dark", "7-ignored.png"))
	sources := []string{user, stock, filepath.Join(home, "absent")}

	for mode, want := range map[string][]ModeWallpaper{
		ModeDark: {
			{Path: at(stock, "1-shared.png"), Shared: true},
			{Path: at(user, "2-override.png")},
			{Path: at(stock, "dark/3-dark.png")},
			{Path: at(user, "dark/4-linked.png")},
			{Path: filepath.Join(own, "6-own.png"), Shared: true},
		},
		ModeLight: {
			{Path: at(user, "light/1-shared.png"), Shared: true},
			{Path: at(stock, "light/2-override.png")},
			{Path: filepath.Join(own, "6-own.png"), Shared: true},
		},
	} {
		if got := ModeWallpapers("both", sources, mode); !slices.Equal(got, want) {
			t.Errorf("%s wallpapers = %+v, want %+v", mode, got, want)
		}
	}

	// The list without modes stays at the top folders.
	want := []string{at(stock, "1-shared.png"), at(user, "2-override.png"), filepath.Join(own, "6-own.png")}
	if got := mergedBackgrounds("both", sources); !slices.Equal(got, want) {
		t.Errorf("merged = %v, want %v", got, want)
	}
}

const scanThemeToml = `[dark.colors]
background = "#101010"
foreground = "#eeeeee"
red = "#aa0000"

[light.colors]
background = "#fafafa"
foreground = "#111111"
red = "#bb0000"
`

// scanEnv gives a scan its own HOME and Omarchy, and returns the user and stock
// theme folders.
func scanEnv(t *testing.T, readsThemeToml bool) (user, stock string) {
	t.Helper()
	home, root, bin := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", root)
	t.Setenv("OMARCHY_PACKAGED_THEMES_PATH", filepath.Join(home, "packaged"))
	t.Setenv(extraThemeDirsEnv, "")
	t.Setenv("PATH", bin)
	if readsThemeToml {
		if err := os.WriteFile(filepath.Join(bin, themeUnpackCommand), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(home, ".config", "omarchy", "themes"), filepath.Join(root, "themes")
}

func scanByName(t *testing.T) map[string]Theme {
	t.Helper()
	themes, err := LoadAllThemes()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Theme{}
	for _, theme := range themes {
		byName[theme.Name] = theme
	}
	return byName
}

func TestLoadAllThemesPrefersThemeToml(t *testing.T) {
	user, stock := scanEnv(t, true)
	flat := "background = \"#333333\"\nforeground = \"#cccccc\"\n"
	// The stock theme's theme.toml beats the user's colors.toml.
	writeThemeName(t, filepath.Join(stock, "layered", "theme.toml"), scanThemeToml)
	writeThemeName(t, filepath.Join(user, "layered", "colors.toml"), flat)
	writeThemeName(t, filepath.Join(stock, "layered", "backgrounds", "shared.png"), "x")
	writeThemeName(t, filepath.Join(stock, "layered", "backgrounds", "light", "day.png"), "x")
	writeThemeName(t, filepath.Join(stock, "layered", "backgrounds", "dark", "night.png"), "x")
	packaged := filepath.Join(os.Getenv("OMARCHY_PACKAGED_THEMES_PATH"), "layered", "backgrounds", "packaged.png")
	writeThemeName(t, packaged, "x")
	writeThemeName(t, filepath.Join(user, "damaged", "theme.toml"), "[colors]\nbackground = \n")
	writeThemeName(t, filepath.Join(user, "damaged", "colors.toml"), flat)
	writeThemeName(t, filepath.Join(user, "plain", "colors.toml"), flat)
	writeThemeName(t, filepath.Join(user, "plain", managedMarker), "aether\n")
	writeThemeName(t, filepath.Join(user, "owned", "theme.toml"), scanThemeToml)
	writeThemeName(t, filepath.Join(user, "owned", "colors.toml"), flat)
	writeThemeName(t, filepath.Join(user, "owned", managedMarker), "aether\n")
	writeThemeName(t, themeModeFile(), "light\n")

	themes := scanByName(t)

	layered := themes["layered"]
	if !layered.HasThemeToml || layered.Mode != ModeLight || layered.Background != "#fafafa" || layered.Colors[1] != "#bb0000" || !layered.CanApply {
		t.Errorf("layered = %+v", layered)
	}
	if !slices.Equal(layered.Modes, []string{ModeLight, ModeDark}) {
		t.Errorf("modes = %v", layered.Modes)
	}
	var names []string
	for _, path := range layered.Wallpapers {
		names = append(names, filepath.Base(path))
	}
	if !slices.Equal(names, []string{"day.png", "packaged.png", "shared.png"}) {
		t.Errorf("wallpapers = %v", names)
	}

	damaged := themes["damaged"]
	if damaged.Problem == nil || damaged.Problem.Code != ErrDamaged || damaged.Problem.Line != 2 || damaged.Colors != nil || damaged.CanApply {
		t.Errorf("damaged = %+v problem %+v", damaged, damaged.Problem)
	}
	plain := themes["plain"]
	if plain.HasThemeToml || plain.Modes != nil || plain.Problem != nil || plain.Background != "#333333" || !plain.CanApply {
		t.Errorf("plain = %+v", plain)
	}
	// Ownership stays with the marker, with or without a theme.toml beside it.
	if !themes["owned"].IsAetherGenerated || themes["damaged"].IsAetherGenerated {
		t.Errorf("ownership: owned %v, damaged %v", themes["owned"].IsAetherGenerated, themes["damaged"].IsAetherGenerated)
	}
}

func TestLoadAllThemesWithoutThemeTomlSupport(t *testing.T) {
	user, _ := scanEnv(t, false)
	writeThemeName(t, filepath.Join(user, "only", "theme.toml"), scanThemeToml)
	writeThemeName(t, filepath.Join(user, "both", "theme.toml"), scanThemeToml)
	writeThemeName(t, filepath.Join(user, "both", "colors.toml"), "background = \"#333333\"\nforeground = \"#cccccc\"\n")

	themes := scanByName(t)

	only := themes["only"]
	if only.Background != "#fafafa" || only.CanApply || only.ApplyBlockedReason != ApplyBlockedNeedsNewer || len(only.Modes) != 2 {
		t.Errorf("only = %+v", only)
	}
	both := themes["both"]
	if !both.HasThemeToml || both.Background != "#333333" || !both.CanApply || both.Modes != nil {
		t.Errorf("both = %+v", both)
	}
}

func TestClonedThemeGivesNoLinkedFiles(t *testing.T) {
	user, _ := scanEnv(t, true)
	outside := filepath.Join(t.TempDir(), "private.png")
	writeThemeName(t, outside, "secret")
	clone := filepath.Join(user, "clone")
	writeThemeName(t, filepath.Join(clone, ".git", "HEAD"), "ref")
	writeThemeName(t, filepath.Join(clone, "backgrounds", "own.png"), "x")
	writeThemeName(t, filepath.Join(clone, "backgrounds", ".hidden.png"), "x")
	if err := os.Symlink(outside, filepath.Join(clone, "backgrounds", "linked.png")); err != nil {
		t.Fatal(err)
	}
	// Omarchy does not copy a linked theme.toml from a clone.
	target := filepath.Join(t.TempDir(), "theme.toml")
	writeThemeName(t, target, scanThemeToml)
	if err := os.Symlink(target, filepath.Join(clone, "theme.toml")); err != nil {
		t.Fatal(err)
	}

	if got := scanByName(t)["clone"]; got.HasThemeToml {
		t.Errorf("linked theme.toml was read: %+v", got)
	}
	got := ModeWallpapers("clone", []string{clone}, ModeDark)
	if len(got) != 1 || got[0].Path != filepath.Join(clone, "backgrounds", "own.png") {
		t.Errorf("wallpapers = %+v", got)
	}
}
