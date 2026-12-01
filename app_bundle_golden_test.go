package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"aether/internal/theme"
)

// The golden bundles pin the Omarchy theme output. Set AETHER_UPDATE_GOLDEN=1
// to write them. This switch exists for tests only.
const goldenDir = "testdata/omarchy-bundle"

var goldenPalette = [16]string{
	"#0e1226", "#f2557a", "#8ee07a", "#f5c451", "#5b8cff", "#c070f0", "#40d0d0", "#d9def0",
	"#2a2f55", "#ff6b8f", "#a6f294", "#ffd36b", "#7aa2ff", "#d48cff", "#5ee6e6", "#f4f6ff",
}

func goldenWallpaper(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(40 * x), G: uint8(40 * y), B: 128, A: 255})
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wall.png")
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func goldenCases(t *testing.T) map[string]func() (*theme.ThemeState, theme.Settings) {
	return map[string]func() (*theme.ThemeState, theme.Settings){
		"plain": func() (*theme.ThemeState, theme.Settings) {
			state := theme.NewThemeState()
			state.SetPalette(goldenPalette)
			return state, theme.DefaultApplySettings()
		},
		"overrides": func() (*theme.ThemeState, theme.Settings) {
			state := theme.NewThemeState()
			state.SetPalette(goldenPalette)
			state.LightMode = true
			state.WallpaperPath = goldenWallpaper(t)
			state.AppOverrides["kitty"] = map[string]string{"red": "#ff0000", "background": "#101010"}
			state.AppOverrides["btop"] = map[string]string{"green": "#00ff00"}
			state.AppOverrides["ghostty"] = map[string]string{"blue": "#0000ff"}
			state.AppOverrides["vscode"] = map[string]string{"yellow": "#ffff00"}
			state.NativeColors = map[string]string{"border_active": "#112233", "panel_tint": "rgb(10, 20, 30)"}
			settings := theme.DefaultApplySettings()
			settings.SelectedNeovimConfig = "return { { \"golden/colorscheme.nvim\" } }\n"
			return state, settings
		},
		"extended": func() (*theme.ThemeState, theme.Settings) {
			state := theme.NewThemeState()
			state.ExtendedColors = map[string]string{
				"dark_bg":              "#080a18",
				"orange":               "#ff8800",
				"selection_background": "#d9def0",
			}
			state.SetPalette(goldenPalette)
			return state, theme.DefaultApplySettings()
		},
	}
}

func readBundle(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestOmarchyBundleGolden(t *testing.T) {
	update := os.Getenv("AETHER_UPDATE_GOLDEN") == "1"
	for name, build := range goldenCases(t) {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			state, settings := build()
			out := filepath.Join(t.TempDir(), "themes", "golden")
			writer := theme.NewWriter(EmbeddedTemplates, "templates")
			if err := writer.GenerateOmarchyV4Only(state, settings, out); err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(goldenDir, name)
			if update {
				if err := os.RemoveAll(want); err != nil {
					t.Fatal(err)
				}
				for rel, data := range readBundle(t, out) {
					dest := filepath.Join(want, filepath.FromSlash(rel))
					if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(dest, data, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return
			}
			got := readBundle(t, out)
			golden := readBundle(t, want)
			var names []string
			for rel := range got {
				names = append(names, rel)
			}
			for rel := range golden {
				if _, ok := got[rel]; !ok {
					names = append(names, rel)
				}
			}
			sort.Strings(names)
			for _, rel := range names {
				g, gotOK := got[rel]
				w, wantOK := golden[rel]
				switch {
				case !gotOK:
					t.Errorf("%s: missing from the output", rel)
				case !wantOK:
					t.Errorf("%s: extra file in the output", rel)
				case !bytes.Equal(g, w):
					t.Errorf("%s: output differs from the golden file\n--- got\n%s\n--- want\n%s", rel, g, w)
				}
			}
		})
	}
}
