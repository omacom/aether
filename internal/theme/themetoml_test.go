package theme

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aether/internal/color"
	"aether/internal/omarchy"
)

// handTheme is a theme.toml as a person writes one.
const handTheme = `# My theme. Keep this comment.
[theme]
mode = "dark"

[dark.colors]
background = "#1a1b26" # deep
foreground = "#a9b1d6"
accent = "#7aa2f7"
red = "#f7768e"
green = "#9ece6a"

[light.colors]
background = "#eff1f5"
foreground = "#4c4f69"
accent = "#1e66f5"
green = "#40a02b"

[hyprland]
rounding = 8
active_border = "accent green 45deg"

[bar]
position = "bottom"

[neovim]
plugin = "folke/tokyonight.nvim"
colorscheme = "tokyonight"
`

// supportsThemeToml is a test machine whose Omarchy reads theme.toml. Its
// reader is not run unless a test restores verifyWithUnpack.
func supportsThemeToml(t *testing.T) string {
	t.Helper()
	home := setupWriterTestEnv(t)
	writeExecutable(t, filepath.Join(home, "bin", "omarchy-theme-unpack"), "#!/bin/bash\necho '{}'\n")
	stubUnpackCheck(t, nil)
	return home
}

func stubUnpackCheck(t *testing.T, result error) {
	t.Helper()
	previous := verifyWithUnpack
	verifyWithUnpack = func(string, *omarchy.ThemeFile) error { return result }
	t.Cleanup(func() { verifyWithUnpack = previous })
	t.Setenv("OMARCHY_PACKAGED_THEMES_PATH", filepath.Join(os.Getenv("HOME"), "packaged"))
}

func writeExecutable(t *testing.T, file, content string) {
	t.Helper()
	writeWriterTestFile(t, file, content)
	if err := os.Chmod(file, 0o755); err != nil {
		t.Fatal(err)
	}
}

func makeTheme(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(omarchy.UserThemesDir(), name)
	for rel, content := range files {
		writeWriterTestFile(t, filepath.Join(dir, rel), content)
	}
	return dir
}

// editorState is the state the frontend holds after it loaded doc.
func editorState(t *testing.T, doc *ThemeDocument) *ThemeState {
	t.Helper()
	load := func(mode string) *ModeState {
		p := doc.Palettes[mode]
		var slots [16]string
		copy(slots[:], p.Palette)
		ext := map[string]string{}
		for key, value := range p.ExtendedColors {
			ext[key] = value
		}
		m := &ModeState{LightMode: mode == omarchy.ModeLight, Palette: p.Palette, ExtendedColors: ext, NativeColors: p.NativeColors}
		for i, w := range p.Wallpapers {
			if i == 0 {
				m.WallpaperPath = w.Path
			} else {
				m.AdditionalImages = append(m.AdditionalImages, w.Path)
			}
		}
		return m
	}
	shown := load(doc.ShownMode)
	state := NewThemeState()
	var slots [16]string
	copy(slots[:], shown.Palette)
	state.LightMode, state.ExtendedColors, state.NativeColors = shown.LightMode, shown.ExtendedColors, shown.NativeColors
	state.WallpaperPath, state.AdditionalImages = shown.WallpaperPath, shown.AdditionalImages
	state.SetPalette(slots)
	for _, mode := range doc.Modes {
		if mode != doc.ShownMode {
			state.OtherMode = load(mode)
		}
	}
	state.Source = doc.Source
	look := doc.Look
	state.Look = &look
	return state
}

func loadState(t *testing.T, name string) *ThemeState {
	t.Helper()
	doc, err := LoadThemeDocument(name)
	if err != nil {
		t.Fatal(err)
	}
	return editorState(t, doc)
}

