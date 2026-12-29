package theme

import (
	"embed"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
)

//go:embed testdata/v4
var omarchyV4TestTemplates embed.FS

// TestPrepareThemeDirCopiesWallpaperVariants covers the blur pair: the
// applied variant (WallpaperPath) and the unblurred source
// (OriginalWallpaperPath) must both land in backgrounds/ when they differ,
// and the returned destination must be the applied variant.
func TestPrepareThemeDirCopiesWallpaperVariants(t *testing.T) {
	srcDir := t.TempDir()
	original := filepath.Join(srcDir, "photo.png")
	blurred := filepath.Join(srcDir, "photo-blurred-a1b2c3d4.jpg")
	if err := os.WriteFile(original, []byte(picture("original-bytes")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blurred, []byte(picture("blurred-bytes")), 0o644); err != nil {
		t.Fatal(err)
	}

	targetDir := t.TempDir()
	dest, err := prepareThemeDir(targetDir, &ThemeState{
		WallpaperPath:         blurred,
		OriginalWallpaperPath: original,
	})
	if err != nil {
		t.Fatal(err)
	}

	bgDir := filepath.Join(targetDir, "backgrounds")
	wantDest := filepath.Join(bgDir, "photo-blurred-a1b2c3d4.jpg")
	if dest != wantDest {
		t.Errorf("dest = %q, want %q", dest, wantDest)
	}

	got, err := os.ReadFile(wantDest)
	if err != nil {
		t.Fatalf("blurred variant missing: %v", err)
	}
	if string(got) != picture("blurred-bytes") {
		t.Error("blurred variant content mismatch")
	}

	got, err = os.ReadFile(filepath.Join(bgDir, "photo.png"))
	if err != nil {
		t.Fatalf("original wallpaper missing: %v", err)
	}
	if string(got) != picture("original-bytes") {
		t.Error("original wallpaper content mismatch")
	}

	// Identical paths (blur off) must not duplicate the file.
	onlyDir := t.TempDir()
	dest, err = prepareThemeDir(onlyDir, &ThemeState{
		WallpaperPath:         original,
		OriginalWallpaperPath: original,
	})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(onlyDir, "backgrounds"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("backgrounds has %d entries with identical paths, want 1", len(entries))
	}
	if dest != filepath.Join(onlyDir, "backgrounds", "photo.png") {
		t.Errorf("dest = %q, want the original copy", dest)
	}
}

func TestPrepareThemeDirRemovesLegacyGTKStylesheet(t *testing.T) {
	targetDir := t.TempDir()
	legacyFile := filepath.Join(targetDir, "gtk.css")
	if err := os.WriteFile(legacyFile, []byte(legacyGTKMarker), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := prepareThemeDir(targetDir, &ThemeState{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(legacyFile); !os.IsNotExist(err) {
		t.Errorf("legacy GTK stylesheet still exists: %v", err)
	}
}

func TestPrepareThemeDirPreservesUnownedGTKStylesheet(t *testing.T) {
	targetDir := t.TempDir()
	userFile := filepath.Join(targetDir, "gtk.css")
	if err := os.WriteFile(userFile, []byte("user styles"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := prepareThemeDir(targetDir, &ThemeState{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(userFile); err != nil {
		t.Errorf("unowned GTK stylesheet was removed: %v", err)
	}
}

func TestProcessOmarchyV4TemplatesWritesColorsOnly(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	themeDir := t.TempDir()
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	writer.processOmarchyV4Templates(themeDir, map[string]string{
		"background": "#1e1e2e",
		"foreground": "#cdd6f4",
		"magenta":    "#ff0000",
		"mode":       "dark",
	}, Settings{IncludedApps: map[string]bool{"icons": true}}, nil, nil)

	colors, err := os.ReadFile(filepath.Join(themeDir, "colors.toml"))
	if err != nil {
		t.Fatalf("read colors.toml: %v", err)
	}
	if got, want := string(colors), "background = \"#1e1e2e\"\nforeground = \"#cdd6f4\"\nmode = \"dark\"\n"; got != want {
		t.Errorf("colors.toml = %q, want %q", got, want)
	}

	// An old settings file can hold includedApps.icons. The writer ignores it.
	if _, err := os.Stat(filepath.Join(themeDir, "icons.theme")); !os.IsNotExist(err) {
		t.Errorf("icons.theme was generated: %v", err)
	}
}

func TestProcessOmarchyV4TemplatesDefaultsToColorsOnly(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	for name, settings := range map[string]Settings{
		"nil included apps":   {},
		"empty included apps": {IncludedApps: map[string]bool{}},
	} {
		t.Run(name, func(t *testing.T) {
			themeDir := t.TempDir()
			writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
			writer.processOmarchyV4Templates(themeDir, map[string]string{
				"background": "#1e1e2e",
				"foreground": "#cdd6f4",
				"magenta":    "#cba6f7",
				"mode":       "dark",
			}, settings, nil, nil)

			if _, err := os.Stat(filepath.Join(themeDir, "colors.toml")); err != nil {
				t.Errorf("colors.toml was not generated: %v", err)
			}
			for _, name := range []string{"kitty.conf", "vscode-theme.json", "icons.theme"} {
				if _, err := os.Stat(filepath.Join(themeDir, name)); !os.IsNotExist(err) {
					t.Errorf("%s was generated without a target or color override: %v", name, err)
				}
			}
		})
	}
}

func TestProcessOmarchyV4TemplatesIncludesColorOverrideApp(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	themeDir := t.TempDir()
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	writer.processOmarchyV4Templates(themeDir, map[string]string{
		"background": "#1e1e2e",
		"foreground": "#cdd6f4",
		"magenta":    "#cba6f7",
		"mode":       "dark",
	}, Settings{IncludedApps: map[string]bool{}}, map[string]map[string]string{
		"kitty": {"foreground": "#fab387"},
	}, nil)

	kitty, err := os.ReadFile(filepath.Join(themeDir, "kitty.conf"))
	if err != nil {
		t.Fatalf("read kitty.conf: %v", err)
	}
	if got, want := string(kitty), "foreground #fab387\nbackground #1e1e2e\n"; got != want {
		t.Errorf("kitty.conf = %q, want %q", got, want)
	}
}

func TestProcessOmarchyV4TemplatesAppliesOverrideInsteadOfNeovimPreset(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	themeDir := t.TempDir()
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	writer.processOmarchyV4Templates(themeDir, map[string]string{
		"background": "#1e1e2e",
		"foreground": "#cdd6f4",
		"magenta":    "#cba6f7",
		"mode":       "dark",
	}, Settings{
		IncludedApps:         map[string]bool{"neovim": true},
		SelectedNeovimConfig: "preset config",
	}, map[string]map[string]string{
		"neovim": {"foreground": "#fab387"},
	}, nil)

	neovim, err := os.ReadFile(filepath.Join(themeDir, "neovim.lua"))
	if err != nil {
		t.Fatalf("read neovim.lua: %v", err)
	}
	if got, want := string(neovim), "foreground = '#fab387'\n"; got != want {
		t.Errorf("neovim.lua = %q, want %q", got, want)
	}
}

func TestProcessOmarchyV4TemplatesWritesVSCodeThemeOverride(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	themeDir := t.TempDir()
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	writer.processOmarchyV4Templates(themeDir, map[string]string{
		"background": "#1e1e2e",
		"foreground": "#cdd6f4",
		"magenta":    "#cba6f7",
		"mode":       "dark",
	}, Settings{}, map[string]map[string]string{
		"vscode": {"background": "#1e1e2e"},
	}, nil)

	if _, err := os.Stat(filepath.Join(themeDir, "vscode.json")); !os.IsNotExist(err) {
		t.Errorf("vscode.json descriptor was generated: %v", err)
	}
	theme, err := os.ReadFile(filepath.Join(themeDir, "vscode-theme.json"))
	if err != nil {
		t.Fatalf("read vscode-theme.json: %v", err)
	}
	if got, want := string(theme), "{\"background\":\"#1e1e2e\"}\n"; got != want {
		t.Errorf("vscode-theme.json = %q, want %q", got, want)
	}
}

func TestEditorSelectionUsesPaintedFill(t *testing.T) {
	roles := template.ColorRoles{Background: "#eff1f5", Foreground: "#4c4f69"}
	vars := template.BuildVariables(roles, true, nil)
	got := mergeTemplateVariables(vars, map[string]string{"selection_background": roles.Foreground}, nil)
	// VS Code draws #4c4f6960 over #eff1f5 in the editor and opaque #4c4f69 in the terminal.
	if got["selection_tint"] != roles.Foreground || got["editor_selection_foreground"] != roles.Foreground {
		t.Errorf("expected dark text on the blended editor fill, got %s on %s60", got["editor_selection_foreground"], got["selection_tint"])
	}
	if got["selection_foreground"] != roles.Background || got["selection_background"] != roles.Foreground {
		t.Error("the terminal should keep light text on the opaque fill")
	}
}

// An app can override one half of the selection pair. The other half was chosen
// for the colors of the theme, so it has to follow.
func TestAppSelectionOverrideStaysReadable(t *testing.T) {
	for _, tt := range []struct {
		name                   string
		background, foreground string
		light                  bool
		key, value             string
	}{
		{"dark fill in a light theme", "#eff1f5", "#4c4f69", true, "selection_background", "#4c4f69"},
		{"light text in a light theme", "#eff1f5", "#4c4f69", true, "selection_foreground", "#ffffff"},
		{"light fill in a dark theme", "#1e1e2e", "#cdd6f4", false, "selection_background", "#cdd6f4"},
		{"dark text in a dark theme", "#1e1e2e", "#cdd6f4", false, "selection_foreground", "#11111b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The app stores the default pair as extended colors.
			stored := map[string]string{"selection_foreground": tt.background, "selection_background": tt.foreground}
			roles := template.ColorRoles{Background: tt.background, Foreground: tt.foreground}
			vars := template.BuildVariables(roles, tt.light, stored)
			got := mergeTemplateVariables(vars, map[string]string{tt.key: tt.value}, stored)
			if got[tt.key] != tt.value {
				t.Errorf("%s = %q, want the override %q", tt.key, got[tt.key], tt.value)
			}
			text, fill := got["selection_foreground"], got["selection_background"]
			if ratio := color.ContrastRatio(text, fill); ratio < 4.5 {
				t.Errorf("contrast = %.2f, want at least 4.5 (%s on %s)", ratio, text, fill)
			}
		})
	}
}

// An app fill that the theme text cannot use must still get the bright
// foreground, because the text was adjusted for a different pinned fill.
func TestAppFillOverrideUsesBrightForeground(t *testing.T) {
	roles := template.ColorRoles{Background: "#1a1a2f", Foreground: "#818175"}
	global := map[string]string{"selection": "#1e66f5"}
	vars := template.BuildVariables(roles, false, global)
	got := mergeTemplateVariables(vars, map[string]string{"selection_background": "#000080"}, global)
	if got["selection_foreground"] != got["bright_fg"] {
		t.Errorf("selection_foreground = %s, want bright_fg %s", got["selection_foreground"], got["bright_fg"])
	}
}

func TestMatchingAppTextPreservesPinnedSelection(t *testing.T) {
	roles := template.ColorRoles{Background: "#eff1f5", Foreground: "#4c4f69"}
	vars := template.BuildVariables(roles, true, nil)
	app := map[string]string{"selection_foreground": "#ffffff", "selection": "#000080"}
	got := mergeTemplateVariables(vars, app, nil)
	if got["selection"] != app["selection"] {
		t.Errorf("selection = %s, want pinned %s", got["selection"], app["selection"])
	}
}

func TestGetAppNameFromFileNameMapsZedTemplate(t *testing.T) {
	if got, want := getAppNameFromFileName("aether.zed.json"), "zed"; got != want {
		t.Errorf("getAppNameFromFileName() = %q, want %q", got, want)
	}
}

func TestProcessTemplatesRemovesDisabledTarget(t *testing.T) {
	themeDir := t.TempDir()
	stale := filepath.Join(themeDir, "kitty.conf")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	writer.processTemplates(nil, themeDir, Settings{IncludedApps: map[string]bool{}}, nil, nil)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("disabled kitty target was not removed: %v", err)
	}
}

func TestGenerateOmarchyV4OnlyRemovesLegacyFiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	themeDir := t.TempDir()
	legacyFile := filepath.Join(themeDir, "waybar.css")
	if err := os.WriteFile(legacyFile, []byte("legacy"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := omarchy.MarkManagedTheme(themeDir); err != nil {
		t.Fatal(err)
	}

	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	state := NewThemeState()
	state.ColorRoles.Background = "#1e1e2e"
	state.ColorRoles.Magenta = "#ff0000"
	if err := writer.GenerateOmarchyV4Only(state, Settings{}, themeDir); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"colors.toml"} {
		if _, err := os.Stat(filepath.Join(themeDir, name)); err != nil {
			t.Errorf("%s was not generated: %v", name, err)
		}
	}
	if _, err := os.Stat(legacyFile); !os.IsNotExist(err) {
		t.Errorf("legacy file still exists: %v", err)
	}
}

func TestGenerateOmarchyV4OnlyRefusesUnmanagedTheme(t *testing.T) {
	themeDir := t.TempDir()
	userFile := filepath.Join(themeDir, "notes.txt")
	if err := os.WriteFile(userFile, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}

	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	err := writer.GenerateOmarchyV4Only(NewThemeState(), Settings{}, themeDir)
	if err == nil || !strings.Contains(err.Error(), "unmanaged") {
		t.Fatalf("GenerateOmarchyV4Only() error = %v, want unmanaged-theme refusal", err)
	}
	if data, err := os.ReadFile(userFile); err != nil || string(data) != "keep me" {
		t.Fatalf("foreign theme content changed: data=%q err=%v", data, err)
	}
}

func TestReplaceThemeDirRestoresTargetChangedDuringGeneration(t *testing.T) {
	parent := t.TempDir()
	target := filepath.Join(parent, "aether")
	staging := filepath.Join(parent, ".aether-staging")
	if err := os.Mkdir(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "colors.toml"), []byte("generated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(target, "notes.txt")
	if err := os.WriteFile(foreign, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := replaceThemeDir(staging, target, nil)
	if err == nil || !strings.Contains(err.Error(), "changed during generation") {
		t.Fatalf("replaceThemeDir() error = %v, want ownership race refusal", err)
	}
	data, readErr := os.ReadFile(foreign)
	if readErr != nil || string(data) != "keep me" {
		t.Fatalf("foreign target was not restored: data=%q err=%v", data, readErr)
	}
	if _, err := os.Stat(filepath.Join(staging, "colors.toml")); err != nil {
		t.Fatalf("staging content was lost after refusal: %v", err)
	}
}

func TestGenerateOmarchyV4OnlyPreservesThemeWhenWallpaperCopyFails(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	themeDir := t.TempDir()
	background := filepath.Join(themeDir, "backgrounds", "current.jpg")
	if err := os.MkdirAll(filepath.Dir(background), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(background, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := omarchy.MarkManagedTheme(themeDir); err != nil {
		t.Fatal(err)
	}

	state := NewThemeState()
	state.WallpaperPath = filepath.Join(t.TempDir(), "missing.jpg")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	if err := writer.GenerateOmarchyV4Only(state, Settings{}, themeDir); err == nil {
		t.Fatal("GenerateOmarchyV4Only() succeeded with a missing wallpaper")
	}
	data, err := os.ReadFile(background)
	if err != nil || string(data) != "original" {
		t.Fatalf("existing background changed: data=%q err=%v", data, err)
	}
}

func TestGenerateOmarchyV4OnlyPreservesThemeWhenTemplatesFail(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	themeDir := t.TempDir()
	colorsPath := filepath.Join(themeDir, "colors.toml")
	if err := os.WriteFile(colorsPath, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := omarchy.MarkManagedTheme(themeDir); err != nil {
		t.Fatal(err)
	}

	writer := NewWriter(omarchyV4TestTemplates, "missing")
	if err := writer.GenerateOmarchyV4Only(NewThemeState(), Settings{}, themeDir); err == nil {
		t.Fatal("GenerateOmarchyV4Only() succeeded without templates")
	}
	data, err := os.ReadFile(colorsPath)
	if err != nil || string(data) != "original" {
		t.Fatalf("existing theme changed: data=%q err=%v", data, err)
	}
}

func TestGenerateOnlyRejectsTemplateInjection(t *testing.T) {
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	state := NewThemeState()
	state.SetColor(1, `#ff0000"; os.execute("touch /tmp/pwned"); --`)

	if err := writer.GenerateOnly(state, Settings{}, t.TempDir()); err == nil {
		t.Fatal("GenerateOnly() accepted a non-color template payload")
	}
}

func setupWriterTestEnv(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for key, dir := range map[string]string{
		"XDG_CONFIG_HOME": ".config",
		"XDG_DATA_HOME":   ".local/share",
		"XDG_STATE_HOME":  ".local/state",
		"XDG_CACHE_HOME":  ".cache",
		"XDG_RUNTIME_DIR": "run",
		"OMARCHY_PATH":    "omarchy",
		"PATH":            "bin",
	} {
		path := filepath.Join(home, dir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv(key, path)
	}
	t.Setenv("OMARCHY_THEME_SKIP_BACKGROUND", "")
	t.Setenv("AETHER_EXTRA_THEME_DIRS", "")
	return home
}

func writeWriterTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertWriterTestFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s = %q, err = %v; want %q", path, data, err, want)
	}
}

func TestPrepareThemeDirPreservesMediaOnFailure(t *testing.T) {
	for _, tc := range []struct {
		name, wallpaper string
		additional      []string
		wantError       string
	}{
		{"missing wallpaper", "incoming/missing.png", nil, "copy wallpaper"},
		{"missing later image", "incoming/wall.png", []string{"theme/backgrounds/extra.png", "incoming/missing.png"}, "copy additional image 2"},
		{"unreadable image", "incoming/wall.png", []string{"incoming/directory.png"}, "copy additional image 1"},
		{"wallpaper collision", "incoming/wall.png", []string{"other/wall.png"}, "basename collision"},
		{"additional collision", "", []string{"incoming/wall.png", "other/wall.png"}, "basename collision"},
		{"archive collision", "incoming/archive", nil, "preserve background directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := setupWriterTestEnv(t)
			target := filepath.Join(root, "theme")
			writeWriterTestFile(t, filepath.Join(target, "backgrounds", "wall.png"), "old wallpaper")
			writeWriterTestFile(t, filepath.Join(target, "backgrounds", "extra.png"), picture("old extra"))
			writeWriterTestFile(t, filepath.Join(target, "backgrounds", "archive", "keep.jpg"), "archived wallpaper")
			writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors")
			writeWriterTestFile(t, filepath.Join(root, "incoming", "wall.png"), picture("new wallpaper"))
			writeWriterTestFile(t, filepath.Join(root, "incoming", "archive"), picture("colliding wallpaper"))
			writeWriterTestFile(t, filepath.Join(root, "other", "wall.png"), picture("colliding wallpaper"))
			writeWriterTestFile(t, filepath.Join(root, "incoming", "directory.png", "keep"), "not an image")
			state := NewThemeState()
			if tc.wallpaper != "" {
				state.WallpaperPath = filepath.Join(root, tc.wallpaper)
			}
			for _, path := range tc.additional {
				state.AdditionalImages = append(state.AdditionalImages, filepath.Join(root, path))
			}

			dest, err := prepareThemeDir(target, state)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || dest != "" {
				t.Fatalf("prepareThemeDir() = %q, %v; want %q error", dest, err, tc.wantError)
			}
			assertWriterTestFile(t, filepath.Join(target, "backgrounds", "wall.png"), "old wallpaper")
			assertWriterTestFile(t, filepath.Join(target, "backgrounds", "extra.png"), picture("old extra"))
			assertWriterTestFile(t, filepath.Join(target, "backgrounds", "archive", "keep.jpg"), "archived wallpaper")
			assertWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors")
			entries, err := os.ReadDir(target)
			if err != nil || len(entries) != 2 {
				t.Fatalf("staging files left after failure: %v, err = %v", entries, err)
			}
		})
	}
}

func TestPrepareThemeDirStagesRepeatedPathsOnce(t *testing.T) {
	root := setupWriterTestEnv(t)
	target := filepath.Join(root, "theme")
	wallpaper := filepath.Join(root, "incoming", "wall.png")
	extra := filepath.Join(root, "incoming", "extra.png")
	writeWriterTestFile(t, wallpaper, picture("wallpaper"))
	writeWriterTestFile(t, extra, picture("extra"))
	state := NewThemeState()
	state.WallpaperPath = wallpaper
	state.AdditionalImages = []string{extra, wallpaper, extra}

	dest, err := prepareThemeDir(target, state)
	if err != nil {
		t.Fatalf("prepareThemeDir() error = %v", err)
	}
	if want := filepath.Join(target, "backgrounds", "wall.png"); dest != want {
		t.Fatalf("prepareThemeDir() = %q, want %q", dest, want)
	}
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "wall.png"), picture("wallpaper"))
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "extra.png"), picture("extra"))
	entries, err := os.ReadDir(filepath.Join(target, "backgrounds"))
	if err != nil || len(entries) != 2 {
		t.Fatalf("backgrounds = %v, err = %v; want 2 files", entries, err)
	}
}

func TestPrepareThemeDirSupportsExistingMediaSources(t *testing.T) {
	for _, mode := range []string{"self source", "symlink source", "additional only", "color only"} {
		t.Run(mode, func(t *testing.T) {
			root := setupWriterTestEnv(t)
			target := filepath.Join(root, "theme")
			wallpaper := filepath.Join(target, "backgrounds", "wall.png")
			extra := filepath.Join(target, "backgrounds", "extra.png")
			unused := filepath.Join(target, "backgrounds", "unused.png")
			writeWriterTestFile(t, wallpaper, picture("wallpaper"))
			writeWriterTestFile(t, extra, picture("extra"))
			writeWriterTestFile(t, unused, "unused")
			archive := filepath.Join(target, "backgrounds", "archive")
			writeWriterTestFile(t, filepath.Join(archive, "keep.jpg"), "archived wallpaper")
			if err := os.Chmod(archive, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(filepath.Join(archive, "keep.jpg"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("keep.jpg", filepath.Join(archive, "linked.jpg")); err != nil {
				t.Fatal(err)
			}
			state := NewThemeState()
			state.WallpaperPath = wallpaper
			state.AdditionalImages = []string{extra}
			if mode == "symlink source" {
				state.WallpaperPath = filepath.Join(root, "linked.png")
				if err := os.Symlink(wallpaper, state.WallpaperPath); err != nil {
					t.Fatal(err)
				}
			} else if mode == "additional only" || mode == "color only" {
				state.WallpaperPath = ""
				if mode == "color only" {
					state.AdditionalImages = nil
				}
			}

			dest, err := prepareThemeDir(target, state)
			if err != nil {
				t.Fatal(err)
			}
			assertWriterTestFile(t, extra, picture("extra"))
			assertWriterTestFile(t, filepath.Join(archive, "keep.jpg"), "archived wallpaper")
			if link, err := os.Readlink(filepath.Join(archive, "linked.jpg")); err != nil || link != "keep.jpg" {
				t.Fatalf("archive symlink = %q, %v; want keep.jpg", link, err)
			}
			for path, mode := range map[string]os.FileMode{archive: 0o700, filepath.Join(archive, "keep.jpg"): 0o600} {
				if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
					t.Fatalf("archive permissions changed for %s: %v, %v", path, info, err)
				}
			}
			if state.WallpaperPath != "" {
				want := filepath.Join(target, "backgrounds", filepath.Base(state.WallpaperPath))
				if dest != want {
					t.Fatalf("wallpaper destination = %q, want %q", dest, want)
				}
				assertWriterTestFile(t, dest, picture("wallpaper"))
				if info, err := os.Lstat(dest); err != nil || !info.Mode().IsRegular() {
					t.Fatalf("wallpaper was not copied as a regular file: %v, %v", info, err)
				}
			} else if dest != "" {
				t.Fatalf("unexpected wallpaper destination %q", dest)
			}
			if mode == "color only" {
				assertWriterTestFile(t, wallpaper, picture("wallpaper"))
				assertWriterTestFile(t, unused, "unused")
			} else if _, err := os.Stat(unused); !os.IsNotExist(err) {
				t.Fatalf("unused background was not removed: %v", err)
			}
		})
	}
}

func TestGenerateOnlyReturnsGenerationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, block, wantError string
		settings               Settings
		lightMode              bool
	}{
		{name: "missing templates", wantError: "list templates"},
		{name: "template write", block: "kitty.conf", wantError: "write processed template kitty.conf", settings: Settings{IncludedApps: map[string]bool{"kitty": true}}},
		{name: "stale template removal", block: "kitty.conf", wantError: "remove stale template kitty.conf", settings: Settings{IncludedApps: map[string]bool{}}},
		{name: "neovim preset", block: "neovim.lua", wantError: "write custom neovim.lua", settings: Settings{IncludeNeovim: true, SelectedNeovimConfig: "preset"}},
		{name: "light marker creation", block: "light.mode", wantError: "update light mode marker", lightMode: true},
		{name: "light marker removal", block: "light.mode", wantError: "update light mode marker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupWriterTestEnv(t)
			target := platform.ThemeDir()
			if tc.block != "" {
				writeWriterTestFile(t, filepath.Join(target, tc.block, "keep"), "blocked")
			}
			writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
			if tc.name == "missing templates" {
				writer.templatesDir = "missing"
			}
			state := NewThemeState()
			state.LightMode = tc.lightMode
			err := writer.GenerateOnly(state, tc.settings, target)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("error = %v, want %q", err, tc.wantError)
			}
		})
	}
}

// AC-O.28
func TestApplyWritesNoEditorFilesAndNoAetherThemeFiles(t *testing.T) {
	env := setupCustomAppEnv(t, false)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	settings := Settings{IncludeZed: true, IncludeVscode: true, IncludeNeovim: true}
	result, err := writer.ApplyTheme(NewThemeState(), settings)
	if err != nil || result == nil || !result.Success || !result.IsOmarchy {
		t.Fatalf("ApplyTheme() = %+v, %v", result, err)
	}
	for _, dir := range []string{
		filepath.Join(env.home, ".config", "zed"),
		filepath.Join(env.home, ".vscode"),
	} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("%s exists after apply: %v", dir, err)
		}
	}
	entries, err := os.ReadDir(platform.ThemeDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "demoapp-theme.conf" {
			t.Errorf("unexpected file in %s: %s", platform.ThemeDir(), entry.Name())
		}
	}
}

func TestApplyThemeReturnsCustomAppError(t *testing.T) {
	setupCustomAppEnv(t, false)
	writeWriterTestFile(t, filepath.Join(platform.CustomDir(), "broken", "config.json"), "invalid json")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	result, err := writer.ApplyTheme(NewThemeState(), Settings{})
	if err == nil || !strings.Contains(err.Error(), "process custom apps") || !strings.Contains(err.Error(), "broken") || result == nil || result.Success || !result.IsOmarchy {
		t.Fatalf("ApplyTheme() = %+v, %v; want custom app error", result, err)
	}
}

func TestGenerateOnlyReturnsVSCodeExportError(t *testing.T) {
	setupWriterTestEnv(t)
	target := platform.ThemeDir()
	writeWriterTestFile(t, filepath.Join(target, "vscode-extension"), "not a directory")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	err := writer.GenerateOnly(NewThemeState(), Settings{IncludeVscode: true}, target)
	if err == nil || !strings.Contains(err.Error(), "export VSCode extension") {
		t.Fatalf("GenerateOnly() error = %v, want VSCode export error", err)
	}
}

func TestGenerateOmarchyV4OnlyCopiesSelfSourceMedia(t *testing.T) {
	setupWriterTestEnv(t)
	target := platform.OmarchyThemeDir()
	state := NewThemeState()
	state.WallpaperPath = filepath.Join(target, "backgrounds", "wall.png")
	state.AdditionalImages = []string{filepath.Join(target, "backgrounds", "extra.png")}
	writeWriterTestFile(t, state.WallpaperPath, picture("wallpaper"))
	writeWriterTestFile(t, state.AdditionalImages[0], picture("extra"))
	archive := filepath.Join(target, "backgrounds", "archive", "keep.jpg")
	writeWriterTestFile(t, archive, "archived wallpaper")
	if err := omarchy.MarkManagedTheme(target); err != nil {
		t.Fatal(err)
	}
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	if err := writer.GenerateOmarchyV4Only(state, Settings{}, target); err != nil {
		t.Fatal(err)
	}
	assertWriterTestFile(t, state.WallpaperPath, picture("wallpaper"))
	assertWriterTestFile(t, state.AdditionalImages[0], picture("extra"))
	assertWriterTestFile(t, filepath.Join(target, "preview.png"), picture("wallpaper"))
	assertWriterTestFile(t, archive, "archived wallpaper")
	if err := writer.GenerateOmarchyV4Only(NewThemeState(), Settings{}, target); err != nil {
		t.Fatal(err)
	}
	assertWriterTestFile(t, archive, "archived wallpaper")
	assertWriterTestFile(t, state.WallpaperPath, picture("wallpaper"))
}

func TestApplyOmarchyThemeKeepsBundleTransactionThroughActivation(t *testing.T) {
	for _, basename := range []string{"wall.png", "different.png"} {
		for _, failure := range []string{"success", "background", "theme", "color only"} {
			t.Run(basename+"/"+failure, func(t *testing.T) {
				home := setupWriterTestEnv(t)
				target := platform.OmarchyThemeDir()
				oldBackground := filepath.Join(target, "backgrounds", "wall.png")
				writeWriterTestFile(t, oldBackground, "old wallpaper\n")
				writeWriterTestFile(t, filepath.Join(target, "backgrounds", "extra.png"), "old extra\n")
				writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors\n")
				writeWriterTestFile(t, filepath.Join(target, "preview.png"), "old preview\n")
				if err := omarchy.MarkManagedTheme(target); err != nil {
					t.Fatal(err)
				}
				writeWriterTestFile(t, filepath.Join(omarchy.CurrentStateDir(), "theme.name"), "aether\n")
				backgroundLink := filepath.Join(omarchy.CurrentStateDir(), "background")
				if err := os.Symlink(oldBackground, backgroundLink); err != nil {
					t.Fatal(err)
				}
				commandLog := filepath.Join(home, "commands")
				mediaLog := filepath.Join(home, "selected-media")
				t.Setenv("AETHER_COMMAND_LOG", commandLog)
				t.Setenv("AETHER_MEDIA_LOG", mediaLog)
				t.Setenv("AETHER_BACKGROUND_LINK", backgroundLink)
				t.Setenv("AETHER_TEST_FAILURE", failure)
				script := `#!/bin/sh
printf '%s|%s\n' "$OMARCHY_THEME_SKIP_BACKGROUND" "$*" >> "$AETHER_COMMAND_LOG"
if [ "$1 $2 $3" = "theme bg set" ]; then
    if [ ! -f "$4" ]; then
        printf 'missing background: %s\n' "$4" >&2
        exit 8
    fi
    IFS= read -r content < "$4"
    content=${content#GIF89a???????}
    printf '%s\n' "$content" >> "$AETHER_MEDIA_LOG"
    /bin/ln -sfn "$4" "$AETHER_BACKGROUND_LINK" || exit 9
    if [ "$AETHER_TEST_FAILURE" = "background" ] && [ "$content" = "new wallpaper" ]; then
        printf 'background failed\n' >&2
        exit 7
    fi
fi
if [ "$1 $2" = "theme set" ] && [ "$AETHER_TEST_FAILURE" != "success" ]; then
    printf 'theme failed\n' >&2
    exit 7
fi
`
				if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "omarchy"), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
				state := NewThemeState()
				state.WallpaperPath = filepath.Join(home, "incoming", basename)
				writeWriterTestFile(t, state.WallpaperPath, picture("new wallpaper\n"))
				wallpaperDest := filepath.Join(target, "backgrounds", basename)
				if failure == "color only" {
					state.WallpaperPath = ""
				}
				writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
				result, err := writer.ApplyTheme(state, DefaultApplySettings())
				if result == nil || !result.IsOmarchy || result.ThemePath != target || result.Success != (failure == "success") {
					t.Fatalf("unexpected result: %+v, err = %v", result, err)
				}
				wantCommands := "|theme bg set " + wallpaperDest + "\n1|theme set aether\n"
				wantMedia := "new wallpaper\n"
				wantBackground := wallpaperDest
				if failure == "success" {
					if err != nil {
						t.Fatal(err)
					}
					assertWriterTestFile(t, wallpaperDest, picture("new wallpaper\n"))
					assertWriterTestFile(t, filepath.Join(target, "preview.png"), picture("new wallpaper\n"))
					if _, err := os.Stat(filepath.Join(target, "backgrounds", "extra.png")); !os.IsNotExist(err) {
						t.Fatalf("old media remained after successful activation: %v", err)
					}
				} else {
					wantError := "theme failed"
					if failure == "background" {
						wantError = "background failed"
						wantCommands = "|theme bg set " + wallpaperDest + "\n"
					} else if failure == "color only" {
						wantCommands = "|theme set aether\n"
						wantMedia = ""
					}
					if err == nil || !strings.Contains(err.Error(), wantError) || strings.Contains(err.Error(), "restore previous background") {
						t.Fatalf("ApplyTheme() error = %v, want %q with successful rollback", err, wantError)
					}
					wantCommands += "|theme bg set " + oldBackground + "\n"
					wantMedia += "old wallpaper\n"
					wantBackground = oldBackground
					assertWriterTestFile(t, oldBackground, "old wallpaper\n")
					assertWriterTestFile(t, filepath.Join(target, "backgrounds", "extra.png"), "old extra\n")
					assertWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors\n")
					assertWriterTestFile(t, filepath.Join(target, "preview.png"), "old preview\n")
				}
				assertWriterTestFile(t, commandLog, wantCommands)
				assertWriterTestFile(t, mediaLog, wantMedia)
				if selected, err := filepath.EvalSymlinks(backgroundLink); err != nil || selected != wantBackground {
					t.Fatalf("current background = %q, %v; want %q", selected, err, wantBackground)
				}
				snapshots, err := os.ReadDir(filepath.Join(platform.DataDir(), "background-recovery"))
				if err != nil || len(snapshots) != 0 {
					t.Fatalf("unneeded snapshots remain after restoring the bundle path: %v, %v", snapshots, err)
				}
				entries, err := os.ReadDir(filepath.Dir(target))
				if err != nil || len(entries) != 1 || entries[0].Name() != "aether" {
					t.Fatalf("unexpected transaction leftovers: %v, %v", entries, err)
				}
				for _, path := range []string{platform.ThemeDir(), filepath.Join(home, ".vscode"), filepath.Join(home, ".config", "zed")} {
					if _, err := os.Stat(path); !os.IsNotExist(err) {
						t.Fatalf("native apply wrote standalone output %s: %v", path, err)
					}
				}
			})
		}
	}
}

