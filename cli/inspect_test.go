package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/omarchy"
)

func captureStdout(t *testing.T, run func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	original := os.Stdout
	os.Stdout = w
	run()
	os.Stdout = original
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeCurrentColors(t *testing.T, path, background string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "background = \"" + background + "\"\nforeground = \"#dddddd\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// AC-O.29
func TestCurrentThemeReadsOnlyOmarchyState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	statePath := omarchy.CurrentThemeColorsPath()
	writeCurrentColors(t, statePath, "#111111")
	writeCurrentColors(t, filepath.Join(home, ".config", "aether", "theme", "colors.toml"), "#eeeeee")

	var code int
	out := captureStdout(t, func() { code = runCurrentTheme([]string{"--json"}) })
	if code != 0 {
		t.Fatalf("exit code = %d, output %q", code, out)
	}
	var got struct {
		Path       string `json:"path"`
		Background string `json:"background"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v: %q", err, out)
	}
	if got.Path != statePath || got.Background != "#111111" {
		t.Fatalf("got %+v, want path %s and background #111111", got, statePath)
	}
	if strings.Contains(out, "eeeeee") {
		t.Fatalf("output holds the Aether file colors: %q", out)
	}
}

func TestCurrentThemeFailsWithoutOmarchyState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	writeCurrentColors(t, filepath.Join(home, ".config", "aether", "theme", "colors.toml"), "#eeeeee")

	var code int
	captureStdout(t, func() { code = runCurrentTheme([]string{"--json"}) })
	if code == 0 {
		t.Fatal("runCurrentTheme() succeeded with no Omarchy state file")
	}
}
