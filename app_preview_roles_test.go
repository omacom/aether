package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"aether/internal/omarchy"
	"aether/internal/theme"
)

// The fixture is shared with frontend/tests/preview-roles.test.ts. Both tests
// check the same expected values. Keys of "expected" are colors.toml keys.
const previewRolesFixture = "frontend/tests/fixtures/preview-roles.json"

type previewRolesCase struct {
	Name      string            `json:"name"`
	Palette   []string          `json:"palette"`
	Extended  map[string]string `json:"extended"`
	LightMode bool              `json:"lightMode"`
	Expected  map[string]string `json:"expected"`
}

func TestPreviewRolesMatchColorsToml(t *testing.T) {
	data, err := os.ReadFile(previewRolesFixture)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []previewRolesCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 3 {
		t.Fatalf("fixture has %d cases, want 3", len(fixture.Cases))
	}

	for _, c := range fixture.Cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())

			var palette [16]string
			copy(palette[:], c.Palette)
			state := theme.NewThemeState()
			state.ExtendedColors = c.Extended
			state.LightMode = c.LightMode
			state.SetPalette(palette)

			out := filepath.Join(t.TempDir(), "themes", "roles")
			writer := theme.NewWriter(EmbeddedTemplates, "templates")
			if err := writer.GenerateOmarchyV4Only(state, theme.DefaultApplySettings(), out); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(out, "colors.toml"))
			if err != nil {
				t.Fatal(err)
			}
			got := omarchy.ParseColorsKV(string(raw))

			if len(c.Expected) == 0 {
				t.Fatal("fixture has no expected values")
			}
			for key, want := range c.Expected {
				if got[key] != want {
					t.Errorf("colors.toml %s = %q, fixture wants %q", key, got[key], want)
				}
			}
		})
	}
}