func TestApplyOmarchyThemeRestoresCopiedRuntimeBackground(t *testing.T) {
	for _, basename := range []string{"wall.png", "different.png"} {
		for _, failure := range []string{"theme", "background", "color only"} {
			t.Run(basename+"/"+failure, func(t *testing.T) {
				home := setupWriterTestEnv(t)
				target := platform.OmarchyThemeDir()
				sourceBackground := filepath.Join(target, "backgrounds", "wall.png")
				writeWriterTestFile(t, sourceBackground, "bundle wallpaper\n")
				writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors\n")
				if err := omarchy.MarkManagedTheme(target); err != nil {
					t.Fatal(err)
				}
				runtimeTheme := filepath.Join(omarchy.CurrentStateDir(), "theme")
				runtimeBackground := filepath.Join(runtimeTheme, "backgrounds", "wall.png")
				writeWriterTestFile(t, runtimeBackground, "runtime wallpaper\n")
				writeWriterTestFile(t, filepath.Join(omarchy.CurrentStateDir(), "theme.name"), "aether\n")
				backgroundLink := filepath.Join(omarchy.CurrentStateDir(), "background")
				if err := os.Symlink(runtimeBackground, backgroundLink); err != nil {
					t.Fatal(err)
				}
				commandLog, mediaLog := filepath.Join(home, "commands"), filepath.Join(home, "selected-media")
				t.Setenv("AETHER_COMMAND_LOG", commandLog)
				t.Setenv("AETHER_MEDIA_LOG", mediaLog)
				t.Setenv("AETHER_RUNTIME_THEME", runtimeTheme)
				t.Setenv("AETHER_RUNTIME_FILENAME", basename)
				t.Setenv("AETHER_BACKGROUND_LINK", backgroundLink)
				t.Setenv("AETHER_TEST_FAILURE", failure)
				script := `#!/bin/sh
replace_runtime_theme() {
    /bin/rm -rf "$AETHER_RUNTIME_THEME" || exit 9
    /bin/mkdir -p "$AETHER_RUNTIME_THEME/backgrounds" || exit 9
    printf 'replacement wallpaper\n' > "$AETHER_RUNTIME_THEME/backgrounds/$AETHER_RUNTIME_FILENAME"
}
printf '%s|%s\n' "$OMARCHY_THEME_SKIP_BACKGROUND" "$*" >> "$AETHER_COMMAND_LOG"
if [ "$1 $2" = "theme set" ]; then
    replace_runtime_theme
    printf 'activation failed\n' >&2
    exit 7
fi
if [ "$1 $2 $3" = "theme bg set" ]; then
    [ -f "$4" ] || exit 8
    IFS= read -r content < "$4"
    content=${content#GIF89a???????}
    printf '%s\n' "$content" >> "$AETHER_MEDIA_LOG"
    /bin/ln -sfn "$4" "$AETHER_BACKGROUND_LINK" || exit 9
    if [ "$AETHER_TEST_FAILURE" = "background" ] && [ "$content" = "new wallpaper" ]; then
        replace_runtime_theme
        printf 'background failed\n' >&2
        exit 7
    fi
fi
`
				if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "omarchy"), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
				state := NewThemeState()
				state.WallpaperPath = filepath.Join(home, "incoming", basename)
				writeWriterTestFile(t, state.WallpaperPath, picture("new wallpaper\n"))
				wallpaperDest := filepath.Join(target, "backgrounds", basename)
				wantCommands := "|theme bg set " + wallpaperDest + "\n1|theme set aether\n"
				wantMedia := "new wallpaper\nruntime wallpaper\n"
				wantError := "activation failed"
				if failure == "color only" {
					state.WallpaperPath = ""
					wantCommands = "|theme set aether\n"
					wantMedia = "runtime wallpaper\n"
				} else if failure == "background" {
					wantCommands = "|theme bg set " + wallpaperDest + "\n"
					wantError = "background failed"
				}
				writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
				result, err := writer.ApplyTheme(state, Settings{})
				if result == nil || result.Success || !result.IsOmarchy || err == nil || !strings.Contains(err.Error(), wantError) {
					t.Fatalf("ApplyTheme() = %+v, %v; want %q", result, err, wantError)
				}
				if strings.Contains(err.Error(), "restore previous background") {
					t.Fatalf("background restoration failed: %v", err)
				}
				selected, err := filepath.EvalSymlinks(backgroundLink)
				if err != nil {
					t.Fatalf("restored background did not survive transaction cleanup: %v", err)
				}
				recoveryRoot := filepath.Join(platform.DataDir(), "background-recovery")
				if !strings.HasPrefix(selected, recoveryRoot+string(filepath.Separator)) {
					t.Fatalf("restored background is not a durable recovery copy: %s", selected)
				}
				assertWriterTestFile(t, selected, "runtime wallpaper\n")
				assertWriterTestFile(t, mediaLog, wantMedia)
				assertWriterTestFile(t, commandLog, wantCommands+"|theme bg set "+selected+"\n")
				assertWriterTestFile(t, sourceBackground, "bundle wallpaper\n")
				assertWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors\n")
				assertWriterTestFile(t, filepath.Join(runtimeTheme, "backgrounds", basename), "replacement wallpaper\n")
				if basename != "wall.png" {
					if _, err := os.Stat(runtimeBackground); !os.IsNotExist(err) {
						t.Fatalf("Aether wrote the old wallpaper into Omarchy runtime state: %v", err)
					}
				}
				entries, err := os.ReadDir(recoveryRoot)
				if err != nil || len(entries) != 1 {
					t.Fatalf("expected one retained background snapshot: %v, %v", entries, err)
				}
			})
		}
	}
}