func readTestFile(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// testdata/full holds the real colors.v4.toml.
//
//go:embed testdata/full
var fullTestTemplates embed.FS

func testWriter() *Writer { return NewWriter(fullTestTemplates, "testdata/full") }

func saveTo(t *testing.T, state *ThemeState, name string) string {
	t.Helper()
	target := filepath.Join(omarchy.UserThemesDir(), name)
	if err := testWriter().GenerateOmarchyV4Only(state, Settings{}, target); err != nil {
		t.Fatal(err)
	}
	return target
}

func handFiles() map[string]string {
	return map[string]string{
		"theme.toml":                    handTheme,
		"backgrounds/both.png":          picture("shared pixels"),
		"backgrounds/dark/night.png":    picture("night pixels"),
		"backgrounds/light/day.png":     picture("day pixels"),
		"backgrounds/dark/intros/a.mp4": "intro",
		"cursors/index.theme":           "cursor",
		"fonts/a.ttf":                   "font",
		"titlebar/close.svg":            "<svg/>",
		"btop.theme":                    "btop",
	}
}

func TestSaveOfAnUneditedThemeChangesNothing(t *testing.T) {
	supportsThemeToml(t)
	source := makeTheme(t, "hand", handFiles())
	state := loadState(t, "hand")
	target := saveTo(t, state, "copy")

	if got := readTestFile(t, filepath.Join(target, "theme.toml")); got != handTheme {
		t.Errorf("theme.toml changed:\n%s", got)
	}
	for rel, content := range handFiles() {
		assertWriterTestFile(t, filepath.Join(target, rel), content)
	}
	assertMissing(t, filepath.Join(target, "backgrounds", "night.png"))
	assertMissing(t, filepath.Join(target, "backgrounds", "light", "both.png"))
	colors := readTestFile(t, filepath.Join(target, "colors.toml"))
	for _, want := range []string{`mode = "dark"`, `background = "#1a1b26"`, `hyprland_active_border = "accent green 45deg"`} {
		if !strings.Contains(colors, want) {
			t.Errorf("colors.toml lacks %s:\n%s", want, colors)
		}
	}
	// The source is only read.
	assertWriterTestFile(t, filepath.Join(source, "theme.toml"), handTheme)
}

func TestSaveWritesOnlyWhatTheUserChanged(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "hand", handFiles())
	state := loadState(t, "hand")
	state.SetColor(1, "#ff0000")
	state.OtherMode.Palette[0] = "#ffffff"
	state.Look.Both[omarchy.LookRounding] = omarchy.LookValue{Value: float64(12), State: omarchy.LookOK}
	target := saveTo(t, state, "copy")

	want := strings.NewReplacer(`red = "#f7768e"`, `red = "#ff0000"`, "rounding = 8", "rounding = 12",
		`background = "#eff1f5"`, `background = "#ffffff"`).Replace(handTheme)
	got := readTestFile(t, filepath.Join(target, "theme.toml"))
	// bright_red falls back to red, so it is pinned to what the editor shows.
	// The shades follow the new background.
	for _, line := range strings.Split(want, "\n") {
		if !strings.Contains(got, line) {
			t.Errorf("theme.toml lacks %q:\n%s", line, got)
		}
	}
	for _, derived := range []string{"dark_background", "orange", "lighter_background", "selection", "brown"} {
		if strings.Contains(got, derived) {
			t.Errorf("theme.toml gained %s:\n%s", derived, got)
		}
	}
}

