package base16

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	"aether/internal/blueprint"
	"aether/internal/color"
)

var hex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func TestEveryFileParses(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range list {
		if p.ID == "" || p.Name == "" {
			t.Fatalf("empty id or name: %+v", p)
		}
		if seen[p.ID] {
			t.Fatalf("duplicate id %q", p.ID)
		}
		seen[p.ID] = true
		if len(p.Colors) != 16 {
			t.Fatalf("%s: %d colors", p.ID, len(p.Colors))
		}
		for _, c := range p.Colors {
			if !hex.MatchString(c) {
				t.Fatalf("%s: bad color %q", p.ID, c)
			}
		}
	}
}

func TestCountEqualsSource(t *testing.T) {
	src, err := os.ReadFile("schemes/SOURCE.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^- Files: (\d+)`).FindSubmatch(src)
	if m == nil {
		t.Fatal("SOURCE.md has no Files line")
	}
	want, _ := strconv.Atoi(string(m[1]))
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != want {
		t.Fatalf("List has %d schemes, SOURCE.md says %d", len(list), want)
	}
	disk, _ := filepath.Glob("schemes/*.y*ml")
	if len(disk) != want {
		t.Fatalf("folder has %d files, SOURCE.md says %d", len(disk), want)
	}
}

func TestSortedByName(t *testing.T) {
	list, _ := List()
	for i := 1; i < len(list); i++ {
		if len(list[i-1].Name) > 0 && list[i-1].Name == list[i].Name && list[i-1].ID > list[i].ID {
			t.Fatalf("unstable order at %d", i)
		}
	}
}

// The colors of a preset equal the main file import of the same file.
func TestColorsEqualFileImport(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, p := range list {
		var path string
		for _, ext := range []string{".yaml", ".yml"} {
			if _, err := os.Stat(filepath.Join("schemes", p.ID+ext)); err == nil {
				path = filepath.Join("schemes", p.ID+ext)
			}
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tmp := filepath.Join(dir, filepath.Base(path))
		if err := os.WriteFile(tmp, data, 0o600); err != nil {
			t.Fatal(err)
		}
		bp, err := blueprint.ImportBase16(tmp)
		if err != nil {
			t.Fatalf("%s: %v", p.ID, err)
		}
		if !reflect.DeepEqual(bp.Palette.Colors, p.Colors) {
			t.Fatalf("%s: preset %v, import %v", p.ID, p.Colors, bp.Palette.Colors)
		}
	}
}

func TestLicenseBundled(t *testing.T) {
	data, err := files.ReadFile("schemes/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("empty LICENSE")
	}
}

func TestDisplayNameFromNameLine(t *testing.T) {
	list, _ := List()
	for _, p := range list {
		if p.ID == "cyberpunk" && p.Name != "Cyberpunk" {
			t.Fatalf("name %q", p.Name)
		}
	}
}

// The preset cards read LightMode. It must agree with the brightness of the
// background for every bundled scheme.
func TestPresetLightMode(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	light := 0
	for _, p := range list {
		rgb := color.HexToRGB(p.Colors[0])
		want := (rgb.R*299+rgb.G*587+rgb.B*114)/1000 > 128
		if p.LightMode != want {
			t.Errorf("%s: LightMode = %v, brightness of %s says %v", p.ID, p.LightMode, p.Colors[0], want)
		}
		if p.LightMode {
			light++
		}
	}
	if light == 0 || light == len(list) {
		t.Fatalf("%d of %d schemes are light", light, len(list))
	}
}
