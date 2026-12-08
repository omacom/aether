package omarchy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const kittyTpl = "foreground {{ foreground }}\nbackground {{ background }}\nselection_background {{ selection_background }}\nstrip {{ accent_strip }}\nrgb {{ accent_rgb }}\nmix {{ mix background foreground 50% }}\nkeep {{ hypr_gradient accent 45deg }}\n"

// isolate points template lookup at a temp HOME and hides omarchy-theme-color
// so tests use the built-in value table.
func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_PATH", "")
	t.Setenv("PATH", "")
	dir := filepath.Join(home, ".config", "omarchy", "themed")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kitty.conf.tpl"), []byte(kittyTpl), 0o644); err != nil {
		t.Fatal(err)
	}
	return home
}

var palette = map[string]string{
	"background": "#000000",
	"foreground": "#ffffff",
	"accent":     "#336699",
	"selection":  "#222222",
}

func TestTemplateKeysMapsAliasesAndMix(t *testing.T) {
	got := strings.Join(templateKeys(kittyTpl), ",")
	for _, want := range []string{"background", "foreground", "accent", "selection"} {
		if !strings.Contains(got, want) {
			t.Errorf("keys %q missing %s", got, want)
		}
	}
}

func TestRenderAppFileAppliesOverrides(t *testing.T) {
	isolate(t)
	out, err := RenderAppFile("kitty", "dark", palette, nil, map[string]string{"background": "#102030"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"background #102030",
		"foreground #ffffff",
		"selection_background #222222",
		"strip 336699",
		"rgb 51,102,153",
		"mix #889098",
		"keep {{ hypr_gradient accent 45deg }}",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("render missing %q:\n%s", want, out)
		}
	}
}

func TestSaveAppOverridesLifecycle(t *testing.T) {
	isolate(t)
	theme := t.TempDir()
	kitty := filepath.Join(theme, "kitty.conf")

	if err := SaveAppOverrides(theme, "dark", palette, nil, map[string]map[string]string{"kitty": {"accent": "#FF0000"}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(kitty)
	if err != nil || !strings.Contains(string(data), "strip ff0000") {
		t.Fatalf("kitty.conf not rendered: %v %s", err, data)
	}
	if got := LoadAppOverrides(theme)["kitty"]["accent"]; got != "#ff0000" {
		t.Fatalf("sidecar accent = %q", got)
	}
	if hw := HandWrittenApps(theme); len(hw) != 0 {
		t.Fatalf("managed file reported as hand-written: %v", hw)
	}

	if err := SaveAppOverrides(theme, "dark", palette, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kitty); !os.IsNotExist(err) {
		t.Fatal("cleared override left kitty.conf behind")
	}
	if _, err := os.Stat(filepath.Join(theme, OverridesFile)); !os.IsNotExist(err) {
		t.Fatal("cleared overrides left the sidecar behind")
	}
}

func TestSaveAppOverridesKeepsHandWrittenFiles(t *testing.T) {
	isolate(t)
	theme := t.TempDir()
	kitty := filepath.Join(theme, "kitty.conf")
	if err := os.WriteFile(kitty, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if hw := HandWrittenApps(theme); len(hw) != 1 || hw[0] != "kitty" {
		t.Fatalf("hand-written = %v", hw)
	}
	err := SaveAppOverrides(theme, "dark", palette, nil, map[string]map[string]string{"kitty": {"accent": "#ff0000"}})
	if err == nil {
		t.Fatal("expected refusal to replace a hand-written file")
	}
	if data, _ := os.ReadFile(kitty); string(data) != "# mine\n" {
		t.Fatalf("hand-written file changed: %q", data)
	}
	if err := SaveAppOverrides(theme, "dark", palette, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kitty); err != nil {
		t.Fatal("clearing overrides removed a hand-written file")
	}
}

func TestCleanAppOverridesRejectsBadInput(t *testing.T) {
	if _, err := CleanAppOverrides(map[string]map[string]string{"zed": {"accent": "#000000"}}); err == nil {
		t.Error("unknown app accepted")
	}
	if _, err := CleanAppOverrides(map[string]map[string]string{"kitty": {"accent": "red"}}); err == nil {
		t.Error("non-hex color accepted")
	}
	got, err := CleanAppOverrides(map[string]map[string]string{"kitty": {"accent": ""}})
	if err != nil || len(got) != 0 {
		t.Errorf("empty value should drop the app: %v %v", got, err)
	}
}
