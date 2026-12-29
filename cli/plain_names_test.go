package cli

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/blueprint"
)

func TestPlainName(t *testing.T) {
	for _, name := range []string{
		"Ocean 2", "Синий кот", "夜の海\u3000二", "می\u200cشود", "क्\u200dष", "a\u00a0b", "Caf\u00e9 \U0001F30A",
		// Marks and other format characters do not change other text.
		"ים\u200f", "a\u200eb", "a\u061cb", "a\u00adb", "a\u200bb", "a\u2060b", "\ufeffa", "\u2764\ufe0f",
		"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F", "a\U000E0020b",
		// A private use character is an icon of a patched font.
		"\uf015 Home",
	} {
		if got := plainName(name); got != name {
			t.Errorf("normal name %q = %q", name, got)
		}
	}
	for name, want := range map[string]string{
		"a\x1b]0;x\x07": `"a\x1b]0;x\a"`,
		"a\x9bb":        `"a\x9bb"`,
		"a\xffb":        `"a\xffb"`,
		"a\x00b":        `"a\x00b"`,
		"a\x7fb":        `"a\x7fb"`,
		"a\u0085b":      `"a\u0085b"`,
		"a\u009bb":      `"a\u009bb"`,
		"a\nb":          `"a\nb"`,
		"a\tb":          `"a\tb"`,
		"a\rb":          `"a\rb"`,
		"a\u2028b":      `"a\u2028b"`,
		"a\u2029b":      `"a\u2029b"`,
		"a\u202ab":      `"a\u202ab"`,
		"a\u202bb":      `"a\u202bb"`,
		"a\u202cb":      `"a\u202cb"`,
		"a\u202db":      `"a\u202db"`,
		"a\u202eb":      `"a\u202eb"`,
		"a\u2066b":      `"a\u2066b"`,
		"a\u2067b":      `"a\u2067b"`,
		"a\u2068b":      `"a\u2068b"`,
		"a\u2069b":      `"a\u2069b"`,
	} {
		if got := plainName(name); got != want {
			t.Errorf("plainName(%q) = %s, want %s", name, got, want)
		}
	}
}

func TestPlainTextFollowsPlainName(t *testing.T) {
	const normal = "ים\u200f\tone\n\U0001F3F4\U000E007F two"
	if got := plainText(normal); got != normal {
		t.Errorf("plainText(%q) = %q", normal, got)
	}
	if got, want := plainText("a\u200fb\nc\u202ed"), "a\u200fb\n"+`"c\u202ed"`; got != want {
		t.Errorf("plainText = %q, want %q", got, want)
	}
}

func TestListedNameIsAcceptedBack(t *testing.T) {
	isolateConfig(t)
	const name = "ים כחול\u200f"
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	if err := blueprint.NewService().Save(name, blueprint.Blueprint{Palette: blueprint.PaletteData{Colors: colors}}); err != nil {
		t.Fatal(err)
	}
	listed := strings.TrimSuffix(captureStdout(t, func() { runListBlueprints(nil) }), "\n")
	var code int
	shown := captureStdout(t, func() { code = runShowBlueprint([]string{listed}) })
	if code != 0 || !strings.Contains(shown, "Blueprint: "+name+"\n") {
		t.Errorf("show %q = %d: %q", listed, code, shown)
	}
}

func TestBlueprintCommandsPrintNoControlCodes(t *testing.T) {
	isolateConfig(t)
	const bad, normal = "Sea\x1b]0;x\x07", "Синий می\u200cشود 夜"
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#202020"
	}
	write := func(name string, overrides map[string]map[string]string) string {
		data, err := json.Marshal(blueprint.Blueprint{
			Name: name, Palette: blueprint.PaletteData{Colors: colors}, AppOverrides: overrides,
		})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "in.json")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	output := func(run func() int) string {
		var stderr string
		stdout := captureStdout(t, func() { stderr = captureStderr(t, func() { run() }) })
		all := stdout + stderr
		if strings.ContainsAny(all, "\x1b\x07") {
			t.Errorf("control codes in %q", all)
		}
		return all
	}

	for _, name := range []string{bad, normal} {
		path := write(name, nil)
		output(func() int { return runImportBlueprint([]string{path}, embed.FS{}) })
	}
	list := output(func() int { return runListBlueprints(nil) })
	if !strings.Contains(list, normal+"\n") || !strings.Contains(list, `"Sea\x1b]0;x\a"`) {
		t.Errorf("list = %q", list)
	}
	output(func() int { return runApplyBlueprint([]string{"missing"}, embed.FS{}) })
	output(func() int { return runShowBlueprint([]string{bad}) })
	// The error of the check names the app of the override.
	refused := write("x", map[string]map[string]string{bad: {"k": "no color"}})
	output(func() int { return runImportBlueprint([]string{refused}, embed.FS{}) })
	output(func() int { return runDeleteBlueprint([]string{bad}) })
}
