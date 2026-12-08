package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/ipc"
)

func TestAppIPCEndToEndWorkflow(t *testing.T) {
	dir := t.TempDir()
	initial := `# Heavy Cream
mode = "light"

background = "#f5e2b9"
dark_background = "#ebd39f"
darker_background = "#dec185"
lighter_background = "#fbefd2"
foreground = "#413a30"
accent = "#9b6d00"
selection = "#f3c460"
muted = "#8e7f68"
red = "#ce0000"
green = "#637d00"
blue = "#33699e"
`
	colorsPath := filepath.Join(dir, "colors.toml")
	if err := os.WriteFile(colorsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()

	openParams, _ := json.Marshal(map[string]string{"theme": dir})
	resp := app.HandleIPC(ipc.Request{Cmd: "open_theme", Params: openParams})
	if !resp.OK {
		t.Fatalf("open_theme failed: %s", resp.Error)
	}

	shiftParams, _ := json.Marshal(map[string]interface{}{
		"group":        "surfaces",
		"lightness":    0.03,
		"chroma_scale": -0.35,
	})
	resp = app.HandleIPC(ipc.Request{Cmd: "shift_colors", Params: shiftParams})
	if !resp.OK {
		t.Fatalf("shift_colors failed: %s", resp.Error)
	}

	var shifted EditorSnapshot
	if err := json.Unmarshal(resp.Data, &shifted); err != nil {
		t.Fatal(err)
	}
	if !shifted.Dirty {
		t.Fatalf("expected dirty state after shift")
	}
	if shifted.Colors["background"] == "#f5e2b9" {
		t.Fatalf("expected shifted background")
	}
	if shifted.Colors["red"] != "#ce0000" {
		t.Fatalf("expected ANSI red untouched, got %s", shifted.Colors["red"])
	}

	variantParams, _ := json.Marshal(map[string]interface{}{
		"variants": []map[string]interface{}{
			{"name": "W1", "description": "Subtle cream", "colors": map[string]string{"background": "#f7ecd4", "dark_background": "#efe2c3"}},
			{"name": "W2", "description": "Near milk", "colors": map[string]string{"background": "#faf3e2", "dark_background": "#f3e9d1"}},
		},
		"select": "W1",
	})
	resp = app.HandleIPC(ipc.Request{Cmd: "push_variants", Params: variantParams})
	if !resp.OK {
		t.Fatalf("push_variants failed: %s", resp.Error)
	}

	var withVariants EditorSnapshot
	if err := json.Unmarshal(resp.Data, &withVariants); err != nil {
		t.Fatal(err)
	}
	if withVariants.ActiveVariant != "W1" || withVariants.Colors["background"] != "#f7ecd4" {
		t.Fatalf("expected W1 selected with #f7ecd4, got active=%q bg=%s", withVariants.ActiveVariant, withVariants.Colors["background"])
	}
	if len(withVariants.Variants) != 3 {
		t.Fatalf("expected Original + W1 + W2 (3 variants), got %d", len(withVariants.Variants))
	}

	saveParams, _ := json.Marshal(map[string]interface{}{
		"archive_backup": true,
		"apply":          false,
	})
	resp = app.HandleIPC(ipc.Request{Cmd: "save_theme", Params: saveParams})
	if !resp.OK {
		t.Fatalf("save_theme failed: %s", resp.Error)
	}

	raw, err := os.ReadFile(colorsPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	if !strings.Contains(got, "# Heavy Cream") || !strings.Contains(got, `background = "#f7ecd4"`) {
		t.Fatalf("saved colors.toml unexpected:\n%s", got)
	}
}

func TestAppIPCOverridesAndExtraction(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", "")
	tplDir := filepath.Join(home, ".config", "omarchy", "themed")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "kitty.conf.tpl"), []byte("background {{ background }}\naccent {{ accent }}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	colorsPath := filepath.Join(dir, "colors.toml")
	if err := os.WriteFile(colorsPath, []byte("mode = \"light\"\nbackground = \"#f5e2b9\"\nforeground = \"#413a30\"\naccent = \"#9b6d00\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "neovim.lua"), []byte("-- mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	call := func(cmd string, params interface{}) ipc.Response {
		raw, _ := json.Marshal(params)
		return app.HandleIPC(ipc.Request{Cmd: cmd, Params: raw})
	}
	if resp := call("open_theme", map[string]string{"theme": dir}); !resp.OK {
		t.Fatalf("open_theme: %s", resp.Error)
	}
	if resp := call("set_app_overrides", map[string]interface{}{"app": "neovim", "colors": map[string]string{"background": "#000000"}}); resp.OK {
		t.Fatal("override of a hand-written neovim.lua was accepted")
	}
	resp := call("set_app_overrides", map[string]interface{}{"app": "kitty", "colors": map[string]string{"background": "#101010"}})
	if !resp.OK {
		t.Fatalf("set_app_overrides: %s", resp.Error)
	}
	var snap EditorSnapshot
	_ = json.Unmarshal(resp.Data, &snap)
	if !snap.Dirty || snap.AppOverrides["kitty"]["background"] != "#101010" {
		t.Fatalf("override not recorded: dirty=%v %v", snap.Dirty, snap.AppOverrides)
	}

	if resp := call("save_theme", map[string]interface{}{}); !resp.OK {
		t.Fatalf("save_theme: %s", resp.Error)
	}
	kitty, err := os.ReadFile(filepath.Join(dir, "kitty.conf"))
	if err != nil || !strings.Contains(string(kitty), "background #101010") || !strings.Contains(string(kitty), "accent #9b6d00") {
		t.Fatalf("kitty.conf = %q, %v", kitty, err)
	}
	if mine, _ := os.ReadFile(filepath.Join(dir, "neovim.lua")); string(mine) != "-- mine\n" {
		t.Fatalf("hand-written neovim.lua changed: %q", mine)
	}
	if toml, _ := os.ReadFile(colorsPath); !strings.Contains(string(toml), `background = "#f5e2b9"`) {
		t.Fatalf("palette background changed by an app override:\n%s", toml)
	}

	wall := writeStripes(t)
	resp = call("extract_from_wallpaper", map[string]interface{}{"path": wall, "mode": "pastel"})
	if !resp.OK {
		t.Fatalf("extract_from_wallpaper: %s", resp.Error)
	}
	_ = json.Unmarshal(resp.Data, &snap)
	if snap.ActiveVariant != "Wall · pastel" || snap.Mode != "light" {
		t.Fatalf("variant = %q mode = %q", snap.ActiveVariant, snap.Mode)
	}
}
