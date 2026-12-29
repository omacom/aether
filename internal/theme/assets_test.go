package theme

import (
	"bytes"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/testenv"
)

// The tests of this package write records and recovery copies below the data
// directory, so none of them may see the real one.
func TestMain(m *testing.M) { os.Exit(testenv.Run(m)) }

func TestSaveKeepsFilesAetherDidNotWrite(t *testing.T) {
	setupWriterTestEnv(t)
	target := filepath.Join(omarchy.UserThemesDir(), "mine")
	writer := NewWriter(omarchyV4TestTemplates, "testdata/v4")
	if err := writer.GenerateOmarchyV4Only(NewThemeState(), Settings{}, target); err != nil {
		t.Fatal(err)
	}
	foreign := []string{"theme.toml", "icons.theme", "shell.toml", "fonts/a.ttf", "cursors/index.theme", "backgrounds/added.png"}
	for _, rel := range foreign {
		writeWriterTestFile(t, filepath.Join(target, rel), "user "+rel)
	}
	if err := writer.GenerateOmarchyV4Only(NewThemeState(), Settings{}, target); err != nil {
		t.Fatal(err)
	}
	for _, rel := range foreign {
		assertWriterTestFile(t, filepath.Join(target, rel), "user "+rel)
	}
}

func saveTestTheme(t *testing.T, target, wallpaper string, apps ...string) {
	t.Helper()
	state := NewThemeState()
	state.WallpaperPath = wallpaper
	for _, app := range apps {
		state.AppOverrides[app] = map[string]string{"red": "#ff0000"}
	}
	if err := NewWriter(omarchyV4TestTemplates, "testdata/v4").GenerateOmarchyV4Only(state, Settings{}, target); err != nil {
		t.Fatal(err)
	}
}

func testWallpaper(t *testing.T, name string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), name)
	writeWriterTestFile(t, file, picture("pixels of "+name))
	return file
}

func assertMissing(t *testing.T, file string) {
	t.Helper()
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Errorf("%s is still there (err = %v)", file, err)
	}
}

// recovered lists the recovery copies of a theme by their path.
func recovered(t *testing.T, theme string) map[string]string {
	t.Helper()
	root := filepath.Join(platform.DataDir(), "theme-recovery", theme)
	files := map[string]string{}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || entry.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, file)
		data, err := os.ReadFile(file)
		files[rel] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestSaveDropsItsOwnFilesAndKeepsTheUsers(t *testing.T) {
	setupWriterTestEnv(t)
	target := filepath.Join(omarchy.UserThemesDir(), "mine")
	saveTestTheme(t, target, testWallpaper(t, "first.png"), "kitty")
	// Names that Aether writes, added by hand after the save.
	for _, rel := range []string{"ghostty.conf", "waybar.css", "preview.jpg", "backgrounds/added.png"} {
		writeWriterTestFile(t, filepath.Join(target, rel), picture("user "+rel))
	}
	// A wallpaper that only the theme folder has, then picked in the editor.
	saveTestTheme(t, target, filepath.Join(target, "backgrounds", "added.png"))
	assertMissing(t, filepath.Join(target, "kitty.conf"))
	assertMissing(t, filepath.Join(target, "backgrounds", "first.png"))
	saveTestTheme(t, target, testWallpaper(t, "second.png"))
	for _, rel := range []string{"ghostty.conf", "waybar.css", "preview.jpg", "backgrounds/added.png"} {
		assertWriterTestFile(t, filepath.Join(target, rel), picture("user "+rel))
	}
	if got := recovered(t, "mine"); len(got) != 0 {
		t.Errorf("recovery copies of files that were not at risk: %v", got)
	}
}

