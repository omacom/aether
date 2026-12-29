package main

// End to end through the App methods, with a temporary HOME, a fake omarchy and
// a fake theme.toml reader. Requests go through JSON as the frontend sends them.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aether/internal/blueprint"
	"aether/internal/events"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"
	"aether/ipc"
)

const twoModeToml = `# Keep this comment.
[theme]
mode = "dark"

[dark.colors]
background = "#1a1b26"
foreground = "#a9b1d6"
accent = "#7aa2f7"

[light.colors]
background = "#eff1f5"
foreground = "#4c4f69"
accent = "#1e66f5"

[hyprland]
rounding = 8

[windows.frame]
image = "frame.png"

[neovim]
plugin = "folke/tokyonight.nvim"
colorscheme = "tokyonight"
`

// TestThemeUnpackHelper is the fake omarchy-theme-unpack --json.
func TestThemeUnpackHelper(t *testing.T) {
	file := os.Getenv("AETHER_TEST_UNPACK")
	if file == "" {
		t.Skip("only as the fake omarchy-theme-unpack")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		os.Exit(1)
	}
	parsed, err := omarchy.ParseThemeFile(string(data), "")
	if err != nil {
		os.Exit(1)
	}
	slots := []string{
		"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
		"muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
	}
	long := strings.NewReplacer("_bg", "_background", "_fg", "_foreground")
	modes := map[string]any{}
	for mode, palette := range parsed.Palettes {
		colors := map[string]string{}
		for key, value := range palette.Extended {
			colors[long.Replace(key)] = value
		}
		for key, value := range palette.Native {
			colors[key] = value
		}
		for i, key := range slots {
			colors[key] = palette.Colors[i]
		}
		modes[mode] = map[string]any{"palette": colors}
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"modes": modes})
	os.Exit(0)
}

// themeTomlEnv is a machine whose Omarchy reads theme.toml, unless older.
func themeTomlEnv(t *testing.T, older bool) string {
	t.Helper()
	home := t.TempDir()
	bin := filepath.Join(home, "bin")
	t.Setenv("HOME", home)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "AETHER_EXTRA_THEME_DIRS", "HYPRLAND_INSTANCE_SIGNATURE"} {
		t.Setenv(name, "")
	}
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(home, "run"))
	t.Setenv("OMARCHY_PATH", filepath.Join(home, "omarchy"))
	t.Setenv("OMARCHY_PACKAGED_THEMES_PATH", filepath.Join(home, "packaged"))
	t.Setenv("PATH", bin)
	script := "#!/bin/bash\nif [[ $1 == \"theme\" && $2 == \"set\" && -e $HOME/fail ]]; then exit 1; fi\n"
	writeThemeFile(t, filepath.Join(bin, "omarchy"), script)
	if !older {
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		writeThemeFile(t, filepath.Join(bin, "omarchy-theme-unpack"),
			"#!/bin/bash\nAETHER_TEST_UNPACK=\"$2\" exec '"+self+"' -test.run='^TestThemeUnpackHelper$'\n")
	}
	return home
}

func writeThemeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readThemeFileText(t *testing.T, path ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// picture is a small image that keeps text readable. A write takes no
// wallpaper without image content.
func picture(text string) string { return "GIF89a\x01\x01\x01\x01   " + text }

func installTheme(t *testing.T, name, toml string) string {
	t.Helper()
	dir := filepath.Join(omarchy.UserThemesDir(), name)
	writeThemeFile(t, filepath.Join(dir, "theme.toml"), toml)
	writeThemeFile(t, filepath.Join(dir, "cursors", "left_ptr"), "cursor")
	writeThemeFile(t, filepath.Join(dir, "frame.png"), "frame")
	writeThemeFile(t, filepath.Join(dir, "backgrounds", "dark", "night.png"), picture("night"))
	writeThemeFile(t, filepath.Join(dir, "backgrounds", "light", "day.png"), picture("day"))
	return dir
}

// editor is the request fields as the frontend holds them after a load.
func editor(t *testing.T, app *App, name string) map[string]any {
	t.Helper()
	doc, err := app.LoadThemeForEditing(name)
	if err != nil {
		t.Fatal(err)
	}
	palette := func(mode string) map[string]any {
		p := doc.Palettes[mode]
		var paths []string
		for _, wallpaper := range p.Wallpapers {
			paths = append(paths, wallpaper.Path)
		}
		main := ""
		if len(paths) > 0 {
			main, paths = paths[0], paths[1:]
		}
		return map[string]any{
			"lightMode": mode == "light", "palette": p.Palette, "basePalette": p.Palette,
			"extendedColors": p.ExtendedColors, "nativeColors": p.NativeColors,
			"wallpaperPath": main, "additionalImages": paths,
		}
	}
	request := palette(doc.ShownMode)
	for _, mode := range doc.Modes {
		if mode != doc.ShownMode {
			request["otherMode"] = palette(mode)
		}
	}
	request["source"], request["look"] = doc.Source, doc.Look
	// Into the JSON types, so that an edit is a plain map write.
	return jsonAs[map[string]any](t, request)
}

func jsonAs[T any](t *testing.T, value any) T {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func setSlot(palette any, slot int, hex string) {
	palette.(map[string]any)["palette"].([]any)[slot] = hex
}

func saveAs(t *testing.T, app *App, request map[string]any, name string) *theme.ApplyResult {
	t.Helper()
	request["name"] = name
	result, err := app.SaveAndApplyTheme(jsonAs[SaveAndApplyThemeRequest](t, request))
	if err != nil || !result.Success {
		t.Fatalf("save %s: %+v, %v", name, result, err)
	}
	return result
}

func refusalCode(t *testing.T, err error) string {
	t.Helper()
	var cause omarchy.ThemeFileError
	data := marshalBindingError(fmt.Errorf("wrapped: %w", err))
	if data == nil {
		return ""
	}
	if err := json.Unmarshal(data, &cause); err != nil {
		t.Fatal(err)
	}
	return cause.Code
}

func TestThemeTomlEditSaveReopen(t *testing.T) {
	themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()

	request := editor(t, app, "hand")
	setSlot(request, 4, "#123456")
	setSlot(request["otherMode"], 4, "#654321")
	request["look"].(map[string]any)["both"].(map[string]any)["hyprland.gaps_in"] = map[string]any{"value": 7, "state": "ok"}
	request["name"] = "mine"
	plan, err := app.PlanThemeOutput(jsonAs[PlanThemeOutputRequest](t, request))
	if err != nil || plan.Format != theme.FormatThemeToml || plan.Folder != theme.FolderNew {
		t.Fatalf("plan: %+v, %v", plan, err)
	}

	result := saveAs(t, app, request, "mine")
	if result.Source == nil || result.Source.Name != "mine" {
		t.Fatalf("source of the save: %+v", result.Source)
	}
	written := readThemeFileText(t, result.ThemePath, "theme.toml")
	for _, want := range []string{"# Keep this comment.", "gaps_in = 7", "[neovim]", "[windows.frame]"} {
		if !strings.Contains(written, want) {
			t.Errorf("theme.toml lacks %q:\n%s", want, written)
		}
	}
	for _, file := range []string{"cursors/left_ptr", "frame.png", "backgrounds/dark/night.png", "backgrounds/light/day.png"} {
		readThemeFileText(t, result.ThemePath, file)
	}
	out, err := app.exportThemeTo(jsonAs[ExportThemeRequest](t, request), filepath.Join(os.Getenv("HOME"), "out"))
	if err != nil {
		t.Fatal(err)
	}
	if text := readThemeFileText(t, out.ThemePath, "theme.toml"); !strings.Contains(text, "#654321") || !strings.Contains(text, "gaps_in = 7") {
		t.Errorf("exported theme.toml:\n%s", text)
	}
	again, err := app.LoadThemeForEditing("mine")
	if err != nil {
		t.Fatal(err)
	}
	if again.Palettes["dark"].Palette[4] != "#123456" || again.Palettes["light"].Palette[4] != "#654321" {
		t.Errorf("reopened: dark %s, light %s", again.Palettes["dark"].Palette[4], again.Palettes["light"].Palette[4])
	}
	mode := filepath.Join(os.Getenv("HOME"), ".local", "state", "omarchy", "theme-mode")
	if got := readThemeFileText(t, mode); got != "dark\n" {
		t.Errorf("theme mode %q", got)
	}

	// A failed activation restores the folder and the light/dark choice.
	writeThemeFile(t, mode, "light\n")
	writeThemeFile(t, filepath.Join(os.Getenv("HOME"), "fail"), "")
	request = editor(t, app, "mine")
	setSlot(request, 4, "#abcdef")
	setSlot(request["otherMode"], 4, "#fedcba")
	request["name"], request["updateExisting"] = "mine", true
	_, err = app.SaveAndApplyTheme(jsonAs[SaveAndApplyThemeRequest](t, request))
	if err == nil || refusalCode(t, err) != omarchy.ErrActivation {
		t.Fatalf("failed apply: %v", err)
	}
	if got := readThemeFileText(t, result.ThemePath, "theme.toml"); got != written {
		t.Errorf("theme.toml after the failed apply:\n%s", got)
	}
	if got := readThemeFileText(t, mode); got != "light\n" {
		t.Errorf("theme mode after the failed apply %q", got)
	}
}

func TestThemeTomlRefusalsReachTheFrontend(t *testing.T) {
	themeTomlEnv(t, false)
	installTheme(t, "broken", "[colors]\nbackground = \n")
	_, err := NewApp().LoadThemeForEditing("broken")
	if err == nil || refusalCode(t, err) != omarchy.ErrDamaged {
		t.Fatalf("load of a damaged theme: %v", err)
	}
	if marshalBindingError(os.ErrNotExist) != nil {
		t.Error("other errors must keep the default cause")
	}
}

func TestThemeTomlRequestsGetNoMoreThanTheDiskGives(t *testing.T) {
	home := themeTomlEnv(t, false)
	clone := installTheme(t, "clone", twoModeToml)
	writeThemeFile(t, filepath.Join(clone, ".git", "HEAD"), "ref")
	secret := filepath.Join(home, "secret")
	writeThemeFile(t, secret, "secret")
	app := NewApp()

	for _, name := range []string{"../clone", ".git", "", "a/b"} {
		if _, err := app.LoadThemeForEditing(name); err == nil {
			t.Errorf("loaded %q", name)
		}
	}
	request := editor(t, app, "clone")
	source := request["source"].(map[string]any)
	if source["trusted"] != false || strings.Contains(source["toml"].(string), "neovim") {
		t.Fatalf("clone source: %v", source)
	}
	// The request claims trust, the plugins and a folder that is no theme.
	source["trusted"], source["toml"] = true, twoModeToml
	source["dirs"] = append(source["dirs"].([]any), home)
	result := saveAs(t, app, request, "copy")
	if text := readThemeFileText(t, result.ThemePath, "theme.toml"); strings.Contains(text, "neovim") {
		t.Errorf("an untrusted theme kept its plugins:\n%s", text)
	}
	if _, err := os.Stat(filepath.Join(result.ThemePath, "secret")); !os.IsNotExist(err) {
		t.Errorf("a file outside a theme was copied: %v", err)
	}

	for _, field := range []string{"wallpaperPath", "additionalImages", "otherMode"} {
		request := editor(t, app, "copy")
		switch field {
		case "wallpaperPath":
			request[field] = secret
		case "additionalImages":
			request[field] = []any{secret}
		default:
			request[field].(map[string]any)["wallpaperPath"] = secret
		}
		request["name"] = "stolen"
		// An additional image does not stop a write. The write leaves it out.
		if field == "additionalImages" {
			request["name"] = "left-out"
			saved, err := app.SaveAndApplyTheme(jsonAs[SaveAndApplyThemeRequest](t, request))
			if err != nil {
				t.Fatalf("%s: %v", field, err)
			}
			applied, err := app.ApplyTheme(jsonAs[ApplyThemeRequest](t, request))
			if err != nil {
				t.Fatalf("%s: %v", field, err)
			}
			exported, err := app.exportThemeTo(jsonAs[ExportThemeRequest](t, request), filepath.Join(home, "extra"))
			if err != nil {
				t.Fatalf("%s: %v", field, err)
			}
			for _, result := range []*theme.ApplyResult{saved, applied, exported} {
				if !slices.Equal(result.Unusable, []string{secret}) {
					t.Errorf("%s: unusable = %v", field, result.Unusable)
				}
				// The file can be in backgrounds/ or in the folder of a mode.
				for _, file := range filesWithText(t, result.ThemePath, "secret") {
					t.Errorf("%s: copied a file that is no image: %s", field, file)
				}
			}
			continue
		}
		if _, err := app.SaveAndApplyTheme(jsonAs[SaveAndApplyThemeRequest](t, request)); err == nil {
			t.Errorf("%s: copied a file that is no image", field)
		}
		if _, err := app.ApplyTheme(jsonAs[ApplyThemeRequest](t, request)); err == nil {
			t.Errorf("%s: applied a file that is no image", field)
		}
		if _, err := app.exportThemeTo(jsonAs[ExportThemeRequest](t, request), filepath.Join(home, "out")); err == nil {
			t.Errorf("%s: exported a file that is no image", field)
		}
	}
}

// filesWithText returns the files under dir that hold exactly text.
func filesWithText(t *testing.T, dir, text string) []string {
	t.Helper()
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if string(data) == text {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestThemeTomlBlueprintRoundTrip(t *testing.T) {
	themeTomlEnv(t, false)
	dir := installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	setSlot(request["otherMode"], 4, "#654321")
	request["name"] = "Kept"
	if err := app.SaveBlueprint(jsonAs[SaveBlueprintRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	listed := func() map[string]any {
		t.Helper()
		all, err := app.ListBlueprints()
		if err != nil || len(all) != 1 {
			t.Fatalf("list: %v, %v", all, err)
		}
		return jsonAs[map[string]any](t, all[0])
	}
	entry := listed()
	source := entry["source"].(map[string]any)
	if source["trusted"] != true || !strings.Contains(source["toml"].(string), "[neovim]") ||
		len(entry["missing"].([]any)) != 0 || entry["hasFrame"] != true || entry["otherMode"] == nil || entry["look"] == nil {
		t.Fatalf("listed blueprint: %v", entry)
	}

	// Loaded and applied, it brings back the theme's own files.
	result, err := app.ApplyBlueprint("Kept")
	if err != nil || !result.Success {
		t.Fatalf("apply: %+v, %v", result, err)
	}
	for _, file := range []string{"cursors/left_ptr", "frame.png", "backgrounds/light/day.png"} {
		readThemeFileText(t, platform.OmarchyThemeDir(), file)
	}
	if text := readThemeFileText(t, platform.OmarchyThemeDir(), "theme.toml"); !strings.Contains(text, "[neovim]") || !strings.Contains(text, "#654321") {
		t.Errorf("applied theme.toml:\n%s", text)
	}
	if result.Source.Name != "hand" {
		t.Errorf("a plain apply renamed the source to %q", result.Source.Name)
	}

	// Another plugin in the installed theme: the blueprint's does not come back.
	writeThemeFile(t, filepath.Join(dir, "theme.toml"), strings.Replace(twoModeToml, "folke/tokyonight.nvim", "other/plugin", 1))
	if err := app.LoadBlueprint("Kept"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(app.state.Source.Toml, "neovim") || !slices.Contains(app.state.Source.LeftOut, "neovim") {
		t.Errorf("source after the theme changed: %+v", app.state.Source)
	}

	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	entry = listed()
	var missing []string
	for _, file := range entry["missing"].([]any) {
		missing = append(missing, file.(string))
	}
	if !slices.Contains(missing, "cursors/left_ptr") || !slices.Contains(missing, "frame.png") {
		t.Errorf("missing files: %v", missing)
	}
}

// A blueprint from a URL names neither files nor an installed theme.
func TestThemeTomlRemoteImportTakesNoLocalFiles(t *testing.T) {
	themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	request["name"] = "Sent"
	if err := app.SaveBlueprint(jsonAs[SaveBlueprintRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	saved, err := app.blueprints.FindByName("Sent")
	if err != nil {
		t.Fatal(err)
	}
	// The download cache has the file, so the import needs no network. The file
	// name is the one of wallpaper.DownloadToCache.
	const url = "https://example.com/remote.json"
	sum := sha256.Sum256([]byte(url))
	writeThemeFile(t, filepath.Join(platform.CacheDir(), "web-imports", hex.EncodeToString(sum[:8])+".json"), readThemeFileText(t, saved.Path))

	bp, err := blueprint.ImportFromURL(url)
	if err != nil {
		t.Fatal(err)
	}
	if bp.Source == nil || bp.Source.Name != "" || len(bp.Source.Dirs) != 0 || bp.Palette.Wallpaper != "" ||
		bp.OtherMode == nil || bp.OtherMode.WallpaperPath != "" {
		t.Fatalf("imported: source %+v, other %+v, wallpaper %q", bp.Source, bp.OtherMode, bp.Palette.Wallpaper)
	}
}

func TestThemeTomlColorImport(t *testing.T) {
	home := themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	if err := app.SyncState(jsonAs[SyncStateRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	app.state.LightMode, app.state.OtherMode.LightMode = true, false
	file := filepath.Join(home, "other.toml")
	writeThemeFile(t, file, strings.ReplaceAll(twoModeToml, "#1e66f5", "#010203"))
	result, err := app.importFile(file, "toml")
	if err != nil {
		t.Fatal(err)
	}
	if !result.FromThemeToml || !result.LightMode || result.ExtendedColors["accent"] != "#010203" || result.Source != nil {
		t.Fatalf("result: %+v", result)
	}
	if app.state.Source == nil || app.state.OtherMode == nil || app.state.Look == nil {
		t.Error("a color import dropped the open theme")
	}
}

func TestThemeTomlOverIPC(t *testing.T) {
	themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	if err := app.SyncState(jsonAs[SyncStateRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	if state := app.GetInitialState(); state.Source == nil || state.OtherMode == nil || state.Look == nil {
		t.Fatalf("initial state: %+v", state.ThemeFileFields)
	}
	var payload map[string]interface{}
	events.SetEmitter(func(_ string, data any) { payload, _ = data.(map[string]interface{}) })
	t.Cleanup(func() { events.SetEmitter(nil) })
	app.ctx = context.Background()

	dark, light := app.state.Palette, slices.Clone(app.state.OtherMode.Palette)
	if resp := app.HandleIPC(ipc.Request{Cmd: "toggle-light-mode"}); !resp.OK {
		t.Fatal(resp.Error)
	}
	if !app.state.LightMode || !slices.Equal(app.state.Palette[:], light) || !slices.Equal(app.state.OtherMode.Palette, dark[:]) ||
		!strings.HasSuffix(app.state.WallpaperPath, "day.png") {
		t.Fatalf("toggle: light %v, %v, %q", app.state.LightMode, app.state.Palette, app.state.WallpaperPath)
	}
	if payload["source"] != nil || payload["otherMode"] != nil || payload["look"] != nil {
		t.Errorf("a toggle must not replace the frontend's theme: %v", payload)
	}

	request["name"] = "Kept"
	if err := app.SaveBlueprint(jsonAs[SaveBlueprintRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	app.ResetState()
	if resp := app.HandleIPC(ipc.Request{Cmd: "load-blueprint", Name: "Kept"}); !resp.OK {
		t.Fatal(resp.Error)
	}
	if payload["source"] == nil || payload["otherMode"] == nil || payload["look"] == nil {
		t.Errorf("load-blueprint payload: %v", payload)
	}
	if resp := app.HandleIPC(ipc.Request{Cmd: "apply"}); !resp.OK {
		t.Fatal(resp.Error)
	}
	if text := readThemeFileText(t, platform.OmarchyThemeDir(), "theme.toml"); !strings.Contains(text, "[light.colors]") {
		t.Errorf("IPC apply lost the second palette:\n%s", text)
	}
}

func TestThemeTomlOnOlderOmarchy(t *testing.T) {
	themeTomlEnv(t, true)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	setSlot(request, 4, "#123456")
	request["name"] = "mine"
	plan, err := app.PlanThemeOutput(jsonAs[PlanThemeOutputRequest](t, request))
	if err != nil || !plan.NeedsNewer || plan.Format != theme.FormatThemeToml {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	result := saveAs(t, app, request, "mine")
	if colors := readThemeFileText(t, result.ThemePath, "colors.toml"); !strings.Contains(colors, "#123456") {
		t.Errorf("colors.toml lacks the edit:\n%s", colors)
	}
	if text := readThemeFileText(t, result.ThemePath, "theme.toml"); !strings.Contains(text, "#123456") || !strings.Contains(text, "[light.colors]") {
		t.Errorf("theme.toml:\n%s", text)
	}
}

// What a remote apply ignores is told to the person who ran it, and it keeps
// the theme's [neovim] with the saved colorscheme choice.
func TestThemeTomlOverIPCNoticesAndNeovim(t *testing.T) {
	themeTomlEnv(t, false)
	installTheme(t, "hand", twoModeToml)
	app := NewApp()
	request := editor(t, app, "hand")
	request["source"].(map[string]any)["neovimChanged"] = true
	request["appOverrides"] = map[string]any{"kitty": map[string]any{"background": "#000000"}}
	if err := app.SyncState(jsonAs[SyncStateRequest](t, request)); err != nil {
		t.Fatal(err)
	}
	presets, err := os.ReadFile(filepath.Join("frontend", "src", "lib", "constants", "neovim-presets.ts"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(presets), "name: 'Gruvbox'")
	_, rest, _ = strings.Cut(rest, "config: `")
	preset, _, _ := strings.Cut(rest, "`")
	if err := app.SaveSettings(map[string]interface{}{"selectedNeovimConfig": strings.ReplaceAll(preset, `\t`, "\t")}); err != nil {
		t.Fatal(err)
	}

	response := app.HandleIPC(ipc.Request{Cmd: "apply"})
	if !response.OK || !slices.ContainsFunc(response.Notices, func(line string) bool { return strings.Contains(line, "ignore these app colors: kitty") }) {
		t.Fatalf("apply: %+v", response)
	}
	if text := readThemeFileText(t, platform.OmarchyThemeDir(), "theme.toml"); !strings.Contains(text, "gruvbox") {
		t.Errorf("the saved colorscheme is not in [neovim]:\n%s", text)
	}
}

func TestThemeTomlLoadBlueprintWithoutItsPictures(t *testing.T) {
	home := themeTomlEnv(t, false)
	wallpaper := filepath.Join(home, "gone.png")
	app := NewApp()
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#101010"
	}
	err := app.SaveBlueprint(SaveBlueprintRequest{Name: "Plain", Palette: colors, AdditionalImages: []string{wallpaper}})
	if err != nil {
		t.Fatal(err)
	}
	response := app.HandleIPC(ipc.Request{Cmd: "load-blueprint", Name: "Plain"})
	if !response.OK || len(app.state.AdditionalImages) != 0 ||
		!slices.ContainsFunc(response.Notices, func(line string) bool { return strings.Contains(line, "gone.png") }) {
		t.Fatalf("load: %+v, images %v", response, app.state.AdditionalImages)
	}
}
