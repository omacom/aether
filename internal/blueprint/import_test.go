package blueprint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"
)

func TestImportJSONRemovesLegacyGTKState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.json")
	content := `{
		"name": "Legacy",
		"palette": {"colors": ["#000", "#111", "#222", "#333", "#444", "#555", "#666", "#777", "#888", "#999", "#aaa", "#bbb", "#ccc", "#ddd", "#eee", "#fff"]},
		"settings": {"includeGtk": true},
		"appOverrides": {"gtk": {"background": "#000"}, "kitty": {"background": "#111"}}
	}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	bp, err := ImportJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bp.AppOverrides["gtk"]; ok {
		t.Fatal("legacy GTK override was retained")
	}
	if _, ok := bp.AppOverrides["kitty"]; !ok {
		t.Fatal("supported override was removed")
	}

	data, err := json.Marshal(bp)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("includeGtk")) {
		t.Fatal("legacy GTK setting was re-exported")
	}
}

func TestValidateBlueprintRejectsReservedNativeColor(t *testing.T) {
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#112233"
	}
	bp := &Blueprint{Palette: PaletteData{
		Colors:       colors,
		NativeColors: map[string]string{"background": "#445566"},
	}}
	if err := validateBlueprint(bp); err == nil {
		t.Fatal("validateBlueprint() accepted a reserved native color")
	}
}

func writeTestColorsToml(t *testing.T, path, red string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var content strings.Builder
	for i := 0; i < 16; i++ {
		value := "#222222"
		if i == 1 {
			value = red
		}
		fmt.Fprintf(&content, "color%d = %q\n", i, value)
	}
	if err := os.WriteFile(path, []byte(content.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImportColorsToml(t *testing.T) {
	// Write a test file
	dir := t.TempDir()
	path := filepath.Join(dir, "colors.toml")

	content := `# UI Colors (extended)
accent = "#7aa2f7"
cursor = "#a9b1d6"

# Primary colors
foreground = "#a9b1d6"
background = "#1a1b26"

# Normal colors (ANSI 0-7)
color0 = "#15161e"
color1 = "#f7768e"
color2 = "#9ece6a"
color3 = "#e0af68"
color4 = "#7aa2f7"
color5 = "#bb9af7"
color6 = "#7dcfff"
color7 = "#a9b1d6"

# Bright colors (ANSI 8-15)
color8 = "#414868"
color9 = "#f7768e"
color10 = "#9ece6a"
color11 = "#e0af68"
color12 = "#7aa2f7"
color13 = "#bb9af7"
color14 = "#7dcfff"
color15 = "#c0caf5"
`
	os.WriteFile(path, []byte(content), 0644)

	bp, err := ImportColorsToml(path)
	if err != nil {
		t.Fatalf("ImportColorsToml failed: %v", err)
	}

	t.Logf("Name: %s", bp.Name)
	t.Logf("Colors count: %d", len(bp.Palette.Colors))

	for i, c := range bp.Palette.Colors {
		t.Logf("  color%d = %q", i, c)
	}

	if len(bp.Palette.Colors) < 16 {
		t.Errorf("expected 16 colors, got %d", len(bp.Palette.Colors))
	}

	if bp.Palette.Colors[0] != "#1a1b26" {
		t.Errorf("color0 = %q, want #1a1b26", bp.Palette.Colors[0])
	}
}

// The theme folder of Aether holds a colors.toml with named colors.
func TestImportColorsTomlFromThemeDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".config", "aether", "theme", "colors.toml")
	keys := []string{
		"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
		"bright_black", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_white",
	}
	var content strings.Builder
	want := make([]string, len(keys))
	for i, key := range keys {
		want[i] = fmt.Sprintf("#%02x2030", i*16)
		fmt.Fprintf(&content, "%s = %q\n", key, want[i])
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(path) })

	bp, err := ImportColorsToml(path)
	if err != nil {
		t.Fatal(err)
	}
	if bp.Name != "colors" || !slices.Equal(bp.Palette.Colors, want) {
		t.Errorf("name = %q, colors = %v, want %v", bp.Name, bp.Palette.Colors, want)
	}
}

func TestImportColorsTomlPreservesExplicitAccent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.toml")
	content := `mode = "dark"
