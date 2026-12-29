package theme

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aether/internal/omarchy"
)

var kittyPick = map[string]map[string]string{"kitty": {"red": "#ff0000"}}

func planFor(t *testing.T, state *ThemeState, settings Settings, name string, export bool) OutputPlan {
	t.Helper()
	plan, err := PlanThemeOutput(state, settings, name, export)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// Clearing the window settings of a theme of Aether's own makes the picks work:
// none is named as ignored, and the write uses them.
func TestClearedWindowSettingsIgnoreNoPick(t *testing.T) {
	supportsThemeToml(t)
	state := NewThemeState()
	state.Look = &omarchy.LookSettings{Both: map[string]omarchy.LookValue{omarchy.LookRounding: {Value: 4, State: omarchy.LookOK}}}
	target := saveTo(t, state, "mine")

	state = loadState(t, "mine")
	state.AppOverrides = kittyPick
	if plan := planFor(t, state, Settings{}, "mine", false); !slices.Equal(plan.IgnoredPicks, []string{"kitty"}) || !plan.LookOnly {
		t.Fatalf("with settings: %+v", plan)
	}
	state.Look = &omarchy.LookSettings{}
	plan := planFor(t, state, Settings{}, "mine", false)
	if plan.Format != FormatColorsToml || plan.Reason != ReasonAppPicks || len(plan.IgnoredPicks) != 0 || plan.LookOnly {
		t.Fatalf("cleared: %+v", plan)
	}
	saveTo(t, state, "mine")
	assertMissing(t, filepath.Join(target, "theme.toml"))
	if _, err := os.Stat(filepath.Join(target, "kitty.conf")); err != nil {
		t.Error(err)
	}
}

func TestExportNamesIgnoredPicks(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "hand", map[string]string{"theme.toml": handTheme})
	state := loadState(t, "hand")
	state.AppOverrides = kittyPick
	if plan := planFor(t, state, DefaultApplySettings(), "copy", true); plan.Format != FormatThemeToml || !slices.Equal(plan.IgnoredPicks, []string{"kitty"}) {
		t.Errorf("export of a theme.toml theme: %+v", plan)
	}
	out := filepath.Join(t.TempDir(), "out")
	if _, err := testWriter().ExportOmarchyTheme(state, DefaultApplySettings(), out); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(out, "theme.toml")); got != handTheme {
		t.Errorf("export changed theme.toml:\n%s", got)
	}

	plain := NewThemeState()
	plain.AppOverrides = kittyPick
	if plan := planFor(t, plain, DefaultApplySettings(), "copy", true); plan.Format != FormatColorsToml || len(plan.IgnoredPicks) != 0 {
		t.Errorf("export that keeps the picks: %+v", plan)
	}
}

// The load takes [neovim] out of a cloned theme, so the plan of a save or export
// has to name it from what the load found (C8, C12).
func TestPlanNamesSectionsTheLoadLeftOut(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "cloned", map[string]string{
		"theme.toml": handTheme + "\n[vscode]\ntheme = \"Night\"\nextension = \"a.b\"\n",
		".git/HEAD":  "ref: refs/heads/main\n",
	})
	state := loadState(t, "cloned")
	for _, export := range []bool{false, true} {
		plan := planFor(t, state, Settings{}, "copy", export)
		if !slices.Contains(plan.LeftOut, "[neovim]") || !slices.Contains(plan.LeftOut, "[vscode]") {
			t.Errorf("export %v: left out %v", export, plan.LeftOut)
		}
	}
}

// A new colorscheme replaces the [neovim] of the open theme (C21). Without a
// change it stays, whatever the setting is.
func TestNeovimChoiceOnAThemeWithNeovim(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "hand", map[string]string{"theme.toml": handTheme})
	preset := "return {\n\t{ \"rebelot/kanagawa.nvim\", priority = 1000, opts = {} },\n\t{ \"LazyVim/LazyVim\", opts = { colorscheme = \"kanagawa\" } },\n}\n"
	if !omarchy.NeovimPresetFits(preset) {
		t.Fatal("the preset does not fit theme.toml")
	}
	settings := Settings{SelectedNeovimConfig: preset}

	state := loadState(t, "hand")
	// A save, not an export: exports never take the choice along.
	save := func(settings Settings, name string) string {
		target := filepath.Join(omarchy.UserThemesDir(), name)
		if _, err := testWriter().generateOmarchyTheme(state, settings, target, "", false); err != nil {
			t.Fatal(err)
		}
		return readTestFile(t, filepath.Join(target, "theme.toml"))
	}
	if text := save(settings, "kept"); text != handTheme {
		t.Errorf("an unchanged choice changed theme.toml:\n%s", text)
	}
	state.Source.NeovimChanged = true
	text := save(settings, "changed")
	if !strings.Contains(text, `plugin = "rebelot/kanagawa.nvim"`) || strings.Contains(text, "tokyonight") {
		t.Errorf("changed choice:\n%s", text)
	}
	if text = save(Settings{}, "removed"); strings.Contains(text, "[neovim]") {
		t.Errorf("removed choice:\n%s", text)
	}
}

