package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/blueprint"
)

// The sender of a blueprint chooses its name, so without --output the name must
// not choose a folder.
func TestExportBlueprintStaysInCurrentFolder(t *testing.T) {
	for name, want := range map[string]string{
		"../escape":  "..-escape.json",
		"/abs/x":     "-abs-x.json",
		"a/b":        "a-b.json",
		"..":         "blueprint.json",
		"":           "blueprint.json",
		"Ocean Blue": "Ocean Blue.json",
		"Синий кот":  "Синий кот.json",
	} {
		t.Run(name, func(t *testing.T) {
			isolateConfig(t)
			colors := make([]string, 16)
			for i := range colors {
				colors[i] = "#202020"
			}
			data, err := json.Marshal(blueprint.Blueprint{Name: name, Palette: blueprint.PaletteData{Colors: colors}})
			if err != nil {
				t.Fatal(err)
			}
			// A file with the name ".json" is the one that loads with no name.
			stored := "in.json"
			if name == "" {
				stored = ".json"
			}
			write := func(path, content string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "aether", "blueprints", stored), string(data))

			root := t.TempDir()
			folder := filepath.Join(root, "current")
			outside := filepath.Join(root, "escape.json")
			write(outside, "keep")
			// A link with the default name must not lead the write elsewhere.
			if err := os.Mkdir(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(folder, want)); err != nil {
				t.Fatal(err)
			}
			t.Chdir(folder)

			var code int
			captureStdout(t, func() { code = runExportBlueprint([]string{name}) })
			if code != 0 {
				t.Fatalf("exit code %d", code)
			}
			info, err := os.Lstat(want)
			if err != nil || !info.Mode().IsRegular() {
				t.Fatalf("%q is not a regular file: %v", want, err)
			}
			if got, _ := os.ReadFile(want); !strings.Contains(string(got), `"colors"`) {
				t.Errorf("%q holds no blueprint: %s", want, got)
			}
			if got, _ := os.ReadFile(outside); string(got) != "keep" {
				t.Errorf("a file outside the current folder changed: %s", got)
			}
			if entries, _ := os.ReadDir(root); len(entries) != 2 {
				t.Errorf("files outside the current folder: %v", entries)
			}
		})
	}
}

// Without --output the file gets what os.WriteFile gives, but no link leads
// the write elsewhere.
func TestExportBlueprintFileModes(t *testing.T) {
	const file = "Sea.json"
	setup := func(t *testing.T) {
		t.Helper()
		isolateConfig(t)
		colors := make([]string, 16)
		for i := range colors {
			colors[i] = "#202020"
		}
		if err := blueprint.NewService().Save("Sea", blueprint.Blueprint{Palette: blueprint.PaletteData{Colors: colors}}); err != nil {
			t.Fatal(err)
		}
		t.Chdir(t.TempDir())
	}
	// The child process has the umask 077, so this process keeps its own.
	export := func(t *testing.T) (string, error) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "Sea")
		cmd.Env = append(os.Environ(), "AETHER_TEST_PROCESS=export-umask-077")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	existing := func(t *testing.T, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(file, mode); err != nil {
			t.Fatal(err)
		}
	}
	check := func(t *testing.T, mode os.FileMode) {
		t.Helper()
		if out, err := export(t); err != nil {
			t.Fatalf("export: %v: %s", err, out)
		}
		info, err := os.Lstat(file)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != mode {
			t.Fatalf("file = %v, %v, want a regular file with mode %o", info, err, mode)
		}
		if got, _ := os.ReadFile(file); !strings.Contains(string(got), `"colors"`) {
			t.Errorf("file holds %s", got)
		}
	}

	t.Run("new file follows the umask", func(t *testing.T) {
		setup(t)
		check(t, 0o600)
	})
	t.Run("existing file keeps its mode", func(t *testing.T) {
		setup(t)
		existing(t, 0o660)
		check(t, 0o660)
		existing(t, 0o600)
		check(t, 0o600)
	})
	t.Run("file without write permission fails", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can write all files")
		}
		setup(t)
		existing(t, 0o444)
		if out, err := export(t); err == nil || !strings.Contains(out, "permission denied") {
			t.Errorf("export = %v: %s", err, out)
		}
		if got, _ := os.ReadFile(file); string(got) != "old" {
			t.Errorf("file changed to %s", got)
		}
	})
	t.Run("link is replaced", func(t *testing.T) {
		setup(t)
		outside := filepath.Join(t.TempDir(), "outside.json")
		if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, file); err != nil {
			t.Fatal(err)
		}
		check(t, 0o600)
		if got, _ := os.ReadFile(outside); string(got) != "keep" {
			t.Errorf("the file behind the link changed to %s", got)
		}
	})
}