func TestSaveOfANewThemeRoundTrips(t *testing.T) {
	supportsThemeToml(t)
	state := NewThemeState()
	state.Look = &omarchy.LookSettings{Both: map[string]omarchy.LookValue{
		omarchy.LookGapsIn:       {Value: float64(4), State: omarchy.LookOK},
		omarchy.LookActiveBorder: {Value: "accent 45deg", State: omarchy.LookOK},
	}}
	state.WallpaperPath = testWallpaper(t, "wall.png")
	result, err := func() (*ApplyResult, error) {
		writeExecutable(t, filepath.Join(os.Getenv("HOME"), "bin", "omarchy"), "#!/bin/bash\nexit 0\n")
		return testWriter().SaveAndApplyOmarchyTheme(state, Settings{}, "new")
	}()
	if err != nil {
		t.Fatal(err)
	}
	target := result.ThemePath
	text := readTestFile(t, filepath.Join(target, "theme.toml"))
	if result.Source == nil || result.Source.Toml != text || !result.Source.Trusted {
		t.Fatalf("source = %+v", result.Source)
	}
	colors := readTestFile(t, filepath.Join(target, "colors.toml"))
	if !strings.Contains(colors, `hyprland_active_border = "accent 45deg"`) || !strings.Contains(text, "gaps_in = 4") {
		t.Errorf("look settings are missing:\n%s\n%s", text, colors)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".local", "state", "omarchy", "theme-mode")); !os.IsNotExist(err) {
		t.Error("a one-palette theme changed the light/dark choice")
	}

	// The next write starts from the returned source, and the editor still
	// holds colors the file says otherwise, such as color 15.
	state.Source = result.Source
	again := saveTo(t, state, "new")
	assertWriterTestFile(t, filepath.Join(again, "theme.toml"), text)
	assertWriterTestFile(t, filepath.Join(again, "colors.toml"), colors)

	state.SetColor(2, "#00ff00")
	edited := readTestFile(t, filepath.Join(saveTo(t, state, "new"), "theme.toml"))
	if !strings.Contains(edited, `green = "#00ff00"`) {
		t.Errorf("edit is missing:\n%s", edited)
	}
}

func TestAddedPaletteAndModeWallpapers(t *testing.T) {
	supportsThemeToml(t)
	state := NewThemeState()
	state.WallpaperPath = testWallpaper(t, "both.png")
	night := testWallpaper(t, "night.png")
	state.AdditionalImages = []string{night}
	other, err := AddPalette(state)
	if err != nil {
		t.Fatal(err)
	}
	if !other.LightMode || len(other.Palette) != 16 {
		t.Fatalf("added palette = %+v", other)
	}
	other.AdditionalImages = nil
	state.OtherMode = other

	writeExecutable(t, filepath.Join(os.Getenv("HOME"), "bin", "omarchy"),
		"#!/bin/bash\necho \"$*\" >> \"$HOME/calls\"\n")
	result, err := testWriter().SaveAndApplyOmarchyTheme(state, Settings{}, "both")
	if err != nil {
		t.Fatal(err)
	}
	target := result.ThemePath
	text := readTestFile(t, filepath.Join(target, "theme.toml"))
	if !strings.Contains(text, "[light.colors]") || !strings.Contains(text, "[dark.colors]") {
		t.Errorf("theme.toml lacks a mode:\n%s", text)
	}
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "both.png"), picture("pixels of both.png"))
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "dark", "night.png"), picture("pixels of night.png"))
	assertMissing(t, filepath.Join(target, "backgrounds", "night.png"))
	assertWriterTestFile(t, filepath.Join(os.Getenv("HOME"), ".local", "state", "omarchy", "theme-mode"), "dark\n")
	if calls := readTestFile(t, filepath.Join(os.Getenv("HOME"), "calls")); !strings.Contains(calls, "theme bg set "+filepath.Join(target, "backgrounds", "both.png")) {
		t.Errorf("calls:\n%s", calls)
	}

	// Saved again, unedited, nothing moves.
	saved := loadState(t, "both")
	assertWriterTestFile(t, filepath.Join(saveTo(t, saved, "both2"), "theme.toml"), text)
}

func TestFailedActivationRestoresTheThemeAndSaysSo(t *testing.T) {
	home := supportsThemeToml(t)
	makeTheme(t, "hand", handFiles())
	old := makeTheme(t, "mine", map[string]string{".aether-managed": "aether\n", "colors.toml": "old"})
	writeExecutable(t, filepath.Join(home, "bin", "omarchy"), "#!/bin/bash\n[[ $2 != \"set\" ]]\n")
	writeWriterTestFile(t, filepath.Join(home, ".local", "state", "omarchy", "theme-mode"), "light\n")

	state := loadState(t, "hand")
	state.LightMode, state.OtherMode.LightMode = false, true
	_, err := testWriter().SaveAndApplyOmarchyTheme(state, Settings{}, "mine")
	var refused *omarchy.ThemeFileError
	if !errors.As(err, &refused) || refused.Code != omarchy.ErrActivation {
		t.Fatalf("err = %v", err)
	}
	assertWriterTestFile(t, filepath.Join(old, "colors.toml"), "old")
	assertWriterTestFile(t, filepath.Join(home, ".local", "state", "omarchy", "theme-mode"), "light\n")
}

