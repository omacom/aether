package blueprint

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"aether/internal/platform"
)

func TestLoadAllJSON(t *testing.T) {
	svc := newTestService(t)
	for _, name := range []string{"Night Sky", "Sunrise"} {
		if err := svc.Save(name, testBlueprint()); err != nil {
			t.Fatal(err)
		}
	}
	bps, err := svc.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if len(bps) != 2 {
		t.Fatalf("loaded %d blueprints, want 2", len(bps))
	}

	// Test JSON serialization (what Wails does)
	data, err := json.Marshal(bps)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	// Test round-trip
	var decoded []Blueprint
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}
	for i := range bps {
		if bps[i].Path != filepath.Join(svc.dir, bps[i].Filename) || bps[i].Timestamp == 0 {
			t.Errorf("missing blueprint metadata: %+v", bps[i])
		}
		bps[i].Path = ""
		bps[i].Filename = ""
	}
	if !reflect.DeepEqual(decoded, bps) {
		t.Errorf("JSON round trip changed blueprints: %+v", decoded)
	}
}

func TestDeleteRequiresUnambiguousFullName(t *testing.T) {
	for _, tt := range []struct {
		name       string
		query      string
		names      []string
		wantDelete string
		wantError  string
	}{
		{"empty", "", []string{"Night Sky"}, "", "must not be empty"},
		{"whitespace", " \t\n", []string{"Night Sky"}, "", "must not be empty"},
		{"unique substring", "Night", []string{"Night Sky"}, "", "not found"},
		{"ambiguous substring", "Night", []string{"Night Sky", "Night Sea"}, "", "not found"},
		{"filename is not display name", "first", []string{"Night Sky"}, "", "not found"},
		{"unknown", "Missing", []string{"Night Sky"}, "", "not found"},
		{"path traversal", "../first", []string{"Night Sky"}, "", "not found"},
		{"full name", "Night Sky", []string{"Night Sky", "Night Sky Bright"}, "first.json", ""},
		{"case insensitive", "NIGHT SKY", []string{"Night Sky", "Sunrise"}, "first.json", ""},
		{"duplicate display names", "Night Sky", []string{"Night Sky", "Night Sky"}, "", "ambiguous"},
		{"case ambiguous", "Night Sky", []string{"Night Sky", "night sky"}, "", "ambiguous"},
		{"legacy filename fallback", "FIRST", []string{"", "Sunrise"}, "first.json", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(t)
			originals := make(map[string]string)
			for i, name := range tt.names {
				bp := testBlueprint()
				bp.Name = name
				data, err := json.Marshal(bp)
				if err != nil {
					t.Fatal(err)
				}
				filename := []string{"first.json", "second.json"}[i]
				path := filepath.Join(svc.dir, filename)
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
				originals[filename] = string(data)
			}

			err := svc.Delete(tt.query)
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("Delete(%q) error = %v, want %q", tt.query, err, tt.wantError)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			for filename, original := range originals {
				data, err := os.ReadFile(filepath.Join(svc.dir, filename))
				if filename == tt.wantDelete {
					if !os.IsNotExist(err) {
						t.Errorf("%s was not deleted: %v", filename, err)
					}
				} else if err != nil || string(data) != original {
					t.Errorf("unselected blueprint %s changed: %v", filename, err)
				}
			}
		})
	}
}

