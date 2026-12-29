package main

import (
	"bytes"
	"encoding/base64"
	"image"
	stdcolor "image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"aether/internal/wallhaven"
)

func writeTwoColorPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			if x < 30 {
				img.Set(x, y, stdcolor.NRGBA{R: 255, A: 255})
			} else {
				img.Set(x, y, stdcolor.NRGBA{B: 255, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGetDominantColorsFromPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two.png")
	writeTwoColorPNG(t, path)

	got, err := (&App{}).GetDominantColors(path)
	if err != nil {
		t.Fatalf("GetDominantColors() error = %v", err)
	}
	if len(got) == 0 || len(got) > 6 {
		t.Fatalf("got %d entries", len(got))
	}
	sum := 0
	for i, c := range got {
		sum += c.Weight
		if i > 0 && c.Weight > got[i-1].Weight {
			t.Errorf("entries are not sorted by weight: %+v", got)
		}
	}
	if sum < 99 || sum > 101 {
		t.Errorf("weights sum to %d", sum)
	}
	if got[0].Hex[1:3] < "c8" || got[0].Hex[5:7] >= "3c" {
		t.Errorf("first color %s is not red", got[0].Hex)
	}
}

func TestGetDominantColorsFromDataURL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two.png")
	writeTwoColorPNG(t, path)
	data, _ := os.ReadFile(path)
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)

	got, err := (&App{}).GetDominantColors(url)
	if err != nil || len(got) == 0 {
		t.Fatalf("GetDominantColors(data URL) = %v, %v", got, err)
	}
}

func TestGetDominantColorsRejectsText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (&App{}).GetDominantColors(path); err == nil {
		t.Error("want an error for a text file")
	}
	if _, err := (&App{}).GetDominantColors("data:text/plain;base64,aGVsbG8="); err == nil {
		t.Error("want an error for a non-image data URL")
	}
}

func TestPreviewExtractColorsFromData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two.png")
	writeTwoColorPNG(t, path)
	data, _ := os.ReadFile(path)
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)

	got, err := (&App{}).PreviewExtractColorsFromData(url, false, "normal")
	if err != nil {
		t.Fatalf("PreviewExtractColorsFromData() error = %v", err)
	}
	for i, c := range got {
		if len(c) != 7 || c[0] != '#' {
			t.Errorf("color %d = %q is not a hex color", i, c)
		}
	}
	if _, err := (&App{}).PreviewExtractColorsFromData(url, true, "no-such-mode"); err == nil {
		t.Error("want an error for an unknown mode")
	}
}

func TestPreviewExtractColorsFromDataRejectsBadURL(t *testing.T) {
	for _, bad := range []string{
		"",
		"https://example.com/a.png",
		"data:text/plain;base64,aGVsbG8=",
		"data:image/png;base64,!!!",
		"data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("not an image")),
	} {
		if _, err := (&App{}).PreviewExtractColorsFromData(bad, false, "normal"); err == nil {
			t.Errorf("PreviewExtractColorsFromData(%.30q): want an error", bad)
		}
	}
}

func TestCacheWallhavenThumbnailRefusesOtherHosts(t *testing.T) {
	a := &App{wallhaven: wallhaven.NewClient()}
	for _, bad := range []string{
		"https://example.com/a.jpg",
		"http://th.wallhaven.cc/a.jpg",
		"file:///etc/passwd",
		"",
	} {
		if _, err := a.CacheWallhavenThumbnail(bad); err == nil {
			t.Errorf("CacheWallhavenThumbnail(%q): want an error", bad)
		}
	}
}

func TestGetWallhavenTagsRejectsInvalidID(t *testing.T) {
	a := &App{wallhaven: wallhaven.NewClient()}
	for _, bad := range []string{"", "../etc", "a/b", "a b"} {
		if _, err := a.GetWallhavenTags(bad); err == nil {
			t.Errorf("GetWallhavenTags(%q): want an error", bad)
		}
	}
}