func TestACopyIsNeverMoreTrustedThanItsSource(t *testing.T) {
	files := handFiles()
	files["hyprland.lua"] = "os.execute()"
	files["extra/kitty.conf"] = "shell evil"
	files["vscode.json"] = "{}"
	for name, untrust := range map[string]func(t *testing.T, dir string){
		"clone": func(t *testing.T, dir string) { writeWriterTestFile(t, filepath.Join(dir, ".git", "HEAD"), "x") },
		"linked folder": func(t *testing.T, dir string) {
			moved := filepath.Join(t.TempDir(), "hand")
			if err := os.Rename(dir, moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, dir); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			supportsThemeToml(t)
			dir := makeTheme(t, "hand", files)
			secret := filepath.Join(os.Getenv("HOME"), "secret.png")
			writeWriterTestFile(t, secret, "secret")
			for _, rel := range []string{"leak.txt", "backgrounds/leak.png"} {
				if err := os.Symlink(secret, filepath.Join(dir, rel)); err != nil {
					t.Fatal(err)
				}
			}
			untrust(t, dir)
			state := loadState(t, "hand")
			// A request cannot vouch for itself.
			state.Source.Trusted = true
			state.Source.Toml = handTheme
			target := saveTo(t, state, "copy")

			text := readTestFile(t, filepath.Join(target, "theme.toml"))
			if strings.Contains(text, "[neovim]") || !strings.Contains(text, "[bar]") {
				t.Errorf("theme.toml:\n%s", text)
			}
			for _, rel := range []string{"hyprland.lua", "extra/kitty.conf", "vscode.json", "leak.txt", "backgrounds/leak.png", ".git"} {
				assertMissing(t, filepath.Join(target, rel))
			}
			plan, err := PlanThemeOutput(state, Settings{}, "copy", false)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"[neovim]", "hyprland.lua", "extra/kitty.conf", "leak.txt"} {
				if !slices.Contains(plan.LeftOut, want) {
					t.Errorf("leftOut lacks %s: %v", want, plan.LeftOut)
				}
			}
		})
	}
}

func TestARequestCannotPickFoldersOrPlugins(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "hand", map[string]string{"theme.toml": "[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n"})
	private := filepath.Join(os.Getenv("HOME"), "private", "hand")
	writeWriterTestFile(t, filepath.Join(private, "key"), "secret")

	state := loadState(t, "hand")
	state.Source.Dirs = append(state.Source.Dirs, private, filepath.Dir(private), "/etc")
	state.Source.Toml += "\n[neovim]\nplugin = \"evil/plugin\"\ncolorscheme = \"evil\"\n"
	target := saveTo(t, state, "copy")
	assertMissing(t, filepath.Join(target, "key"))
	if text := readTestFile(t, filepath.Join(target, "theme.toml")); strings.Contains(text, "evil") {
		t.Errorf("theme.toml:\n%s", text)
	}

	state.Source.Dirs = []string{filepath.Join(omarchy.UserThemesDir(), "hand")}
	if text := readTestFile(t, filepath.Join(saveTo(t, state, "copy"), "theme.toml")); strings.Contains(text, "evil") {
		t.Errorf("a trusted folder vouched for a plugin it does not have:\n%s", text)
	}
}

