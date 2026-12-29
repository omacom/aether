package theme

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"aether/internal/omarchy"
)

// mp4Data starts like an MP4 video.
const mp4Data = "\x00\x00\x00\x20ftypisom\x00\x00\x02\x00 loop"

// A save and an export keep the videos that a theme has in backgrounds/. A theme
// with a theme.toml keeps them everywhere. A theme with colors.toml alone keeps
// them in a save in place, because a copy of it takes no other files.
func TestVideoBackgroundsStay(t *testing.T) {
	for _, format := range []string{"colors.toml", "theme.toml"} {
		for _, installed := range []bool{false, true} {
			name := format
			if installed {
				name += " from git"
			}
			t.Run(name, func(t *testing.T) {
				supportsThemeToml(t)
				files := map[string]string{
					"backgrounds/1-art.jpg":            pngData(t),
					"backgrounds/2-steam.mp4":          mp4Data,
					"backgrounds/dark/night.png":       pngData(t),
					"backgrounds/dark/intros/a.mp4":    mp4Data,
					"backgrounds/dark/loops/night.mp4": mp4Data,
					"backgrounds/light/day.mp4":        mp4Data,
				}
				videos := []string{
					"backgrounds/2-steam.mp4", "backgrounds/dark/intros/a.mp4",
					"backgrounds/dark/loops/night.mp4", "backgrounds/light/day.mp4",
				}
				if format == "theme.toml" {
					files[format] = handTheme
				} else {
					files[format] = "background = \"#101010\"\nforeground = \"#eeeeee\"\n"
				}
				if installed {
					files[".git/HEAD"] = "x"
				}
				dir := makeTheme(t, "coffee", files)
				assertVideos := func(out string) {
					t.Helper()
					for _, rel := range videos {
						assertWriterTestFile(t, filepath.Join(out, filepath.FromSlash(rel)), mp4Data)
					}
				}
				changed := func(name string) *ThemeState {
					state := loadState(t, name)
					state.Palette[1] = "#ab1234"
					return state
				}

				if format == "theme.toml" {
					assertVideos(exportTheme(t, changed("coffee")))
					saveTo(t, changed("coffee"), "copy")
					assertVideos(filepath.Join(omarchy.UserThemesDir(), "copy"))
				}
				// Aether marks its own themes. A save in place needs the mark. The
				// files are older than the mark, so they count as the user's.
				old := time.Now().Add(-time.Hour)
				for rel := range files {
					if err := os.Chtimes(filepath.Join(dir, filepath.FromSlash(rel)), old, old); err != nil {
						t.Fatal(err)
					}
				}
				if err := omarchy.MarkManagedTheme(dir); err != nil {
					t.Fatal(err)
				}
				saveTo(t, changed("coffee"), "coffee")
				assertVideos(dir)
			})
		}
	}
}

// A wallpaper that Aether cannot decode, such as a huge picture, an AVIF file or
// a video that the CLI names, stays usable.
func TestWritesTakeEveryPictureAndVideo(t *testing.T) {
	// A PNG header of 30000 x 30000 pixels, more than Aether decodes.
	huge := "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x75\x30\x00\x00\x75\x30\x08\x02\x00\x00\x00\x00\x00\x00\x00"
	for name, content := range map[string]string{
		"huge.png":   huge,
		"photo.avif": "\x00\x00\x00\x1cftypavif\x00\x00\x00\x00avifmif1",
		"loop.mp4":   mp4Data,
		"loop.webm":  "\x1a\x45\xdf\xa3 loop",
	} {
		t.Run(name, func(t *testing.T) {
			home := setupWriterTestEnv(t)
			state := NewThemeState()
			state.WallpaperPath = filepath.Join(home, "pics", name)
			writeWriterTestFile(t, state.WallpaperPath, content)
			out := exportTheme(t, state)
			assertWriterTestFile(t, filepath.Join(out, "backgrounds", name), content)
			if err := testWriter().GenerateOnly(state, Settings{}, filepath.Join(home, "out")); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(home, "out", "backgrounds", name)); err != nil {
				t.Error(err)
			}
		})
	}
}