accent = "#0fdfaf"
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
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	bp, err := ImportColorsToml(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := bp.Palette.ExtendedColors["accent"]; got != "#0fdfaf" {
		t.Errorf("accent = %q, want #0fdfaf", got)
	}
	if bp.Palette.Colors[4] != "#000080" {
		t.Errorf("blue = %q, want #000080", bp.Palette.Colors[4])
	}
}

func TestImportJSON_BoolLockedColors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	// This is the format that was failing: lockedColors as []bool
	content := `{
		"palette": {
			"colors": ["#040C13","#3268f6","#5cdb86","#60e6a5","#638df2","#709ef5","#6FFCFD","#89F3DB",
			            "#5581a7","#85a6ff","#a4efbd","#acf6d2","#b4cafc","#c3d7fe","#c9ffff","#dbfdf5"],
			"lockedColors": [false, true, false, false, false, false, false, false,
			                 false, false, false, false, false, false, true, false]
		},
		"name": "Test Bool Locked"
	}`
	os.WriteFile(path, []byte(content), 0644)

	bp, err := ImportJSON(path)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}

	if bp.Name != "Test Bool Locked" {
		t.Errorf("name = %q, want %q", bp.Name, "Test Bool Locked")
	}

	// Booleans at indices 1 and 14 are true, so LockedColors should be [1, 14]
	if len(bp.Palette.LockedColors) != 2 {
		t.Fatalf("LockedColors length = %d, want 2, got %v", len(bp.Palette.LockedColors), bp.Palette.LockedColors)
	}
	if bp.Palette.LockedColors[0] != 1 || bp.Palette.LockedColors[1] != 14 {
		t.Errorf("LockedColors = %v, want [1, 14]", bp.Palette.LockedColors)
	}
}

func TestImportJSON_IntLockedColors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	content := `{
		"palette": {
			"colors": ["#000","#111","#222","#333","#444","#555","#666","#777",
			            "#888","#999","#aaa","#bbb","#ccc","#ddd","#eee","#fff"],
			"lockedColors": [0, 15]
		},
		"name": "Test Int Locked"
	}`
	os.WriteFile(path, []byte(content), 0644)

	bp, err := ImportJSON(path)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}

	if len(bp.Palette.LockedColors) != 2 {
		t.Fatalf("LockedColors length = %d, want 2", len(bp.Palette.LockedColors))
	}
	if bp.Palette.LockedColors[0] != 0 || bp.Palette.LockedColors[1] != 15 {
		t.Errorf("LockedColors = %v, want [0, 15]", bp.Palette.LockedColors)
	}
}

func TestImportJSON_AllFalseLockedColors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	content := `{
		"palette": {
			"colors": ["#000","#111","#222","#333","#444","#555","#666","#777",
			            "#888","#999","#aaa","#bbb","#ccc","#ddd","#eee","#fff"],
			"lockedColors": [false, false, false, false, false, false, false, false,
			                 false, false, false, false, false, false, false, false]
		},
		"name": "All Unlocked"
	}`
	os.WriteFile(path, []byte(content), 0644)

	bp, err := ImportJSON(path)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}

	if len(bp.Palette.LockedColors) != 0 {
		t.Errorf("LockedColors = %v, want empty (all false)", bp.Palette.LockedColors)
	}
}

func TestImportJSON_NullLockedColors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	content := `{
		"palette": {
			"colors": ["#000","#111","#222","#333","#444","#555","#666","#777",
			            "#888","#999","#aaa","#bbb","#ccc","#ddd","#eee","#fff"],
			"lockedColors": null
		},
		"name": "Null Locked"
	}`
	os.WriteFile(path, []byte(content), 0644)

	bp, err := ImportJSON(path)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}

	if len(bp.Palette.LockedColors) != 0 {
		t.Errorf("LockedColors = %v, want empty/nil", bp.Palette.LockedColors)
	}
}