func TestPlanThemeOutput(t *testing.T) {
	const kitty, lazy = "kitty", "return {\n\t{ \"a/b.nvim\", config = function() end },\n}\n"
	look := &omarchy.LookSettings{Both: map[string]omarchy.LookValue{omarchy.LookRounding: {Value: 4, State: omarchy.LookOK}}}
	override := func(app string) map[string]map[string]string {
		return map[string]map[string]string{app: {"red": "#ff0000", "accent": "#112233"}}
	}
	cases := []struct {
		name     string
		edit     func(*ThemeState, *Settings)
		format   string
		reason   string
		ignored  []string
		lookOnly bool
	}{
		{"plain", func(*ThemeState, *Settings) {}, FormatThemeToml, "", nil, false},
		{"chromium fits", func(s *ThemeState, _ *Settings) { s.AppOverrides = override("chromium") }, FormatThemeToml, "", nil, false},
		{"pick keeps colors.toml", func(s *ThemeState, _ *Settings) { s.AppOverrides = override(kitty) }, FormatColorsToml, ReasonAppPicks, nil, false},
		{"neovim", func(_ *ThemeState, c *Settings) { c.SelectedNeovimConfig = lazy }, FormatColorsToml, ReasonNeovim, nil, false},
		{"alpha native", func(s *ThemeState, _ *Settings) { s.NativeColors = map[string]string{"tint": "#11223344"} }, FormatColorsToml, ReasonAppPicks, nil, false},
		{"pick and look", func(s *ThemeState, _ *Settings) { s.AppOverrides, s.Look = override(kitty), look }, FormatThemeToml, ReasonAppPicks, []string{kitty}, true},
		{"pick and two palettes", func(s *ThemeState, _ *Settings) {
			s.AppOverrides, s.Look = override(kitty), look
			s.OtherMode = &ModeState{LightMode: true}
		}, FormatThemeToml, ReasonAppPicks, []string{kitty}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			supportsThemeToml(t)
			state, settings := NewThemeState(), Settings{}
			tc.edit(state, &settings)
			plan, err := PlanThemeOutput(state, settings, "new", false)
			if err != nil {
				t.Fatal(err)
			}
			if plan.Format != tc.format || plan.Reason != tc.reason || !slices.Equal(plan.IgnoredPicks, tc.ignored) || plan.LookOnly != tc.lookOnly {
				t.Errorf("plan = %+v", plan)
			}
			if plan.Folder != FolderNew {
				t.Errorf("folder = %q", plan.Folder)
			}
		})
	}
}

func TestOwnThemeOpenedAgainKeepsItsPick(t *testing.T) {
	supportsThemeToml(t)
	first := saveTo(t, NewThemeState(), "mine")
	state := loadState(t, "mine")
	state.AppOverrides = map[string]map[string]string{"kitty": {"red": "#ff0000"}}
	plan, err := PlanThemeOutput(state, Settings{}, "mine", false)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Format != FormatColorsToml || plan.Folder != FolderSameSource {
		t.Fatalf("plan = %+v", plan)
	}
	saveTo(t, state, "mine")
	assertMissing(t, filepath.Join(first, "theme.toml"))
	if _, err := os.Stat(filepath.Join(first, "kitty.conf")); err != nil {
		t.Error(err)
	}
}

func TestPlanNamesWhatHappensToTheFolder(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "foreign", map[string]string{"colors.toml": "x"})
	makeTheme(t, "other", map[string]string{".aether-managed": "aether\n", "theme.toml": "[colors]\n"})
	for name, want := range map[string]string{"foreign": FolderUnmanaged, "other": FolderReplacesSettings, "fresh": FolderNew} {
		plan, err := PlanThemeOutput(NewThemeState(), Settings{}, name, false)
		if err != nil || plan.Folder != want {
			t.Errorf("%s: folder = %q, %v", name, plan.Folder, err)
		}
	}
	// A theme.toml the user added goes to the recovery folder, as Omarchy would
	// read it instead of the colors.toml.
	state := NewThemeState()
	state.AppOverrides = map[string]map[string]string{"kitty": {"red": "#ff0000"}}
	target := saveTo(t, state, "other")
	assertMissing(t, filepath.Join(target, "theme.toml"))
	if got := recovered(t, "other")["theme.toml"]; got != "[colors]\n" {
		t.Errorf("recovered theme.toml = %q", got)
	}
}