func TestFindByNameRetainsFuzzyLookup(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Save("Night Sky", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	bp, err := svc.FindByName("night")
	if err != nil || bp == nil || bp.Name != "Night Sky" {
		t.Fatalf("fuzzy lookup = %+v, %v", bp, err)
	}
}

func TestSaveReplacesImportedBlueprint(t *testing.T) {
	svc := newTestService(t)
	imported := testBlueprint()
	imported.Name = "Ocean"
	if _, err := SaveImported(&imported); err != nil {
		t.Fatal(err)
	}
	edited := testBlueprint()
	edited.Palette.Colors[0] = "#654321"
	if err := svc.Save("Ocean", edited); err != nil {
		t.Fatal(err)
	}
	bps, err := svc.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(bps) != 1 || bps[0].Palette.Colors[0] != "#654321" {
		t.Fatalf("saving over an import left %d blueprints: %+v", len(bps), bps)
	}
}

func TestSaveKeepsBlueprintsThatShareAName(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Save("Ocean-Sky", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	shared := testBlueprint()
	shared.Name = "Ocean Sky"
	for _, file := range []string{"Ocean_imported_1.json", "Ocean_imported_2.json"} {
		if err := platform.WriteJSON(filepath.Join(svc.dir, file), shared); err != nil {
			t.Fatal(err)
		}
	}
	edited := testBlueprint()
	for _, color := range []string{"#112233", "#654321"} {
		edited.Palette.Colors[0] = color
		if err := svc.Save(shared.Name, edited); err != nil {
			t.Fatal(err)
		}
	}
	bps, err := svc.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, bp := range bps {
		if changed := bp.Palette.Colors[0] == "#654321"; changed != (bp.Filename == "Ocean-Sky_2.json") {
			t.Errorf("saving a shared name changed the wrong file: %s, changed %v", bp.Filename, changed)
		}
	}
	if len(bps) != 4 {
		t.Errorf("found %d blueprints, want 4", len(bps))
	}
}

// Replaces must agree with Save, or the app asks to override and then makes a
// new file.
func TestReplacesMatchesTheSave(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Save("Ocean 2", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	shared := testBlueprint()
	shared.Name = "Sky"
	for _, file := range []string{"Sky_imported_1.json", "Sky_imported_2.json"} {
		if err := platform.WriteJSON(filepath.Join(svc.dir, file), shared); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name string
		want bool
	}{
		{"Oce", false},
		{"ocean 2", true},
		{"Sky", false}, // 2 old duplicates: the save makes Sky.json.
		{"Sky", true},  // The save then replaces Sky.json.
	} {
		before, err := svc.LoadAll()
		if err != nil {
			t.Fatal(err)
		}
		replaces, err := svc.Replaces(tt.name)
		if err != nil || replaces != tt.want {
			t.Fatalf("Replaces(%q) = %v, %v; want %v", tt.name, replaces, err, tt.want)
		}
		if err := svc.Save(tt.name, testBlueprint()); err != nil {
			t.Fatal(err)
		}
		after, err := svc.LoadAll()
		if err != nil {
			t.Fatal(err)
		}
		if replaced := len(after) == len(before); replaced != replaces {
			t.Fatalf("Save(%q) replaced = %v, Replaces = %v", tt.name, replaced, replaces)
		}
	}
}

func TestDeleteFileRemovesOneOfTwoWithTheSameName(t *testing.T) {
	svc := newTestService(t)
	shared := testBlueprint()
	shared.Name = "Sky"
	for _, file := range []string{"a.json", "b.json"} {
		if err := platform.WriteJSON(filepath.Join(svc.dir, file), shared); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Delete("Sky"); err == nil || !strings.Contains(err.Error(), "a.json") || !strings.Contains(err.Error(), "b.json") {
		t.Fatalf("Delete = %v, want an error that names both files", err)
	}
	for _, file := range []string{"", "Sky", "../blueprints/a.json", "missing.json"} {
		if err := svc.DeleteFile(file); err == nil {
			t.Fatalf("DeleteFile(%q) returned no error", file)
		}
	}
	if err := svc.DeleteFile("b.json"); err != nil {
		t.Fatal(err)
	}
	if bps, err := svc.LoadAll(); err != nil || len(bps) != 1 || bps[0].Filename != "a.json" {
		t.Fatalf("blueprints = %+v, %v", bps, err)
	}
}

func TestSaveDoesNotWaitForeverForTheLock(t *testing.T) {
	svc := newTestService(t)
	timeout := platform.LockTimeout
	t.Cleanup(func() { platform.LockTimeout = timeout })
	platform.LockTimeout = 50 * time.Millisecond

	held, err := platform.LockDir(svc.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := svc.Save("Sky", testBlueprint()); err == nil || !strings.Contains(err.Error(), "lock") {
		t.Fatalf("Save = %v, want a lock error", err)
	}
}

func TestSaveKeepsBlueprintWithTheSameFileName(t *testing.T) {
	svc := newTestService(t)
	// Both names give Ocean-Sky.json.
	names := []string{"Ocean-Sky", "Ocean Sky"}
	for range 2 {
		for _, name := range names {
			if err := svc.Save(name, testBlueprint()); err != nil {
				t.Fatal(err)
			}
		}
	}
	bps, err := svc.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if found := findNamed(bps, name); len(found) != 1 {
			t.Errorf("found %d blueprints named %q, want 1", len(found), name)
		}
	}
}

func TestSaveKeepsDanglingSymlink(t *testing.T) {
	s := newTestService(t)
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(s.dir, "Night.json")
	target := filepath.Join(t.TempDir(), "gone.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	path, err := s.availablePath("Night", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(s.dir, "Night_2.json"); path != want {
		t.Errorf("availablePath = %q, want %q", path, want)
	}
}

func TestSavePreservesUnreadableBlueprint(t *testing.T) {
	svc := newTestService(t)
	path := filepath.Join(svc.dir, "Ocean-Sky.json")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := svc.Save("Ocean Sky", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "{" {
		t.Fatalf("saving replaced an unrecognized file: %q, %v", data, err)
	}
}

func TestSaveFailurePreservesBlueprint(t *testing.T) {
	svc := newTestService(t)
	if err := svc.Save("Night Sky", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(svc.dir, "Night-Sky.json")
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	unmarshalable := testBlueprint()
	unmarshalable.Adjustments = map[string]float64{"brightness": math.NaN()}
	for _, bp := range []Blueprint{{}, unmarshalable} {
		if err := svc.Save("Night Sky", bp); err == nil {
			t.Fatal("expected invalid blueprint save to fail")
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != string(original) {
			t.Fatalf("failed save damaged blueprint: %v", err)
		}
	}
	if err := svc.Save("Night Sky", testBlueprint()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("save changed private permissions: %v, %v", info, err)
	}
	entries, err := os.ReadDir(svc.dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected blueprint directory contents: %v, %v", entries, err)
	}
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	return NewService()
}

func testBlueprint() Blueprint {
	colors := make([]string, 16)
	for i := range colors {
		colors[i] = "#123456"
	}
	return Blueprint{Palette: PaletteData{Colors: colors}}
}

// A blueprint from main can hold an icon theme. It loads and Aether ignores
// the value, even when the value is not valid.
func TestLoadAllIgnoresOldIconTheme(t *testing.T) {
	colors := strings.TrimSuffix(strings.Repeat(`"#123456",`, 16), ",")
	for name, icon := range map[string]string{
		"explicit":  `{"mode":"explicit","id":"Papirus"}`,
		"invalid":   `{"mode":"explicit","id":"../escape"}`,
		"bad-shape": `"Yaru-blue"`,
	} {
		t.Run(name, func(t *testing.T) {
			svc := newTestService(t)
			data := `{"name":"Old","palette":{"colors":[` + colors + `]},"iconTheme":` + icon + `,"timestamp":1}`
			if err := os.WriteFile(filepath.Join(svc.dir, "Old.json"), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
			bps, err := svc.LoadAll()
			if err != nil || len(bps) != 1 {
				t.Fatalf("LoadAll() = %d blueprints, %v; want 1, nil", len(bps), err)
			}
			if err := svc.Save("New", bps[0]); err != nil {
				t.Fatalf("Save: %v", err)
			}
			saved, err := os.ReadFile(filepath.Join(svc.dir, "New.json"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(saved), "iconTheme") {
				t.Errorf("saved blueprint holds iconTheme: %s", saved)
			}
		})
	}
}

func TestLoadExpandsShortColorsAndKeepsFile(t *testing.T) {
	svc := newTestService(t)
	bp := testBlueprint()
	bp.Name = "Short"
	bp.Palette.Colors[1] = "#f00"
	bp.Palette.ExtendedColors = map[string]string{"accent": "#AbC", "cursor": ""}
	bp.AppOverrides = map[string]map[string]string{"kitty": {"background": "#123"}}
	data, err := json.Marshal(bp)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(svc.dir, "short.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := svc.FindByName("Short")
	if err != nil || got == nil {
		t.Fatalf("FindByName = %v, %v", got, err)
	}
	if got.Palette.Colors[1] != "#ff0000" || got.AppOverrides["kitty"]["background"] != "#112233" {
		t.Errorf("colors %q, overrides %v", got.Palette.Colors[1], got.AppOverrides)
	}
	want := map[string]string{"accent": "#AAbbCC", "cursor": ""}
	if !reflect.DeepEqual(got.Palette.ExtendedColors, want) {
		t.Errorf("extended = %v, want %v", got.Palette.ExtendedColors, want)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(data) {
		t.Errorf("load changed the file: %v", err)
	}
}