func TestListBase16PresetsReturnsBundle(t *testing.T) {
	app := &App{}
	presets, err := app.ListBase16Presets()
	if err != nil {
		t.Fatal(err)
	}
	if len(presets) != 374 {
		t.Fatalf("got %d presets, want 374", len(presets))
	}
	for _, p := range presets {
		if p.ID == "" || p.Name == "" || len(p.Colors) != 16 {
			t.Fatalf("bad preset: %+v", p)
		}
	}
}

// Listing presets must not write a blueprint file.
func TestListBase16PresetsWritesNoFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if _, err := (&App{}).ListBase16Presets(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("listing wrote %d entries", len(entries))
	}
}

// A blueprint keeps the path of an edited wallpaper, so the next edit of the
// same wallpaper must leave that file alone.
func TestSaveDataURLToFileKeepsEarlierEdits(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	edit := func(content string) string {
		url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte(content))
		path, err := (&App{}).SaveDataURLToFile(url, "/a/b/sky.jpg")
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	dark := edit("dark")
	light := edit("light")
	if got, err := os.ReadFile(dark); err != nil || string(got) != "dark" {
		t.Errorf("the first edit holds %q, %v after the second, saved to %s", got, err, light)
	}
}

func TestSaveDataURLToFileNamesStayShort(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for _, name := range []string{"sky", strings.Repeat("ø", 125)} { // 250 bytes, near the limit of a file name
		path := "/a/b/" + name + ".jpg"
		for i := range 3 { // each an edit of the one before
			var err error
			path, err = (&App{}).SaveDataURLToFile("data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString([]byte{byte(i)}), path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(path, "_filtered") != 1 || !utf8.ValidString(path) {
				t.Errorf("edit %d is named %q", i, path)
			}
		}
	}
}

func TestImageCopyName(t *testing.T) {
	if got := imageCopyName("data:image/png;base64,AAAA", "/a/b/sky.jpg"); got != "sky_filtered.png" {
		t.Errorf("png name = %q", got)
	}
	if got := imageCopyName("data:image/jpeg;base64,AAAA", "/a/b/sky.png"); got != "sky_filtered.jpg" {
		t.Errorf("jpeg name = %q", got)
	}
}

func TestWriteImageCopy(t *testing.T) {
	dir := t.TempDir()
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("abc"))
	a := &App{}

	got, err := a.writeImageCopy(url, "")
	if err != nil || got != "" {
		t.Fatalf("cancel returned %q, %v", got, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("a cancel wrote a file")
	}

	path := filepath.Join(dir, "out.png")
	if got, err = a.writeImageCopy(url, path); err != nil || got != path {
		t.Fatalf("write returned %q, %v", got, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "abc" {
		t.Errorf("file holds %q", b)
	}

	if _, err = a.writeImageCopy(url, filepath.Join(dir, "missing", "x.png")); err == nil {
		t.Error("want an error for a folder that does not exist")
	}
	if _, err = a.writeImageCopy("data:text/plain;base64,AAAA", filepath.Join(dir, "t.png")); err == nil {
		t.Error("want an error for a non-image data URL")
	}
}

func TestSaveImageCopyRejectsBadDataBeforeDialog(t *testing.T) {
	// A nil context would fail in a dialog. A bad payload must return first.
	if _, err := (&App{}).SaveImageCopy("not a data url", "/a/b.png"); err == nil {
		t.Error("want an error")
	}
}

func TestWriteImageCopyAccepts17MiB(t *testing.T) {
	data := make([]byte, 17<<20)
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	path := filepath.Join(t.TempDir(), "big.png")
	a := &App{}
	if got, err := a.writeImageCopy(url, path); err != nil || got != path {
		t.Fatalf("write returned %q, %v", got, err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != int64(len(data)) {
		t.Errorf("file size = %v, %v", info, err)
	}
}