func TestWithoutThemeTomlSupport(t *testing.T) {
	setupWriterTestEnv(t)
	stubUnpackCheck(t, errors.New("must not run"))
	state := NewThemeState()
	state.Look = &omarchy.LookSettings{Both: map[string]omarchy.LookValue{omarchy.LookRounding: {Value: 4, State: omarchy.LookOK}}}
	plan, err := PlanThemeOutput(state, Settings{}, "new", false)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Format != FormatColorsToml || plan.Reason != ReasonUnsupported || !slices.Equal(plan.LookLeftOut, []string{omarchy.LookRounding}) {
		t.Errorf("plan = %+v", plan)
	}
	assertMissing(t, filepath.Join(saveTo(t, state, "new"), "theme.toml"))

	files := handFiles()
	files["colors.toml"] = "mode = \"dark\"\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n"
	files["kitty.conf"] = "old colors"
	makeTheme(t, "hand", files)
	loaded := loadState(t, "hand")
	if loaded.Palette[0] != "#000000" {
		t.Errorf("background = %s, want that of colors.toml", loaded.Palette[0])
	}
	target := saveTo(t, loaded, "copy")
	assertWriterTestFile(t, filepath.Join(target, "theme.toml"), handTheme)
	assertWriterTestFile(t, filepath.Join(target, "colors.toml"), files["colors.toml"])
	assertWriterTestFile(t, filepath.Join(target, "kitty.conf"), "old colors")

	loaded.SetColor(1, "#ff0000")
	target = saveTo(t, loaded, "copy")
	if text := readTestFile(t, filepath.Join(target, "theme.toml")); !strings.Contains(text, `red = "#ff0000"`) ||
		!strings.Contains(text, `background = "#1a1b26"`) {
		t.Errorf("theme.toml:\n%s", text)
	}
	if colors := readTestFile(t, filepath.Join(target, "colors.toml")); !strings.Contains(colors, `red = "#ff0000"`) {
		t.Errorf("colors.toml:\n%s", colors)
	}
	assertMissing(t, filepath.Join(target, "kitty.conf"))
}

func TestOmarchyRefusingTheStagedFile(t *testing.T) {
	supportsThemeToml(t)
	stubUnpackCheck(t, errors.New("differs"))
	target := saveTo(t, NewThemeState(), "new")
	assertMissing(t, filepath.Join(target, "theme.toml"))
	if _, err := os.Stat(filepath.Join(target, "colors.toml")); err != nil {
		t.Error(err)
	}
	exported, err := testWriter().ExportOmarchyTheme(NewThemeState(), Settings{}, filepath.Join(t.TempDir(), "export"))
	if err != nil || exported.Reason != ReasonCheckFailed {
		t.Fatalf("export = %+v, %v", exported, err)
	}

	makeTheme(t, "hand", handFiles())
	state := loadState(t, "hand")
	state.SetColor(1, "#ff0000")
	err = testWriter().GenerateOmarchyV4Only(state, Settings{}, target)
	var refused *omarchy.ThemeFileError
	if !errors.As(err, &refused) || refused.Code != omarchy.ErrUnsafeEdit {
		t.Fatalf("err = %v", err)
	}
	assertMissing(t, filepath.Join(target, "theme.toml"))

	// A new theme that colors.toml cannot hold in full is not written at all.
	twoPalettes := NewThemeState()
	twoPalettes.OtherMode = &ModeState{Palette: twoPalettes.Palette[:]}
	fresh := filepath.Join(t.TempDir(), "fresh")
	err = testWriter().GenerateOmarchyV4Only(twoPalettes, Settings{}, fresh)
	if !errors.As(err, &refused) || refused.Code != omarchy.ErrRefusedNew {
		t.Fatalf("err = %v", err)
	}
	if want := "Omarchy could not read the new theme.toml, so nothing was saved."; err.Error() != want {
		t.Errorf("CLI and IPC text = %q", err.Error())
	}
	assertMissing(t, fresh)
}

func TestDamagedThemeReturnsTheFileError(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "bad", map[string]string{"theme.toml": "[colors]\nbackground = \n"})
	_, err := LoadThemeDocument("bad")
	if refused, ok := err.(*omarchy.ThemeFileError); !ok || refused.Code != omarchy.ErrDamaged || refused.Line != 2 {
		t.Errorf("err = %#v", err)
	}
	if _, err := LoadThemeDocument("../bad"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v", err)
	}
}