func TestSaveOverAFolderWithoutARecord(t *testing.T) {
	setupWriterTestEnv(t)
	target := filepath.Join(omarchy.UserThemesDir(), "old")
	saveTestTheme(t, target, testWallpaper(t, "first.png"), "kitty")
	if err := os.Remove(themeRecordPath(target)); err != nil {
		t.Fatal(err)
	}
	kitty, err := os.ReadFile(filepath.Join(target, "kitty.conf"))
	if err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	for _, rel := range []string{"waybar.css", "backgrounds/added.png"} {
		writeWriterTestFile(t, filepath.Join(target, rel), "user "+rel)
		if err := os.Chtimes(filepath.Join(target, rel), later, later); err != nil {
			t.Fatal(err)
		}
	}
	saveTestTheme(t, target, testWallpaper(t, "second.png"))
	assertMissing(t, filepath.Join(target, "kitty.conf"))
	assertMissing(t, filepath.Join(target, "backgrounds", "first.png"))
	assertWriterTestFile(t, filepath.Join(target, "waybar.css"), "user waybar.css")
	assertWriterTestFile(t, filepath.Join(target, "backgrounds", "added.png"), "user backgrounds/added.png")
	got := recovered(t, "old")
	if got["kitty.conf"] != string(kitty) || got["backgrounds/first.png"] != picture("pixels of first.png") {
		t.Errorf("a guessed removal has no recovery copy: %v", got)
	}
}

func TestAetherThemeMovesForeignFilesToRecovery(t *testing.T) {
	setupWriterTestEnv(t)
	target := platform.OmarchyThemeDir()
	wallpaper := testWallpaper(t, "wall.png")
	saveTestTheme(t, target, wallpaper, "kitty")
	saveTestTheme(t, target, wallpaper)
	if got := recovered(t, "aether"); len(got) != 0 {
		t.Fatalf("live apply backed up Aether's own files: %v", got)
	}

	foreign := []string{"theme.toml", "fonts/a.ttf", "backgrounds/light/day.png", "backgrounds/mine.png"}
	add := func() {
		for _, rel := range foreign {
			writeWriterTestFile(t, filepath.Join(target, rel), "user "+rel)
		}
	}
	for range 2 {
		add()
		saveTestTheme(t, target, wallpaper)
		for _, rel := range foreign {
			assertMissing(t, filepath.Join(target, rel))
		}
		assertMissing(t, filepath.Join(target, "fonts"))
		assertMissing(t, filepath.Join(target, "backgrounds", "light"))
	}
	got := recovered(t, "aether")
	if len(got) != len(foreign) {
		t.Errorf("want one copy of each foreign file, got %v", got)
	}
	for _, rel := range foreign {
		if got[rel] != "user "+rel {
			t.Errorf("recovery of %s = %q", rel, got[rel])
		}
	}

	// A new version of a file never overwrites the earlier copy.
	writeWriterTestFile(t, filepath.Join(target, "theme.toml"), "second edit")
	saveTestTheme(t, target, wallpaper)
	got = recovered(t, "aether")
	if got["theme.toml"] != "user theme.toml" || got["theme.1.toml"] != "second edit" {
		t.Errorf("recovery copies = %v", got)
	}
}

func TestFullRecoveryFolderStopsTheWrite(t *testing.T) {
	setupWriterTestEnv(t)
	target := platform.OmarchyThemeDir()
	saveTestTheme(t, target, "")
	writeWriterTestFile(t, filepath.Join(target, "theme.toml"), "user settings")
	previous := recoveryLimit
	recoveryLimit = 4
	t.Cleanup(func() { recoveryLimit = previous })

	err := NewWriter(omarchyV4TestTemplates, "testdata/v4").GenerateOmarchyV4Only(NewThemeState(), Settings{}, target)
	if err == nil || !strings.Contains(err.Error(), "recovery folder") {
		t.Fatalf("error = %v, want a full recovery folder", err)
	}
	assertWriterTestFile(t, filepath.Join(target, "theme.toml"), "user settings")
}

