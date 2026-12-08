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
