package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aether/cli"
	"aether/internal/blueprint"
	"aether/internal/omarchy"
	"aether/internal/pending"
)

// AC-O.39: custom apps run on each native apply and on no export.

type customAppsEnv struct {
	home, tmp, dest string
}

func setupCustomAppsEnv(t *testing.T) customAppsEnv {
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
	} {
		path := filepath.Join(home, dir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv(key, path)
	}
	t.Setenv("AETHER_EXTRA_THEME_DIRS", "")
	t.Setenv("OMARCHY_THEME_SKIP_BACKGROUND", "")

	tmp := t.TempDir()
	env := customAppsEnv{home: home, tmp: tmp, dest: filepath.Join(tmp, "demoapp", "colors.conf")}
	fakeBin := filepath.Join(home, "bin")
	if err := os.MkdirAll(fakeBin, 0o755); err != nil {
		t.Fatal(err)
	}
	fake := "#!/bin/sh\nif [ \"$1 $2\" = \"theme set\" ]; then\n  printf done > \"" + tmp + "/omarchy-done\"\nfi\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "omarchy"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin+":/usr/bin:/bin")

	app := filepath.Join(home, ".config", "aether", "custom", "demoapp")
	files := map[string]string{
		"theme.conf":    "bg={background}\nred={red}\n",
		"config.json":   `{"template": "theme.conf", "destination": "` + env.dest + `"}`,
		"post-apply.sh": "#!/bin/bash\ntouch \"" + tmp + "/started\"\ncp \"" + tmp + "/omarchy-done\" \"" + tmp + "/ran\"\n",
	}
	for name, content := range files {
		if err := os.MkdirAll(app, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(app, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return env
}

// reset deletes the files in tmp and the destination before each run.
func (e customAppsEnv) reset(t *testing.T) {
	t.Helper()
	for _, name := range []string{"started", "ran", "omarchy-done"} {
		os.Remove(filepath.Join(e.tmp, name))
	}
	os.Remove(e.dest)
}

func (e customAppsEnv) expectRan(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(e.tmp, "ran")); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(e.tmp, "ran")); err != nil {
		t.Fatalf("post-apply.sh did not run: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(e.dest)
	if err != nil {
		t.Fatalf("destination does not resolve: %v", err)
	}
	want := filepath.Join(e.home, ".config", "aether", "theme", "demoapp-theme.conf")
	if resolved != want {
		t.Errorf("destination resolves to %s, want %s", resolved, want)
	}
	data, _ := os.ReadFile(e.dest)
	if !strings.HasPrefix(string(data), "bg=#") {
		t.Errorf("destination holds %q", data)
	}
}

func (e customAppsEnv) expectNotRun(t *testing.T) {
	t.Helper()
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(filepath.Join(e.tmp, "started")); !os.IsNotExist(err) {
		t.Fatalf("post-apply.sh started: %v", err)
	}
	if _, err := os.Lstat(e.dest); !os.IsNotExist(err) {
		t.Fatalf("destination exists: %v", err)
	}
}

func testPalette() []string {
	return []string{
		"#0e1226", "#f2557a", "#8ee07a", "#f5c451", "#5b8cff", "#c070f0", "#40d0d0", "#d9def0",
		"#2a2f55", "#ff6b8f", "#a6f294", "#ffd36b", "#7aa2ff", "#d48cff", "#5ee6e6", "#f4f6ff",
	}
}

func TestCustomAppsRunOnAppApplyMethods(t *testing.T) {
	env := setupCustomAppsEnv(t)
	app := NewApp()

	t.Run("ApplyTheme", func(t *testing.T) {
		env.reset(t)
		if _, err := app.ApplyTheme(ApplyThemeRequest{Palette: testPalette()}); err != nil {
			t.Fatal(err)
		}
		env.expectRan(t)
	})
	t.Run("SaveAndApplyTheme", func(t *testing.T) {
		env.reset(t)
		if _, err := app.SaveAndApplyTheme(SaveAndApplyThemeRequest{Name: "demo-save", Palette: testPalette()}); err != nil {
			t.Fatal(err)
		}
		env.expectRan(t)
	})
	t.Run("ConfirmExternalImport as_omarchy_theme", func(t *testing.T) {
		env.reset(t)
		colors := filepath.Join(env.tmp, "colors.toml")
		var content strings.Builder
		for i, c := range testPalette() {
			fmt.Fprintf(&content, "color%d = \"%s\"\n", i, c)
		}
		if err := os.WriteFile(colors, []byte(content.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		const url = "aether://apply?as_omarchy_theme=demo"
		app.pending.curr = &pending.Import{SourceURL: url, ColorsToml: colors, OmarchyThemeName: "demo"}
		if _, err := app.ConfirmExternalImport(url); err != nil {
			t.Fatal(err)
		}
		env.expectRan(t)
	})
}

func TestCustomAppsDoNotRunOnExportOrSystemThemeApply(t *testing.T) {
	env := setupCustomAppsEnv(t)
	app := NewApp()

	t.Run("exportThemeTo", func(t *testing.T) {
		env.reset(t)
		if _, err := app.exportThemeTo(ExportThemeRequest{Name: "demo-export", Palette: testPalette()}, filepath.Join(env.tmp, "out")); err != nil {
			t.Fatal(err)
		}
		env.expectNotRun(t)
	})
	t.Run("ApplyOmarchyThemeByName", func(t *testing.T) {
		env.reset(t)
		if err := os.MkdirAll(filepath.Join(omarchy.UserThemesDir(), "sys"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := app.ApplyOmarchyThemeByName("sys"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(env.tmp, "omarchy-done")); err != nil {
			t.Fatalf("omarchy did not get theme set: %v", err)
		}
		env.expectNotRun(t)
	})
}

func TestCustomAppsRunOnCLIApply(t *testing.T) {
	env := setupCustomAppsEnv(t)
	wall := goldenWallpaper(t)

	t.Run("--generate", func(t *testing.T) {
		env.reset(t)
		if code := cli.Run([]string{"--generate", wall}, EmbeddedTemplates); code != 0 {
			t.Fatalf("--generate exit code = %d", code)
		}
		env.expectRan(t)
	})
	t.Run("--generate --no-apply", func(t *testing.T) {
		env.reset(t)
		out := filepath.Join(env.tmp, "gen")
		if code := cli.Run([]string{"--generate", wall, "--no-apply", "--output", out}, EmbeddedTemplates); code != 0 {
			t.Fatalf("--generate --no-apply exit code = %d", code)
		}
		env.expectNotRun(t)
	})
	t.Run("--apply-blueprint", func(t *testing.T) {
		env.reset(t)
		bp := blueprint.Blueprint{Name: "demo-bp", Palette: blueprint.PaletteData{Colors: testPalette()}, Timestamp: 1}
		if err := blueprint.NewService().Save("demo-bp", bp); err != nil {
			t.Fatal(err)
		}
		if code := cli.Run([]string{"--apply-blueprint", "demo-bp"}, EmbeddedTemplates); code != 0 {
			t.Fatalf("--apply-blueprint exit code = %d", code)
		}
		env.expectRan(t)
	})
}

// AC-O.40: a custom hyprland.conf changes the --generate --no-apply output.
func TestCustomOverrideChangesGenerateNoApply(t *testing.T) {
	env := setupCustomAppsEnv(t)
	custom := filepath.Join(env.home, ".config", "aether", "custom", "hyprland.conf")
	if err := os.WriteFile(custom, []byte("custom-bg = {background}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(env.tmp, "gen")
	if code := cli.Run([]string{"--generate", goldenWallpaper(t), "--no-apply", "--output", out}, EmbeddedTemplates); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	data, err := os.ReadFile(filepath.Join(out, "hyprland.conf"))
	if err != nil || !strings.HasPrefix(string(data), "custom-bg = #") {
		t.Fatalf("hyprland.conf = %q, %v; want the rendered custom file", data, err)
	}
}