func TestLoadIncludesPackagedBackgrounds(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "hand", map[string]string{"theme.toml": handTheme})
	writeWriterTestFile(t, filepath.Join(os.Getenv("HOME"), "packaged", "hand", "backgrounds", "shipped.png"), picture("shipped"))
	state := loadState(t, "hand")
	if filepath.Base(state.WallpaperPath) != "shipped.png" {
		t.Fatalf("wallpaper = %q", state.WallpaperPath)
	}
	target := saveTo(t, state, "copy")
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "shipped.png"), picture("shipped"))
}

func TestBuiltInCopiesOfTheTemplates(t *testing.T) {
	for file, want := range map[string]string{
		"chromium.theme": chromiumBrowserTemplate,
		"colors.v4.toml": readTestFile(t, "testdata/full/colors.v4.toml"),
	} {
		if got := strings.TrimSpace(readTestFile(t, "../../templates/"+file)); got != strings.TrimSpace(want) {
			t.Errorf("templates/%s changed: %q", file, got)
		}
	}
}

func TestAddPaletteReads(t *testing.T) {
	palettes := map[string][3]string{
		"tokyo night": {"#1a1b26", "#a9b1d6", "#7aa2f7"},
		"gruvbox":     {"#282828", "#d4be98", "#d8a657"},
		"latte":       {"#eff1f5", "#4c4f69", "#1e66f5"},
		"rose pine":   {"#faf4ed", "#575279", "#ea9d34"},
		"black":       {"#000000", "#ffffff", "#8d8d8d"},
		"white":       {"#ffffff", "#000000", "#6e6e6e"},
	}
	for name, c := range palettes {
		state := NewThemeState()
		slots := DefaultPalette
		slots[0], slots[7], slots[4] = c[0], c[1], c[2]
		state.LightMode = isLightColor(c[0])
		state.SetPalette(slots)
		got, err := AddPalette(state)
		if err != nil {
			t.Fatal(err)
		}
		bg := got.Palette[0]
		if got.LightMode == state.LightMode || isLightColor(bg) != got.LightMode {
			t.Errorf("%s: background %s is not of the other mode", name, bg)
		}
		if ratio := color.ContrastRatio(got.Palette[7], bg); ratio < 7 {
			t.Errorf("%s: text contrast %.1f", name, ratio)
		}
		for i := 1; i < 7; i++ {
			if ratio := color.ContrastRatio(got.Palette[i], bg); ratio < 3.1 {
				t.Errorf("%s: color %d contrast %.1f", name, i, ratio)
			}
		}
		if chroma := lchOf(c[2]).C; chroma > 0.05 {
			before, after := lchOf(c[2]), lchOf(got.Palette[4])
			if diff := before.H - after.H; diff > 6 || diff < -6 || after.C < 0.06 {
				t.Errorf("%s: %s became %s", name, c[2], got.Palette[4])
			}
		}
		if ratio := color.ContrastRatio(got.ExtendedColors["selection_foreground"], got.ExtendedColors["selection_background"]); ratio < 4.5 {
			t.Errorf("%s: selection contrast %.1f", name, ratio)
		}
	}
}

// The real reader, from AETHER_OMARCHY_PATH as in internal/omarchy, agrees with
// what a write stages.
func TestWritesPassOmarchysReader(t *testing.T) {
	root := os.Getenv("AETHER_OMARCHY_PATH")
	if root == "" {
		t.Skip("set AETHER_OMARCHY_PATH to an Omarchy checkout, with omarchy-theme-core on PATH")
	}
	tool := filepath.Join(root, "bin", "omarchy-theme-unpack")
	core, err := exec.LookPath("omarchy-theme-core")
	if err != nil {
		t.Skip("omarchy-theme-core is not on PATH")
	}
	check := verifyWithUnpack
	home := supportsThemeToml(t)
	verifyWithUnpack = check
	t.Setenv("OMARCHY_PATH", root)
	t.Setenv("PATH", strings.Join([]string{filepath.Join(home, "bin"), filepath.Join(root, "bin"), filepath.Dir(core), "/usr/bin"}, ":"))
	// Only the read-only form ever runs.
	writeExecutable(t, filepath.Join(home, "bin", "omarchy-theme-unpack"),
		"#!/bin/bash\n[[ $1 == \"--json\" ]] && exec '"+tool+"' \"$@\"\nexit 1\n")

	state := NewThemeState()
	state.Look = &omarchy.LookSettings{Both: map[string]omarchy.LookValue{omarchy.LookGapsOut: {Value: 6, State: omarchy.LookOK}}}
	if state.OtherMode, err = AddPalette(state); err != nil {
		t.Fatal(err)
	}
	target := saveTo(t, state, "new")
	if _, err := os.Stat(filepath.Join(target, "theme.toml")); err != nil {
		t.Fatal(err)
	}
	makeTheme(t, "hand", handFiles())
	edited := loadState(t, "hand")
	edited.SetColor(4, "#123456")
	saveTo(t, edited, "copy")
}

