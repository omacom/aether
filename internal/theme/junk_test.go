package theme

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"aether/internal/omarchy"
)

const appleDouble = "\x00\x05\x16\x07\x00\x02\x00\x00Mac OS X        "

// junkFiles are files of a backgrounds folder that are no wallpapers. macOS adds
// the first one, and it sorts before the pictures.
func junkFiles() map[string]string {
	return map[string]string{
		"._0-photo.jpg": appleDouble,
		"1-empty.png":   "",
		"2-lfs.jpg":     "version https://git-lfs.github.com/spec/v1\noid sha256:0\nsize 9\n",
		"3-notes.png":   "a text file",
	}
}

func junkTheme(t *testing.T, format string) map[string]string {
	files := map[string]string{"backgrounds/4-good.png": pngData(t)}
	for name, content := range junkFiles() {
		files["backgrounds/"+name] = content
		if format == "theme.toml" {
			files["backgrounds/dark/"+name] = content
			files["backgrounds/light/"+name] = content
		}
	}
	// A "._" file is no wallpaper, whatever it holds.
	files["backgrounds/._5-real.png"] = pngData(t)
	if format == "theme.toml" {
		files[format] = handTheme
	} else {
		files[format] = "background = \"#101010\"\nforeground = \"#eeeeee\"\n"
	}
	return files
}

func assertNoJunk(t *testing.T, dir string) {
	t.Helper()
	for name := range junkFiles() {
		for _, sub := range []string{"backgrounds", "backgrounds/dark", "backgrounds/light"} {
			assertGone(t, filepath.Join(dir, filepath.FromSlash(sub), name))
		}
	}
}

func TestLoadedThemeHasNoJunkWallpaper(t *testing.T) {
	for _, format := range []string{"colors.toml", "theme.toml"} {
		t.Run(format, func(t *testing.T) {
			supportsThemeToml(t)
			dir := makeTheme(t, "mac", junkTheme(t, format))
			doc, err := LoadThemeDocument("mac")
			if err != nil {
				t.Fatal(err)
			}
			for mode, palette := range doc.Palettes {
				var names []string
				for _, w := range palette.Wallpapers {
					names = append(names, filepath.Base(w.Path))
				}
				if !slices.Equal(names, []string{"4-good.png"}) {
					t.Errorf("%s wallpapers = %v", mode, names)
				}
			}
			assertNoJunk(t, exportTheme(t, loadState(t, "mac")))
			assertNoJunk(t, saveTo(t, loadState(t, "mac"), "copy"))

			// A save in place keeps the user's files, also in a folder that has no
			// record of what Aether wrote and where each file has the marker's age.
			if err := omarchy.MarkManagedTheme(dir); err != nil {
				t.Fatal(err)
			}
			for i := range 2 {
				saveTo(t, loadState(t, "mac"), "mac")
				for rel, content := range junkTheme(t, format) {
					if strings.Contains(rel, "._") || strings.Contains(rel, "-empty") || strings.Contains(rel, "-lfs") || strings.Contains(rel, "-notes") {
						assertWriterTestFile(t, filepath.Join(dir, filepath.FromSlash(rel)), content)
					}
				}
				if t.Failed() {
					t.Fatalf("save %d lost a file", i+1)
				}
			}
		})
	}
}

// Without a second palette in the request, a write takes the other mode's
// wallpapers from the source theme.
func TestSourceJunkOfTheOtherModeStaysOut(t *testing.T) {
	supportsThemeToml(t)
	makeTheme(t, "mac", junkTheme(t, "theme.toml"))
	state := loadState(t, "mac")
	state.OtherMode = nil
	assertNoJunk(t, exportTheme(t, state))
}

func TestWritesLeaveOutUnusableAdditionalImages(t *testing.T) {
	for _, twoModes := range []bool{false, true} {
		home := supportsThemeToml(t)
		writeExecutable(t, filepath.Join(home, "bin", "omarchy"), "#!/bin/bash\n")
		good := filepath.Join(home, "pics", "good.png")
		writeWriterTestFile(t, good, pngData(t))
		var junk []string
		for name, content := range junkFiles() {
			file := filepath.Join(home, "pics", name)
			writeWriterTestFile(t, file, content)
			junk = append(junk, file)
		}
		slices.Sort(junk)
		state := NewThemeState()
		state.WallpaperPath, state.AdditionalImages = good, junk
		if twoModes {
			light := customAppPaletteQ
			state.OtherMode = &ModeState{LightMode: true, Palette: light[:], WallpaperPath: good, AdditionalImages: junk}
		}
		check := func(what string, names []string) {
			t.Helper()
			names = slices.Clone(names)
			slices.Sort(names)
			if !slices.Equal(names, junk) {
				t.Errorf("two modes %v, %s: unusable = %v", twoModes, what, names)
			}
		}

		plan, err := PlanThemeOutput(state, Settings{}, "mine", false)
		if err != nil {
			t.Fatal(err)
		}
		check("plan", plan.Unusable)
		out := filepath.Join(t.TempDir(), "omarchy-out-theme")
		result, err := testWriter().ExportOmarchyTheme(state, Settings{}, out)
		if err != nil {
			t.Fatal(err)
		}
		check("export", result.Unusable)
		assertNoJunk(t, out)
		applied, err := testWriter().ApplyTheme(state, Settings{})
		if err != nil {
			t.Fatal(err)
		}
		check("apply", applied.Unusable)
		assertNoJunk(t, applied.ThemePath)
		generated := filepath.Join(home, "generated")
		if err := testWriter().GenerateOnly(state, Settings{}, generated); err != nil {
			t.Fatal(err)
		}
		assertNoJunk(t, generated)
	}
}

// A save to the theme that holds the junk file leaves it there, so no notice
// says that it is left out.
func TestSaveInPlaceDoesNotNameKeptJunk(t *testing.T) {
	home := setupWriterTestEnv(t)
	writeExecutable(t, filepath.Join(home, "bin", "omarchy"), "#!/bin/bash\n")
	dir := makeTheme(t, "mine", map[string]string{"backgrounds/1-empty.png": ""})
	if err := omarchy.MarkManagedTheme(dir); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "backgrounds", "1-empty.png"), old, old); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(home, "good.png")
	writeWriterTestFile(t, good, pngData(t))
	state := NewThemeState()
	state.WallpaperPath, state.AdditionalImages = good, []string{filepath.Join(dir, "backgrounds", "1-empty.png")}
	plan, err := PlanThemeOutput(state, Settings{}, "mine", false)
	if err != nil || len(plan.Unusable) != 0 {
		t.Fatalf("plan unusable = %v, %v", plan.Unusable, err)
	}
	result, err := testWriter().SaveAndApplyOmarchyTheme(state, Settings{}, "mine")
	if err != nil || len(result.Unusable) != 0 {
		t.Fatalf("result unusable = %v, %v", result.Unusable, err)
	}
	assertWriterTestFile(t, state.AdditionalImages[0], "")
}

func TestBadMainWallpaperIsNamed(t *testing.T) {
	for _, blur := range []bool{false, true} {
		home := setupWriterTestEnv(t)
		state := NewThemeState()
		state.WallpaperPath, state.WallpaperBlur = filepath.Join(home, "1-empty.png"), blur
		writeWriterTestFile(t, state.WallpaperPath, "")
		err := testWriter().GenerateOmarchyV4Only(state, Settings{}, filepath.Join(home, "out"))
		if err == nil || !strings.Contains(err.Error(), "1-empty.png") {
			t.Errorf("blur %v: %v", blur, err)
		}
	}
}
