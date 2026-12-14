package extraction

import (
	"image"
	stdcolor "image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"aether/internal/wallpaper"
)

func writeBandsPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 160, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, stdcolor.NRGBA{
				R: uint8(x * 255 / 159),
				G: uint8(y * 255 / 99),
				B: uint8((x*7 + y*3) % 256),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestPaletteFromPixelsEqualsExtractColors(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "bands.png")
	writeBandsPNG(t, path)

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, release, err := wallpaper.DecodeImage(f)
	if err != nil {
		t.Fatal(err)
	}
	pixels := SamplePixels(img)
	release()

	for _, mode := range []string{"normal", "pastel", "muted"} {
		for _, light := range []bool{false, true} {
			want, err := ExtractColors(path, light, mode)
			if err != nil {
				t.Fatalf("ExtractColors(%s, %v): %v", mode, light, err)
			}
			got, err := PaletteFromPixels(pixels, light, mode)
			if err != nil {
				t.Fatalf("PaletteFromPixels(%s, %v): %v", mode, light, err)
			}
			if got != want {
				t.Errorf("mode %s light %v: PaletteFromPixels differs from ExtractColors\n got %v\nwant %v", mode, light, got, want)
			}
		}
	}
}

func TestPaletteFromPixelsRejectsBadInput(t *testing.T) {
	if _, err := PaletteFromPixels(nil, false, "normal"); err == nil {
		t.Error("want an error for no pixels")
	}
	if _, err := PaletteFromPixels(nil, false, "nope"); err == nil {
		t.Error("want an error for an unknown mode")
	}
}
