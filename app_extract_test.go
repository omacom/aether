package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStripes(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			c := color.RGBA{0xf5, 0xe2, 0xb9, 0xff}
			if x > 80 {
				c = color.RGBA{0x5a, 0x3a, 0x22, 0xff}
			}
			img.Set(x, y, c)
		}
	}
	path := filepath.Join(t.TempDir(), "wall.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGetDominantColors(t *testing.T) {
	a := NewApp()
	got, err := a.GetDominantColors(writeStripes(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0].Hex == "" {
		t.Fatalf("no dominant colors: %+v", got)
	}
	if _, err := a.GetDominantColors("/tmp/not-an-image.txt"); err == nil {
		t.Fatal("expected an error for a non-image path")
	}
}

func TestExtractPaletteFillsEditorKeys(t *testing.T) {
	a := NewApp()
	colors, err := a.ExtractPalette(writeStripes(t), "", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"background", "foreground", "accent", "red", "dark_background", "selection"} {
		if colors[k] == "" {
			t.Errorf("missing %s in %v", k, colors)
		}
	}
	if _, err := a.ExtractPalette(writeStripes(t), "nope", false); err == nil {
		t.Fatal("expected an error for an unknown mode")
	}
}

func TestGetThumbnail(t *testing.T) {
	a := NewApp()
	url, err := a.GetThumbnail(writeStripes(t))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(url, "data:image/jpeg;base64,") || len(url) > 40_000 {
		t.Fatalf("unexpected thumbnail: %d bytes, %.40s", len(url), url)
	}
	if _, err := a.GetThumbnail("/tmp/not-an-image.txt"); err == nil {
		t.Fatal("expected an error for a non-image path")
	}
}