func TestApplyOmarchyThemeDoesNotActivateAfterGenerationFailure(t *testing.T) {
	home := setupWriterTestEnv(t)
	commandLog := filepath.Join(home, "commands")
	t.Setenv("AETHER_COMMAND_LOG", commandLog)
	if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), "omarchy"), []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$AETHER_COMMAND_LOG\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := platform.OmarchyThemeDir()
	writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors")
	if err := omarchy.MarkManagedTheme(target); err != nil {
		t.Fatal(err)
	}
	writer := NewWriter(omarchyV4TestTemplates, "missing")
	result, err := writer.ApplyTheme(NewThemeState(), Settings{})
	if err == nil || result == nil || result.Success {
		t.Fatalf("ApplyTheme() = %+v, %v; want generation failure", result, err)
	}
	assertWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors")
	if _, err := os.Stat(commandLog); !os.IsNotExist(err) {
		t.Fatalf("Omarchy ran after generation failed: %v", err)
	}
}

func TestReplaceThemeDirRetainsBackupWhenRollbackFails(t *testing.T) {
	root := setupWriterTestEnv(t)
	target := filepath.Join(root, "aether")
	staging := filepath.Join(root, ".aether-staging")
	writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "old colors")
	writeWriterTestFile(t, filepath.Join(staging, "colors.toml"), "new colors")
	if err := omarchy.MarkManagedTheme(target); err != nil {
		t.Fatal(err)
	}
	err := replaceThemeDir(staging, target, func() error {
		writeWriterTestFile(t, filepath.Join(staging, "block"), "cannot move installed theme here")
		return os.ErrPermission
	})
	if err == nil || !strings.Contains(err.Error(), "move failed Omarchy theme aside") {
		t.Fatalf("replaceThemeDir() error = %v, want rollback failure", err)
	}
	backups, globErr := filepath.Glob(filepath.Join(root, ".aether.backup-*"))
	if globErr != nil || len(backups) != 1 {
		t.Fatalf("backup lost: %v, %v", backups, globErr)
	}
	assertWriterTestFile(t, filepath.Join(backups[0], "colors.toml"), "old colors")
	if !strings.Contains(err.Error(), backups[0]) {
		t.Fatalf("rollback error does not identify recovery path: %v", err)
	}
}