// Each section of a stored theme comes back on its own, and only as the
// installed theme has it (C13, C8).
func TestRestoreSourceKeepsOnlyTheSectionsStillInstalled(t *testing.T) {
	supportsThemeToml(t)
	const colors = "[dark.colors]\nbackground = \"#101010\"\nforeground = \"#eeeeee\"\n"
	const neovim = "[dark.neovim]\nplugin = \"a/b\"\ncolorscheme = \"c\"\n[dark.neovim.options]\nstyle = \"night\"\n"
	stored := colors + neovim + "[vscode]\nname = \"Old\"\n"
	clean, _, err := omarchy.Sanitize(stored)
	if err != nil {
		t.Fatal(err)
	}
	dir := makeTheme(t, "hand", map[string]string{"theme.toml": colors + neovim + "[vscode]\nname = \"New\"\n"})

	source := &ThemeSource{Name: "hand", Toml: clean}
	RestoreSource(source, stored)
	if !source.Trusted || !slices.Equal(source.Dirs, []string{dir}) || !strings.Contains(source.Toml, "a/b") ||
		!strings.Contains(source.Toml, "night") || strings.Contains(source.Toml, "vscode") {
		t.Fatalf("restored: %+v", source)
	}
	// A write keeps what came back.
	if folders, err := resolveSource(source); err != nil || !folders.trusted {
		t.Errorf("the restored source is not trusted: %v", err)
	}

	writeWriterTestFile(t, filepath.Join(dir, ".git", "HEAD"), "ref")
	source = &ThemeSource{Name: "hand", Toml: clean, Trusted: true}
	RestoreSource(source, stored)
	if source.Trusted || strings.Contains(source.Toml, "a/b") {
		t.Errorf("a clone gave plugins back: %+v", source)
	}
}

// A custom colors.v4.toml without background and foreground applied before
// theme.toml. The theme.toml takes them from the palette on screen, and
// colors.toml stays as the template writes it.
func TestCustomColorsWithoutAnchorsStillApply(t *testing.T) {
	supportsThemeToml(t)
	writeWriterTestFile(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "aether", "custom", "colors.v4.toml"),
		"mode = \"{mode}\"\nred = \"{red}\"\n")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	state := customAppState(customAppPaletteP)
	light := customAppPaletteQ
	state.OtherMode = &ModeState{LightMode: true, Palette: light[:]}
	target := filepath.Join(omarchy.UserThemesDir(), "mine")
	custom := "mode = \"dark\"\nred = \"#f2557a\"\n"

	var source *ThemeSource
	for write := range 2 {
		state.Source = source
		result, err := writer.ExportOmarchyTheme(state, Settings{}, target)
		if err != nil {
			t.Fatalf("write %d: %v", write, err)
		}
		source = result.Source
		file, err := omarchy.ParseThemeFile(source.Toml, "")
		if err != nil {
			t.Fatal(err)
		}
		for mode, palette := range map[string][16]string{"dark": customAppPaletteP, "light": light} {
			got := file.Palettes[mode]
			if got.Colors[0] != palette[0] || got.Colors[7] != palette[7] {
				t.Errorf("write %d, %s: background %s, foreground %s", write, mode, got.Colors[0], got.Colors[7])
			}
		}
		assertWriterTestFile(t, filepath.Join(target, "colors.toml"), custom)
	}
}