func TestImportJSONRejectsTemplateInjection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "malicious.json")
	colors := []string{
		"#000000", `#ff0000"; os.execute("touch /tmp/pwned"); --`, "#00ff00", "#ffff00",
		"#0000ff", "#ff00ff", "#00ffff", "#ffffff",
		"#111111", "#ff0000", "#00ff00", "#ffff00",
		"#0000ff", "#ff00ff", "#00ffff", "#ffffff",
	}
	data, err := json.Marshal(Blueprint{Palette: PaletteData{Colors: colors}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ImportJSON(path); err == nil {
		t.Fatal("ImportJSON() accepted a non-color template payload")
	}
}

func TestSaveImportedKeepsNamesUnique(t *testing.T) {
	svc := newTestService(t)
	for i, tt := range []struct{ name, want string }{
		{"Ocean", "Ocean"},
		{"ocean", "ocean 2"},
		{"Ocean", "Ocean 3"},
	} {
		bp := testBlueprint()
		bp.Name = tt.name
		bp.Palette.Colors[1] = fmt.Sprintf("#%06x", i)
		if _, err := SaveImported(&bp); err != nil {
			t.Fatal(err)
		}
		if bp.Name != tt.want {
			t.Fatalf("import %d has the name %q, want %q", i+1, bp.Name, tt.want)
		}
		found, err := svc.FindByName(tt.want)
		if err != nil || found == nil || found.Palette.Colors[1] != bp.Palette.Colors[1] {
			t.Fatalf("FindByName(%q) = %+v, %v; want import %d", tt.want, found, err, i+1)
		}
	}
}

func TestConcurrentImportsKeepEveryBlueprint(t *testing.T) {
	svc := newTestService(t)
	const count = 12
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range count {
		wg.Go(func() {
			bp := testBlueprint()
			bp.Name = "Ocean"
			<-start
			if _, err := SaveImported(&bp); err != nil {
				t.Error(err)
			}
		})
	}
	close(start)
	wg.Wait()

	bps, err := svc.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, bp := range bps {
		names[bp.Name] = true
	}
	if len(names) != count {
		t.Fatalf("%d imports left %d files with %d distinct names", count, len(bps), len(names))
	}
}

func TestSaveImportedKeepsEveryFile(t *testing.T) {
	svc := newTestService(t)
	// The third one becomes "Ocean 2", which gives the same file name as "Ocean-2".
	for _, name := range []string{"Ocean", "Ocean-2", "Ocean"} {
		bp := testBlueprint()
		bp.Name = name
		if _, err := SaveImported(&bp); err != nil {
			t.Fatal(err)
		}
	}
	if bps, err := svc.LoadAll(); err != nil || len(bps) != 3 {
		t.Fatalf("three imports left %d blueprints, %v", len(bps), err)
	}
}

func TestParseBase16EqualsImportBase16(t *testing.T) {
	content := "scheme: \"Test Scheme\"\nauthor: \"x\"\n" +
		"base00: \"101010\"\nbase01: \"202020\"\nbase02: \"303030\"\nbase03: \"404040\"\n" +
		"base04: \"505050\"\nbase05: \"606060\"\nbase06: \"707070\"\nbase07: \"808080\"\n" +
		"base08: \"900000\"\nbase09: \"a00000\"\nbase0A: \"b0b000\"\nbase0B: \"00c000\"\n" +
		"base0C: \"00d0d0\"\nbase0D: \"0000e0\"\nbase0E: \"e000e0\"\nbase0F: \"f08000\"\n"
	path := filepath.Join(t.TempDir(), "sample.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	fromFile, err := ImportBase16(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseBase16([]byte(content), "sample")
	if err != nil {
		t.Fatal(err)
	}
	if fromFile.Name != parsed.Name || fromFile.Name != "Test Scheme" {
		t.Fatalf("names differ: %q, %q", fromFile.Name, parsed.Name)
	}
	if strings.Join(fromFile.Palette.Colors, ",") != strings.Join(parsed.Palette.Colors, ",") {
		t.Fatalf("colors differ: %v, %v", fromFile.Palette.Colors, parsed.Palette.Colors)
	}

	noName := strings.Replace(content, "scheme: \"Test Scheme\"\n", "", 1)
	if err := os.WriteFile(path, []byte(noName), 0o644); err != nil {
		t.Fatal(err)
	}
	fromFile, err = ImportBase16(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = ParseBase16([]byte(noName), "sample")
	if err != nil {
		t.Fatal(err)
	}
	if fromFile.Name != "sample" || parsed.Name != "sample" {
		t.Fatalf("fallback names: %q, %q", fromFile.Name, parsed.Name)
	}
}

func TestParseBase16ReadsLightOrDark(t *testing.T) {
	tests := []struct {
		name, variant, background string
		want                      bool
	}{
		{"light variant", "variant: \"light\"\n", "707070", true},
		{"dark variant", "variant: \"dark\"\n", "909090", false},
		{"no variant, bright background", "", "eff1f5", true},
		{"no variant, dark background", "", "1e1e2e", false},
		{"no variant, bright short background", "", "fff", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := tt.variant + "base00: \"" + tt.background + "\"\n"
			for i := 1; i < 16; i++ {
				content += fmt.Sprintf("base%02X: \"4c4f69\"\n", i)
			}
			bp, err := ParseBase16([]byte(content), "sample")
			if err != nil {
				t.Fatal(err)
			}
			if bp.Palette.LightMode != tt.want {
				t.Fatalf("LightMode = %v, want %v", bp.Palette.LightMode, tt.want)
			}
			if got := bp.Palette.Colors[0]; len(got) != 7 {
				t.Fatalf("background = %q, want six digits", got)
			}
		})
	}
}

const importThemeToml = `[theme]
mode = "dark"

[dark.colors]
background = "#101010"
foreground = "#eeeeee"
red = "#aa0000"

[light.colors]
background = "#fafafa"
foreground = "#111111"
red = "#bb0000"
`

func writeImportFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestImportThemeTomlByContent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := writeImportFile(t, filepath.Join(t.TempDir(), "download"), importThemeToml)
	for mode, want := range map[string][2]string{
		"":                {"#101010", "#aa0000"},
		omarchy.ModeLight: {"#fafafa", "#bb0000"},
	} {
		bp, err := ImportColorsTomlMode(path, mode)
		if err != nil {
			t.Fatal(err)
		}
		if !bp.FromThemeToml || bp.Palette.Colors[0] != want[0] || bp.Palette.Colors[1] != want[1] {
			t.Errorf("mode %q: %+v", mode, bp.Palette)
		}
		if bp.Source != nil || bp.OtherMode != nil || bp.Look != nil {
			t.Errorf("mode %q took more than colors", mode)
		}
	}

	damaged := writeImportFile(t, filepath.Join(t.TempDir(), "theme.toml"), "[colors]\nbackground = \n")
	var problem *omarchy.ThemeFileError
	if _, err := ImportColorsToml(damaged); !errors.As(err, &problem) {
		t.Errorf("damaged theme.toml: %v", err)
	}
}

func TestLoadCleansUntrustedThemeData(t *testing.T) {
	sixteen := func(c string) string { return `["` + strings.Repeat(c+`","`, 15) + c + `"]` }
	data := `{"name":"x","palette":{"colors":` + sixteen("#101010") + `,"wallpaper":"/gone/a.png"},
	 "source":{"toml":"[colors]\nbackground = \"#101010\"\nforeground = \"#eeeeee\"\n[neovim]\nplugin = \"a/b\"\ncolorscheme = \"c\"\n[windows.frame]\nimage = \"f.png\"\n",
	   "dirs":["/etc"],"trusted":true,"files":["cursors/left_ptr"],"leftOut":[]},
	 "otherMode":{"lightMode":true,"palette":` + sixteen("#fff") + `,"wallpaperPath":"/gone/b.png"},
	 "look":{"both":{"hyprland.gaps_in":{"value":8,"state":"ok"},"hyprland.rounding":{"value":999,"state":"ok"},
	   "hyprland.active_border":{"value":"red 45deg","state":"ok"},"exec":{"value":"rm","state":"ok"}},
	   "dark":{"terminal.opacity":{"value":"1","state":"ok"}},"light":{"hyprland.gaps_out":{"value":[1,2,3,4],"state":"ok"}}}}`
	var bp Blueprint
	if err := json.Unmarshal([]byte(data), &bp); err != nil {
		t.Fatal(err)
	}
	if bp.Source.Trusted || len(bp.Source.Dirs) != 0 || strings.Contains(bp.Source.Toml, "neovim") || !slices.Equal(bp.Source.LeftOut, []string{"neovim"}) {
		t.Errorf("source = %+v", bp.Source)
	}
	if want := []string{"exec", "hyprland.rounding", "dark.terminal.opacity"}; !slices.Equal(bp.LookLeftOut, want) {
		t.Errorf("look left out = %v, want %v", bp.LookLeftOut, want)
	}
	if bp.Look.Both["hyprland.gaps_in"].Value != 8 || !reflect.DeepEqual(bp.Look.Light["hyprland.gaps_out"].Value, []int{1, 2, 3, 4}) || len(bp.Look.Both) != 2 {
		t.Errorf("look = %+v", bp.Look)
	}
	if bp.OtherMode.Palette[0] != "#ffffff" {
		t.Errorf("other palette = %v", bp.OtherMode.Palette)
	}
	details := bp.ThemeDetails()
	if !details.HasFrame || !slices.Contains(details.KeptSections, "windows") {
		t.Errorf("details = %+v", details)
	}
	if want := []string{"/gone/a.png", "/gone/b.png", "cursors/left_ptr"}; !slices.Equal(bp.MissingFiles(), want) {
		t.Errorf("missing = %v", bp.MissingFiles())
	}

	damaged := strings.Replace(data, `[colors]\nbackground`, `[colors\nbackground`, 1)
	if err := json.Unmarshal([]byte(damaged), &bp); err != nil {
		t.Fatal(err)
	}
	if bp.Source != nil || !bp.SourceDamaged {
		t.Errorf("damaged source = %+v", bp.Source)
	}
}

func TestSaveAndLoadThemeData(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	svc := NewService()
	err := svc.Save("two", Blueprint{
		Palette:   PaletteData{Colors: colors},
		Source:    &theme.ThemeSource{Toml: importThemeToml},
		OtherMode: &theme.ModeState{LightMode: true, Palette: colors},
		Look: &omarchy.LookSettings{Both: map[string]omarchy.LookValue{
			omarchy.LookTermOpacity: {Value: 0.9, State: omarchy.LookOK},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bp, err := svc.FindByName("two")
	if err != nil || bp == nil {
		t.Fatal(err)
	}
	if bp.Source.Toml != importThemeToml || !bp.OtherMode.LightMode || bp.Look.Both[omarchy.LookTermOpacity].Value != 0.9 {
		t.Errorf("loaded = %+v %+v %+v", bp.Source, bp.OtherMode, bp.Look)
	}
}

// A blueprint from a URL brings no claim of the sender about its theme.toml.
// What Aether finds in the text counts, and a write takes the palette.
func TestImportFromURLTakesNoClaimsOfTheSender(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	data, err := json.Marshal(map[string]any{
		"palette": map[string]any{"colors": colors, "wallpaper": "/home/someone/private.png"},
		"source": map[string]any{
			"name": "installed", "toml": importThemeToml, "files": []string{"cursors/left_ptr"},
			"leftOut": []string{"claimed-left-out"}, "linksLeftOut": []string{"claimed-link"},
			"baseline": map[string]any{"dark": map[string]any{"colors": colors}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The download cache has the file, so the import needs no network. The file
	// name is the one of wallpaper.DownloadToCache.
	const url = "https://example.com/shared.json"
	sum := sha256.Sum256([]byte(url))
	cached := filepath.Join(platform.CacheDir(), "web-imports", hex.EncodeToString(sum[:8])+".json")
	if err := os.MkdirAll(filepath.Dir(cached), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cached, data, 0o600); err != nil {
		t.Fatal(err)
	}

	bp, err := ImportFromURL(url)
	if err != nil {
		t.Fatal(err)
	}
	source := bp.Source
	if source == nil {
		t.Fatal("no source")
	}
	if source.Name != "" || len(source.Files) != 0 || len(source.LinksLeftOut) != 0 || source.Baseline != nil ||
		slices.Contains(source.LeftOut, "claimed-left-out") || bp.Palette.Wallpaper != "" {
		t.Errorf("source = %+v, wallpaper %q", source, bp.Palette.Wallpaper)
	}
}

// A sender must not make an apply use the Neovim choice of the user.
func TestDropLocalFilesDropsTheNeovimChoice(t *testing.T) {
	bp := Blueprint{Source: &theme.ThemeSource{NeovimChanged: true}}
	bp.DropLocalFiles()
	if bp.Source.NeovimChanged {
		t.Error("the Neovim choice of the sender is kept")
	}
}