// The apply writes the app files that have an override and ignores an old
// icons key in the settings.
func TestApplyThemeWritesOnlyTheOverrideApps(t *testing.T) {
	setupCustomAppEnv(t, false)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	// An old settings file can hold the icons key. The writer ignores it.
	settings := Settings{IncludedApps: map[string]bool{"icons": true}}

	state := NewThemeState()
	state.AppOverrides = map[string]map[string]string{"kitty": {"background": "#000000"}}
	result, err := writer.ApplyTheme(state, settings)
	if err != nil {
		t.Fatalf("ApplyTheme() error = %v", err)
	}
	if !result.Success {
		t.Fatalf("result = %+v, want success", result)
	}
	if _, err := os.Stat(filepath.Join(result.ThemePath, "kitty.conf")); err != nil {
		t.Errorf("kitty.conf was not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(result.ThemePath, "icons.theme")); !os.IsNotExist(err) {
		t.Errorf("icons.theme was written: %v", err)
	}

	result, err = writer.ApplyTheme(NewThemeState(), settings)
	if err != nil {
		t.Fatalf("ApplyTheme() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(result.ThemePath, "kitty.conf")); !os.IsNotExist(err) {
		t.Errorf("kitty.conf stayed after an apply with no override: %v", err)
	}
}

// customAppEnv is a temp HOME with the test custom app of spec 004 and a fake
// omarchy. The fake logs each call to order.log, copies the destination to
// at-set when it gets "theme set", and writes omarchy-done when OMARCHY_FAIL
// is empty.
type customAppEnv struct {
	home, tmp, dest string
}

const customAppTemplate = "bg={background}\nred={red}\nstrip={red.strip}\nrgb={red.rgb}\nrgba={red.rgba:0.5}\nyaru={red.yaru}\nmode={theme_type}\n"

func setupCustomAppEnv(t *testing.T, withHook bool) customAppEnv {
	t.Helper()
	home := setupWriterTestEnv(t)
	tmp := t.TempDir()
	env := customAppEnv{home: home, tmp: tmp, dest: filepath.Join(tmp, "demoapp", "colors.conf")}
	t.Setenv("AETHER_TEST_TMP", tmp)
	t.Setenv("AETHER_TEST_DEST", env.dest)
	t.Setenv("OMARCHY_FAIL", "")
	fake := `#!/bin/sh
if [ "$1 $2" = "theme set" ]; then
    printf 'omarchy theme set %s dest=%s\n' "$3" "$(tr '\n' '|' < "$AETHER_TEST_DEST" 2>/dev/null)" >> "$AETHER_TEST_TMP/order.log"
    cp "$AETHER_TEST_DEST" "$AETHER_TEST_TMP/at-set" 2>/dev/null
    if [ -n "$OMARCHY_FAIL" ]; then
        exit 1
    fi
    printf done > "$AETHER_TEST_TMP/omarchy-done"
fi
`
	fakeBin := os.Getenv("PATH")
	if err := os.WriteFile(filepath.Join(fakeBin, "omarchy"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	// The scripts need bash, cp, tr and touch. Links to these keep every
	// installed omarchy tool off PATH.
	for _, tool := range []string{"bash", "cp", "tr", "touch"} {
		if err := os.Symlink(filepath.Join("/usr/bin", tool), filepath.Join(fakeBin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	app := filepath.Join(home, ".config", "aether", "custom", "demoapp")
	writeWriterTestFile(t, filepath.Join(app, "theme.conf"), customAppTemplate)
	writeWriterTestFile(t, filepath.Join(app, "config.json"),
		`{"template": "theme.conf", "destination": "`+env.dest+`"}`)
	if withHook {
		hook := "#!/bin/bash\ntouch \"" + tmp + "/started\"\ncp \"" + tmp + "/omarchy-done\" \"" + tmp + "/ran\"\nprintf 'post-apply.sh\\n' >> \"" + tmp + "/order.log\"\n"
		writeWriterTestFile(t, filepath.Join(app, "post-apply.sh"), hook)
	}
	return env
}

func customAppState(palette [16]string) *ThemeState {
	state := NewThemeState()
	state.SetPalette(palette)
	return state
}

func renderedCustomApp(state *ThemeState) string {
	vars := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	return template.ProcessTemplate(customAppTemplate, vars)
}

var customAppPaletteP = [16]string{
	"#0e1226", "#f2557a", "#8ee07a", "#f5c451", "#5b8cff", "#c070f0", "#40d0d0", "#d9def0",
	"#2a2f55", "#ff6b8f", "#a6f294", "#ffd36b", "#7aa2ff", "#d48cff", "#5ee6e6", "#f4f6ff",
}

var customAppPaletteQ = [16]string{
	"#101010", "#aa0000", "#00aa00", "#aaaa00", "#0000aa", "#aa00aa", "#00aaaa", "#cccccc",
	"#202020", "#ff0000", "#00ff00", "#ffff00", "#0000ff", "#ff00ff", "#00ffff", "#ffffff",
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s does not exist after 2 seconds", path)
}

func assertNoFileAfter(t *testing.T, path string) {
	t.Helper()
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("%s exists: %v", path, err)
	}
}

// AC-O.35
func TestApplyRendersCustomAppOnOmarchy(t *testing.T) {
	env := setupCustomAppEnv(t, false)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	for _, palette := range [][16]string{customAppPaletteP, customAppPaletteQ} {
		state := customAppState(palette)
		if _, err := writer.ApplyTheme(state, Settings{}); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(env.dest)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("destination is not a symlink: %v, %v", info, err)
		}
		resolved, err := filepath.EvalSymlinks(env.dest)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(platform.ThemeDir(), "demoapp-theme.conf"); resolved != want {
			t.Errorf("destination resolves to %s, want %s", resolved, want)
		}
		got, _ := os.ReadFile(resolved)
		if want := renderedCustomApp(state); string(got) != want {
			t.Errorf("rendered = %q, want %q", got, want)
		}
		if !strings.Contains(string(got), "red="+palette[1]) {
			t.Errorf("rendered file has no red=%s: %q", palette[1], got)
		}
	}
}

// AC-O.36
func TestCustomAppFileExistsWhenOmarchyActivates(t *testing.T) {
	env := setupCustomAppEnv(t, false)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	state := customAppState(customAppPaletteP)
	if _, err := writer.ApplyTheme(state, Settings{}); err != nil {
		t.Fatal(err)
	}
	assertWriterTestFile(t, filepath.Join(env.tmp, "at-set"), renderedCustomApp(state))
}

// AC-O.37
func TestCustomAppInstallFailureStartsNoHook(t *testing.T) {
	env := setupCustomAppEnv(t, true)
	writeWriterTestFile(t, env.dest, "user config\n")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	result, err := writer.ApplyTheme(customAppState(customAppPaletteP), Settings{})
	if err == nil || !strings.Contains(err.Error(), "demoapp") || !strings.Contains(err.Error(), env.dest) {
		t.Fatalf("error = %v, want demoapp and %s", err, env.dest)
	}
	if result == nil || result.Success {
		t.Fatalf("result = %+v, want Success false", result)
	}
	assertWriterTestFile(t, env.dest, "user config\n")
	log, _ := os.ReadFile(filepath.Join(env.tmp, "order.log"))
	if !strings.Contains(string(log), "omarchy theme set aether") {
		t.Fatalf("omarchy did not get theme set aether: %q", log)
	}
	assertNoFileAfter(t, filepath.Join(env.tmp, "started"))
}

// AC-O.38
func TestPostApplyStartsAfterActivation(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		env := setupCustomAppEnv(t, true)
		writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
		if _, err := writer.ApplyTheme(customAppState(customAppPaletteP), Settings{}); err != nil {
			t.Fatal(err)
		}
		waitForFile(t, filepath.Join(env.tmp, "ran"))
		waitForFile(t, filepath.Join(env.tmp, "order.log"))
		deadline := time.Now().Add(2 * time.Second)
		var log []byte
		for time.Now().Before(deadline) {
			log, _ = os.ReadFile(filepath.Join(env.tmp, "order.log"))
			if strings.Contains(string(log), "post-apply.sh") {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		lines := strings.Split(strings.TrimSpace(string(log)), "\n")
		t.Logf("order.log:\n%s", log)
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "omarchy theme set aether dest=bg=#0e1226|") || lines[1] != "post-apply.sh" {
			t.Fatalf("order.log = %q; want the omarchy line with the rendered file, then post-apply.sh", log)
		}
	})
	t.Run("failed activation", func(t *testing.T) {
		env := setupCustomAppEnv(t, true)
		t.Setenv("OMARCHY_FAIL", "1")
		writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
		if _, err := writer.ApplyTheme(customAppState(customAppPaletteP), Settings{}); err == nil {
			t.Fatal("ApplyTheme() succeeded with a failing omarchy")
		}
		if _, err := os.Stat(filepath.Join(env.tmp, "omarchy-done")); !os.IsNotExist(err) {
			t.Fatalf("omarchy-done exists: %v", err)
		}
		log, _ := os.ReadFile(filepath.Join(env.tmp, "order.log"))
		t.Logf("order.log:\n%s", log)
		assertNoFileAfter(t, filepath.Join(env.tmp, "started"))
	})
}

// A save to a named theme folder runs the custom app too.
func TestSaveRunsCustomApp(t *testing.T) {
	env := setupCustomAppEnv(t, true)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	if _, err := writer.SaveAndApplyOmarchyTheme(customAppState(customAppPaletteP), Settings{}, "saved"); err != nil {
		t.Fatal(err)
	}
	waitForFile(t, filepath.Join(env.tmp, "ran"))
}

// An export writes the bundle only.
func TestExportRunsNoCustomApp(t *testing.T) {
	env := setupCustomAppEnv(t, true)
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	if err := writer.GenerateOmarchyV4Only(customAppState(customAppPaletteP), Settings{}, filepath.Join(env.tmp, "export")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(env.dest); !os.IsNotExist(err) {
		t.Fatalf("export rendered the custom app: %v", err)
	}
	assertNoFileAfter(t, filepath.Join(env.tmp, "started"))
}

// AC-O.40
func TestCustomOverrideStillUsedForBundleAndGenerateOnly(t *testing.T) {
	env := setupCustomAppEnv(t, false)
	custom := filepath.Join(env.home, ".config", "aether", "custom")
	writeWriterTestFile(t, filepath.Join(custom, "kitty.conf"), "custom fg {foreground}\nbg {background}\n")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	state := customAppState(customAppPaletteP)
	state.AppOverrides["kitty"] = map[string]string{"foreground": "#fab387"}
	out := filepath.Join(env.tmp, "bundle")
	if err := writer.GenerateOmarchyV4Only(state, Settings{}, out); err != nil {
		t.Fatal(err)
	}
	assertWriterTestFile(t, filepath.Join(out, "kitty.conf"), "custom fg #fab387\nbg #0e1226\n")
}
