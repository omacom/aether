package wallpaper

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestScanDefaultDirsIncludesCameraAndPicturesWithoutDuplicates(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("OMARCHY_CAMERA_PICTURES_DIR", "")

	camDir := filepath.Join(home, "Pictures", "Camera")
	picDir := filepath.Join(home, "Pictures")
	wallDir := filepath.Join(home, "Wallpapers")
	for _, d := range []string{camDir, wallDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	camPhoto := filepath.Join(camDir, "IMG-001.jpg")
	picPhoto := filepath.Join(picDir, "holiday.png")
	wallPhoto := filepath.Join(wallDir, "miasma.webp")
	for _, f := range []string{camPhoto, picPhoto, wallPhoto} {
		if err := os.WriteFile(f, []byte("img"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	items, err := ScanDefaultDirs()
	if err != nil {
		t.Fatalf("ScanDefaultDirs() error = %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d items (%+v), want 3 deduplicated items", len(items), items)
	}

	byPath := make(map[string]string, len(items))
	for _, it := range items {
		byPath[it.Path] = it.Name
	}
	if got := byPath[camPhoto]; got != filepath.Join("Camera", "IMG-001.jpg") {
		t.Errorf("camera photo name = %q, want Camera/IMG-001.jpg", got)
	}
	if got := byPath[picPhoto]; got != filepath.Join("Pictures", "holiday.png") {
		t.Errorf("pictures photo name = %q, want Pictures/holiday.png", got)
	}
	if got := byPath[wallPhoto]; got != "miasma.webp" {
		t.Errorf("wallpaper name = %q, want miasma.webp", got)
	}
}

func injectJPEGExifOrientation(rawJPEG []byte, orient uint16) []byte {
	// Minimal little-endian TIFF with 1 IFD entry for Orientation (0x0112).
	var tiff bytes.Buffer
	tiff.WriteString("Exif\x00\x00")
	tiff.WriteString("II")
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(42))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(8))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(1))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(3))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(1))
	_ = binary.Write(&tiff, binary.LittleEndian, orient)
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(0))

	payload := tiff.Bytes()
	var out bytes.Buffer
	out.Write(rawJPEG[:2]) // SOI
	out.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(payload)+2))
	out.Write(payload)
	out.Write(rawJPEG[2:])
	return out.Bytes()
}

func TestDecodeImageHonorsJPEGOrientation6(t *testing.T) {
	// Source 40x20 landscape image with EXIF Orientation 6 (rotate 90 CW)
	// should decode as 20x40 portrait.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "rotated.jpg")
	if err := os.WriteFile(path, injectJPEGExifOrientation(raw.Bytes(), 6), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := loadImage(path)
	if err != nil {
		t.Fatalf("loadImage() error = %v", err)
	}
	b := loaded.Bounds()
	if b.Dx() != 20 || b.Dy() != 40 {
		t.Fatalf("oriented bounds = %dx%d, want 20x40", b.Dx(), b.Dy())
	}
}

func TestDecodeImageHonorsJPEGOrientationAfterXMPAPP1(t *testing.T) {
	// Prepend a non-EXIF XMP APP1 segment before the EXIF Orientation=6 APP1
	// segment; readJPEGOrientation must skip XMP and still honor EXIF.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 40, G: 140, B: 220, A: 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	withExif := injectJPEGExifOrientation(raw.Bytes(), 6)
	xmpPayload := []byte("http://ns.adobe.com/xap/1.0/\x00<x:xmpmeta/>")
	var combined bytes.Buffer
	combined.Write(withExif[:2]) // SOI
	combined.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&combined, binary.BigEndian, uint16(len(xmpPayload)+2))
	combined.Write(xmpPayload)
	combined.Write(withExif[2:])

	path := filepath.Join(t.TempDir(), "xmp-then-exif.jpg")
	if err := os.WriteFile(path, combined.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := loadImage(path)
	if err != nil {
		t.Fatalf("loadImage() error = %v", err)
	}
	b := loaded.Bounds()
	if b.Dx() != 20 || b.Dy() != 40 {
		t.Fatalf("oriented bounds after XMP APP1 = %dx%d, want 20x40", b.Dx(), b.Dy())
	}
}