func TestSaveNeverWritesThroughASymlink(t *testing.T) {
	home := setupWriterTestEnv(t)
	outside := filepath.Join(home, "outside")
	writeWriterTestFile(t, filepath.Join(outside, "colors.toml"), "outside colors")
	writeWriterTestFile(t, filepath.Join(outside, "pics", "far.png"), "far picture")
	assertOutside := func() {
		t.Helper()
		assertWriterTestFile(t, filepath.Join(outside, "colors.toml"), "outside colors")
		assertWriterTestFile(t, filepath.Join(outside, "pics", "far.png"), "far picture")
	}
	link := func(to, at string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(to, at); err != nil {
			t.Fatal(err)
		}
	}

	named := filepath.Join(omarchy.UserThemesDir(), "mine")
	saveTestTheme(t, named, "")
	link(filepath.Join(outside, "colors.toml"), filepath.Join(named, "hyprland.lua"))
	if err := os.Remove(filepath.Join(named, "backgrounds")); err != nil {
		t.Fatal(err)
	}
	link(filepath.Join(outside, "pics"), filepath.Join(named, "backgrounds"))
	saveTestTheme(t, named, testWallpaper(t, "wall.png"))
	if got, err := os.Readlink(filepath.Join(named, "hyprland.lua")); err != nil || got != filepath.Join(outside, "colors.toml") {
		t.Errorf("foreign symlink = %q, %v", got, err)
	}
	assertWriterTestFile(t, filepath.Join(named, "backgrounds", "far.png"), "far picture")
	assertOutside()

	aether := platform.OmarchyThemeDir()
	saveTestTheme(t, aether, "")
	if err := os.Remove(filepath.Join(aether, "backgrounds")); err != nil {
		t.Fatal(err)
	}
	link(filepath.Join(outside, "pics"), filepath.Join(aether, "backgrounds"))
	saveTestTheme(t, aether, testWallpaper(t, "wall.png"))
	assertMissing(t, filepath.Join(aether, "backgrounds", "far.png"))
	assertOutside()

	// A managed theme folder that is itself a symlink.
	linked := filepath.Join(omarchy.UserThemesDir(), "linked")
	real := filepath.Join(home, "real")
	saveTestTheme(t, real, "")
	writeWriterTestFile(t, filepath.Join(real, "fonts", "a.ttf"), "a font")
	link(real, linked)
	saveTestTheme(t, linked, "")
	writeWriterTestFile(t, filepath.Join(linked, "fonts", "a.ttf"), "edited in the theme")
	assertWriterTestFile(t, filepath.Join(real, "fonts", "a.ttf"), "a font")
}

func TestFailedActivationKeepsTheFolder(t *testing.T) {
	setupWriterTestEnv(t)
	writeWriterTestFile(t, filepath.Join(os.Getenv("PATH"), "omarchy"), "#!/bin/sh\nexit 7\n")
	if err := os.Chmod(filepath.Join(os.Getenv("PATH"), "omarchy"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(omarchy.UserThemesDir(), "mine")
	saveTestTheme(t, target, "")
	writeWriterTestFile(t, filepath.Join(target, "theme.toml"), "user settings")
	record, err := os.ReadFile(themeRecordPath(target))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWriter(omarchyV4TestTemplates, "testdata/v4").SaveAndApplyOmarchyTheme(NewThemeState(), Settings{}, "mine"); err == nil {
		t.Fatal("activation succeeded")
	}
	assertWriterTestFile(t, filepath.Join(target, "theme.toml"), "user settings")
	assertWriterTestFile(t, themeRecordPath(target), string(record))
}

// An older Aether wrote files that no record names. The log of their copy must
// not say that Aether did not write them.
func TestRecoveryLogDoesNotDenyAnOlderWrite(t *testing.T) {
	setupWriterTestEnv(t)
	target := filepath.Join(omarchy.UserThemesDir(), "old")
	saveTestTheme(t, target, testWallpaper(t, "first.png"), "kitty")
	if err := os.Remove(themeRecordPath(target)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	saveTestTheme(t, target, testWallpaper(t, "second.png"))
	if got := out.String(); !strings.Contains(got, "Aether cannot confirm it wrote") || strings.Contains(got, "did not write") {
		t.Errorf("log = %q", got)
	}
}
