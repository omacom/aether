package cli

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/blueprint"
	"aether/internal/omarchy"
	"aether/internal/pending"
	"aether/internal/theme"
)

func fakePlan(t *testing.T, plan func(state *theme.ThemeState, name string, export bool) (theme.OutputPlan, error)) {
	t.Helper()
	original := planThemeOutput
	planThemeOutput = func(state *theme.ThemeState, _ theme.Settings, name string, export bool) (theme.OutputPlan, error) {
		return plan(state, name, export)
	}
	t.Cleanup(func() { planThemeOutput = original })
}

func TestPrintPlanNotices(t *testing.T) {
	var plan theme.OutputPlan
	var planErr error
	fakePlan(t, func(*theme.ThemeState, string, bool) (theme.OutputPlan, error) { return plan, planErr })
	print := func(state *theme.ThemeState, gone ...string) string {
		return captureStderr(t, func() { printPlanNotices(state, theme.Settings{}, "aether", false, gone...) })
	}

	// A theme without a theme.toml says nothing, also when the plan fails.
	plan = theme.OutputPlan{Format: theme.FormatColorsToml, Reason: theme.ReasonUnsupported}
	if got := print(&theme.ThemeState{}); got != "" {
		t.Errorf("plain theme: %q", got)
	}
	planErr = errors.New("boom")
	if got := print(&theme.ThemeState{}); got != "" {
		t.Errorf("plain theme with a failed plan: %q", got)
	}
	state := &theme.ThemeState{Source: &theme.ThemeSource{LeftOut: []string{"neovim"}}}
	if got := print(state); !strings.Contains(got, "could not check") || !strings.Contains(got, "neovim") {
		t.Errorf("failed plan: %q", got)
	}

	planErr = nil
	plan = theme.OutputPlan{
		IgnoredPicks: []string{"kitty", "btop"}, LookOnly: true, LookLeftOut: []string{"hyprland.gaps_in"},
		LeftOut: []string{"neovim", "bad\x1b[2J"}, Missing: []string{"a.png"}, NeedsNewer: true,
		Folder: theme.FolderReplacesSettings,
	}
	got := print(state, "a.png", "b.png")
	for _, want := range []string{
		"ignore these app colors: kitty, btop.", "Only the window settings", "left out: hyprland.gaps_in.",
		`A copy leaves out: neovim, "bad\x1b[2J".`, "These files are gone: a.png, b.png.",
		"need a newer Omarchy", "will be replaced",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("notices lack %q in %q", want, got)
		}
	}
}

func TestApplyBlueprintPlansWithThemeDataBeforeWriting(t *testing.T) {
	home, bin := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", t.TempDir())
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "omarchy"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	err := blueprint.NewService().Save("two", blueprint.Blueprint{
		Palette:   blueprint.PaletteData{Colors: colors, AdditionalImages: []string{"/gone/extra.png"}},
		Source:    &theme.ThemeSource{Toml: "[colors]\nbackground = \"#202020\"\nforeground = \"#eeeeee\"\n"},
		OtherMode: &theme.ModeState{LightMode: true, Palette: colors, WallpaperPath: "/gone/light.png"},
		Look:      &omarchy.LookSettings{},
	})
	if err != nil {
		t.Fatal(err)
	}
	themeDir := filepath.Join(home, ".config", "omarchy", "themes", "aether")
	planned := false
	fakePlan(t, func(state *theme.ThemeState, name string, export bool) (theme.OutputPlan, error) {
		planned = true
		if _, err := os.Stat(themeDir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the theme was written before the plan: %v", err)
		}
		if state.Source == nil || state.OtherMode == nil || state.Look == nil || name != "aether" || export {
			t.Errorf("planned %q export=%v with %+v", name, export, state)
		}
		if len(state.AdditionalImages) != 0 || state.OtherMode.WallpaperPath != "" {
			t.Errorf("gone pictures are still applied: %v %q", state.AdditionalImages, state.OtherMode.WallpaperPath)
		}
		return theme.OutputPlan{}, nil
	})

	var stderr string
	captureStdout(t, func() {
		stderr = captureStderr(t, func() { runApplyBlueprint([]string{"two"}, embed.FS{}) })
	})
	if !planned || !strings.Contains(stderr, "/gone/extra.png, /gone/light.png") {
		t.Errorf("planned=%v stderr=%q", planned, stderr)
	}
}

func TestCurrentThemeUsesFallbacksForThemeToml(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := omarchy.CurrentThemeColorsPath()
	writeCurrentColors(t, path, "#111111")
	content := "background = \"#111111\"\nforeground = \"#dddddd\"\nred = \"#800000\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	brightRed := func() string {
		out := captureStdout(t, func() { runCurrentTheme(nil) })
		_, line, _ := strings.Cut(out, "bright_red")
		line, _, _ = strings.Cut(line, "\n")
		return strings.TrimSpace(line)
	}
	if got := brightRed(); got != "#800000" {
		t.Errorf("colors.toml theme: bright_red = %q", got)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "theme.toml"), []byte("[colors]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Omarchy's apps get a mixed shade.
	if got := brightRed(); got != "#993333" {
		t.Errorf("theme.toml theme: bright_red = %q", got)
	}
}

func TestBuildURLImportStatePicksThePaletteOfMode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	colors := func(c string) string { return `["` + strings.Repeat(c+`","`, 15) + c + `"]` }
	path := filepath.Join(t.TempDir(), "theme.json")
	data := `{"palette":{"colors":` + colors("#101010") + `},"otherMode":{"lightMode":true,"palette":` +
		colors("#fafafa") + `,"wallpaperPath":"/etc/private.png","additionalImages":["/etc/other.png"]}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	for mode, want := range map[string]string{"": "#101010", "light": "#fafafa"} {
		var state *theme.ThemeState
		var err error
		captureStderr(t, func() { state, err = buildURLImportState(&pending.Import{ExternalTheme: path, Mode: mode}) })
		if err != nil {
			t.Fatal(err)
		}
		if state.Palette[0] != want || state.LightMode != (mode == "light") || state.OtherMode.Palette[0] == want {
			t.Errorf("mode %q: %v light=%v other=%v", mode, state.Palette[0], state.LightMode, state.OtherMode.Palette[0])
		}
		// A link must not pick local files.
		if state.WallpaperPath != "" || state.OtherMode.WallpaperPath != "" || state.OtherMode.AdditionalImages != nil {
			t.Errorf("mode %q took local files: %q %+v", mode, state.WallpaperPath, state.OtherMode)
		}
	}
}
