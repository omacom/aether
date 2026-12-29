package cli

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"aether/internal/blueprint"
	"aether/internal/favorites"
	"aether/internal/platform"
	"aether/internal/testenv"
)

// TestMain lets a test start this test binary as 1 more Aether process.
func TestMain(m *testing.M) {
	switch os.Getenv("AETHER_TEST_PROCESS") {
	case "toggle-favorite":
		os.Exit(runToggleFavorite(os.Args[1:]))
	case "import-blueprint":
		os.Exit(runImportBlueprint(os.Args[1:], embed.FS{}))
	case "export-umask-077":
		syscall.Umask(0o077)
		os.Exit(runExportBlueprint(os.Args[1:]))
	}
	os.Exit(testenv.Run(m))
}

func isolateConfig(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_RUNTIME_DIR", home)
}

// runProcesses starts count processes at the same time and waits for all.
func runProcesses(t *testing.T, count int, command string, arg func(int) string) {
	t.Helper()
	cmds := make([]*exec.Cmd, count)
	outputs := make([]strings.Builder, count)
	for i := range cmds {
		cmds[i] = exec.Command(os.Args[0], arg(i))
		cmds[i].Env = append(os.Environ(), "AETHER_TEST_PROCESS="+command)
		cmds[i].Stdout, cmds[i].Stderr = &outputs[i], &outputs[i]
	}
	for _, cmd := range cmds {
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Errorf("process %d: %v: %s", i, err, outputs[i].String())
		}
	}
}

func TestFavoritesOfFortyProcessesAllStay(t *testing.T) {
	isolateConfig(t)
	runProcesses(t, 40, "toggle-favorite", func(i int) string { return fmt.Sprintf("/wall-%d.png", i) })
	if got := favorites.NewService().Count(); got != 40 {
		t.Fatalf("%d of 40 favorites survived", got)
	}
}

func TestImportsOfFortyProcessesAllStay(t *testing.T) {
	isolateConfig(t)
	source := filepath.Join(t.TempDir(), "ocean.json")
	colors := strings.TrimSuffix(strings.Repeat(`"#123456",`, 16), ",")
	if err := os.WriteFile(source, []byte(`{"name":"Ocean","palette":{"colors":[`+colors+`]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runProcesses(t, 40, "import-blueprint", func(int) string { return source })
	blueprints, err := blueprint.NewService().LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, bp := range blueprints {
		names[bp.Name] = true
	}
	if len(names) != 40 {
		t.Fatalf("40 imports left %d files with %d names", len(blueprints), len(names))
	}
}

func favoritesFile(t *testing.T, content string) {
	t.Helper()
	isolateConfig(t)
	if err := os.MkdirAll(platform.ConfigDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(platform.FavoritesFile(), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestToggleFavoriteReportsAFailedSave(t *testing.T) {
	isolateConfig(t)
	// A directory at the file path makes each save fail.
	if err := os.MkdirAll(platform.FavoritesFile(), 0o755); err != nil {
		t.Fatal(err)
	}
	var code int
	out := captureStdout(t, func() { code = runToggleFavorite([]string{"/a.png", "--json"}) })
	if code != 1 || !strings.Contains(out, `"error"`) || strings.Contains(out, "is_favorite") {
		t.Fatalf("exit %d, output %q; want an error", code, out)
	}
}

func TestFavoritesCommandsReportAFileThatDoesNotLoad(t *testing.T) {
	favoritesFile(t, `[{"pa`)
	for name, run := range map[string]func([]string) int{
		"list":        runListFavorites,
		"is-favorite": runIsFavorite,
	} {
		var code int
		out := captureStdout(t, func() { code = run([]string{"/a.png", "--json"}) })
		if code != 1 || !strings.Contains(out, `"error"`) {
			t.Errorf("%s: exit %d, output %q; want an error", name, code, out)
		}
	}
}

func TestToggleFavoriteCreatesTheTargetOfADanglingSymlink(t *testing.T) {
	isolateConfig(t)
	if err := os.MkdirAll(platform.ConfigDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "favorites.json")
	if err := os.Symlink(target, platform.FavoritesFile()); err != nil {
		t.Fatal(err)
	}
	captureStdout(t, func() { runToggleFavorite([]string{"/a.png"}) })
	if _, err := os.Stat(target); err != nil || !favorites.NewService().IsFavorite("/a.png") {
		t.Fatalf("favorite is not saved: %v", err)
	}
}

func TestToggleFavoriteRemovesAPathThatTheFileHasTwoTimes(t *testing.T) {
	favoritesFile(t, `[{"path":"/a.png"},{"path":"/a.png"}]`)
	out := captureStdout(t, func() { runToggleFavorite([]string{"/a.png"}) })
	if !strings.HasPrefix(out, "Removed") || favorites.NewService().IsFavorite("/a.png") {
		t.Fatalf("output %q, still a favorite: %v", out, favorites.NewService().IsFavorite("/a.png"))
	}
}