// Editing a color of one mode leaves the other mode's tables alone, also where
// the shared palette feeds both. A color that Omarchy works out from the edited
// one, such as bright_red from red, is pinned so that the desktop shows what
// the editor shows. That key is added to the edited mode only: in [colors] it
// would change the other mode, which would then need the key too.
func TestEditingOneModeLeavesTheOtherAlone(t *testing.T) {
	const hues = "red = \"#f7768e\"\ngreen = \"#9ece6a\"\nyellow = \"#e0af68\"\nblue = \"#7aa2f7\"\nmagenta = \"#bb9af7\"\ncyan = \"#7dcfff\"\n"
	const light = "\n[light.colors]\nbackground = \"#eff1f5\"\nforeground = \"#4c4f69\"\n"
	const source = "[theme]\nmode = \"dark\"\n\n[colors]\nbackground = \"#1a1b26\"\nforeground = \"#a9b1d6\"\naccent = \"#7aa2f7\"\n" + hues + light
	supportsThemeToml(t)
	makeTheme(t, "shared", map[string]string{"theme.toml": source})
	before, err := omarchy.ParseThemeFile(source, "")
	if err != nil {
		t.Fatal(err)
	}
	state := loadState(t, "shared")
	palette := state.Palette
	palette[1] = "#cc0000"
	state.SetPalette(palette)
	text := readTestFile(t, filepath.Join(saveTo(t, state, "edited"), "theme.toml"))

	if !strings.Contains(text, "accent = \"#7aa2f7\"\n"+hues+light) {
		t.Errorf("the shared or light table changed:\n%s", text)
	}
	after, err := omarchy.ParseThemeFile(text, "")
	if err != nil {
		t.Fatal(err)
	}
	if after.Palettes["light"].Colors != before.Palettes["light"].Colors {
		t.Errorf("light palette %v, was %v", after.Palettes["light"].Colors, before.Palettes["light"].Colors)
	}
	if got := after.Palettes["dark"].Colors; got != state.Palette {
		t.Errorf("dark palette %v, the editor shows %v", got, state.Palette)
	}
}

// A theme of the user's folder over one of Omarchy's loads as Omarchy merges
// them (C1), and a save under the same name keeps the files of both.
func TestUserOverlayOnASystemTheme(t *testing.T) {
	home := supportsThemeToml(t)
	stock := filepath.Join(home, "omarchy", "themes", "tokyo")
	writeWriterTestFile(t, filepath.Join(stock, "theme.toml"), handTheme)
	writeWriterTestFile(t, filepath.Join(stock, "icons.theme"), "Yaru\n")
	user := makeTheme(t, "tokyo", map[string]string{
		"colors.toml":          "background = \"#000000\"\nforeground = \"#ffffff\"\n",
		"cursors.theme":        "Mine\n",
		"backgrounds/mine.png": picture("picture"),
	})

	doc, err := LoadThemeDocument("tokyo")
	if err != nil {
		t.Fatal(err)
	}
	dark := doc.Palettes["dark"]
	if dark.Palette[0] != "#1a1b26" || len(dark.Wallpapers) == 0 || dark.Wallpapers[0].Path != filepath.Join(user, "backgrounds", "mine.png") {
		t.Errorf("dark = %v %v", dark.Palette[0], dark.Wallpapers)
	}
	themes, err := omarchy.LoadAllThemes()
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range themes {
		if theme.Name == "tokyo" && theme.Colors[0] != "#1a1b26" {
			t.Errorf("the card shows %v", theme.Colors[0])
		}
	}

	// The folder has no marker, so Aether does not replace it.
	if plan := planFor(t, editorState(t, doc), Settings{}, "tokyo", false); plan.Folder != FolderUnmanaged {
		t.Errorf("folder = %q", plan.Folder)
	}
	target := saveTo(t, editorState(t, doc), "tokyo-copy")
	for file, want := range map[string]string{"theme.toml": handTheme, "icons.theme": "Yaru\n", "cursors.theme": "Mine\n"} {
		if got := readTestFile(t, filepath.Join(target, file)); got != want {
			t.Errorf("%s = %q", file, got)
		}
	}
}

// The colors.toml beside a theme.toml has the colors of the edited mode, those
// of a custom colors.v4.toml included (C17).
func TestCustomColorsTemplate(t *testing.T) {
	home := supportsThemeToml(t)
	writeWriterTestFile(t, filepath.Join(home, ".config", "aether", "custom", "colors.v4.toml"),
		"mode = \"{mode}\"\nbackground = \"{background}\"\nforeground = \"{foreground}\"\naccent = \"#123456\"\nred = \"{green}\"\n")
	for _, two := range []bool{false, true} {
		state := NewThemeState()
		state.Look = &omarchy.LookSettings{Both: map[string]omarchy.LookValue{omarchy.LookRounding: {Value: 4, State: omarchy.LookOK}}}
		if two {
			other := state.Palette
			state.OtherMode = &ModeState{LightMode: true, Palette: other[:]}
		}
		target := saveTo(t, state, map[bool]string{false: "one", true: "two"}[two])
		parsed, err := omarchy.ParseThemeFile(readTestFile(t, filepath.Join(target, "theme.toml")), "")
		if err != nil {
			t.Fatal(err)
		}
		colors := omarchy.PaletteFromColorsToml(readTestFile(t, filepath.Join(target, "colors.toml")))
		shown := parsed.Palettes[parsed.Mode]
		if colors.Colors != shown.Colors || colors.Extended["accent"] != "#123456" || shown.Extended["accent"] != "#123456" {
			t.Errorf("two=%v: colors.toml %v, theme.toml %v", two, colors.Colors, shown.Colors)
		}
		for mode, palette := range parsed.Palettes {
			if palette.Extended["accent"] != "#123456" || palette.Colors[1] != state.Palette[2] {
				t.Errorf("two=%v: %s lost the custom template: %v", two, mode, palette.Colors)
			}
		}
	}
}
