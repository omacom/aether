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

func injectJPEGExifOrientation(rawJPEG []byte, orient uint16, bigEndian bool) []byte {
	// Minimal TIFF (little-endian II or big-endian MM) with 1 IFD entry for Orientation (0x0112).
	var tiff bytes.Buffer
	tiff.WriteString("Exif\x00\x00")
	var bo binary.ByteOrder = binary.LittleEndian
	if bigEndian {
		tiff.WriteString("MM")
		bo = binary.BigEndian
	} else {
		tiff.WriteString("II")
	}
	_ = binary.Write(&tiff, bo, uint16(42))
	_ = binary.Write(&tiff, bo, uint32(8))
	_ = binary.Write(&tiff, bo, uint16(1))
	_ = binary.Write(&tiff, bo, uint16(0x0112))
	_ = binary.Write(&tiff, bo, uint16(3))
	_ = binary.Write(&tiff, bo, uint32(1))
	_ = binary.Write(&tiff, bo, orient)
	_ = binary.Write(&tiff, bo, uint16(0))
	_ = binary.Write(&tiff, bo, uint32(0))

	payload := tiff.Bytes()
	var out bytes.Buffer
	out.Write(rawJPEG[:2]) // SOI
	out.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(payload)+2))
	out.Write(payload)
	out.Write(rawJPEG[2:])
	return out.Bytes()
}

// quadrantTestJPEG builds a 40x20 JPEG with four distinct, high-contrast corners:
//
//	[ R | G ]
//	[ B | Y ]
//
// so tests can verify exact corner placement (not just width/height) for all
// EXIF orientations 1..8.
func quadrantTestJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	green := color.RGBA{R: 0, G: 255, B: 0, A: 255}
	blue := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	yellow := color.RGBA{R: 255, G: 255, B: 0, A: 255}
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			switch {
			case x < 20 && y < 10:
				img.SetRGBA(x, y, red)
			case x >= 20 && y < 10:
				img.SetRGBA(x, y, green)
			case x < 20 && y >= 10:
				img.SetRGBA(x, y, blue)
			default:
				img.SetRGBA(x, y, yellow)
			}
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 98}); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func classifyCorner(c color.Color) string {
	r, g, b, _ := c.RGBA()
	r8, g8, b8 := r>>8, g>>8, b>>8
	switch {
	case r8 > 180 && g8 > 180 && b8 < 80:
		return "Y"
	case r8 > 180 && g8 < 80 && b8 < 80:
		return "R"
	case r8 < 80 && g8 > 180 && b8 < 80:
		return "G"
	case r8 < 80 && g8 < 80 && b8 > 180:
		return "B"
	default:
		return "?"
	}
}

func assertCorners(t *testing.T, img image.Image, wantW, wantH int, wantTL, wantTR, wantBL, wantBR string) {
	t.Helper()
	b := img.Bounds()
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("bounds = %dx%d, want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	// Sample 4px inside each corner to avoid JPEG chroma block bleed at quadrant seams.
	gotTL := classifyCorner(img.At(b.Min.X+4, b.Min.Y+4))
	gotTR := classifyCorner(img.At(b.Max.X-5, b.Min.Y+4))
	gotBL := classifyCorner(img.At(b.Min.X+4, b.Max.Y-5))
	gotBR := classifyCorner(img.At(b.Max.X-5, b.Max.Y-5))
	if gotTL != wantTL || gotTR != wantTR || gotBL != wantBL || gotBR != wantBR {
		t.Fatalf("corners (TL,TR,BL,BR) = (%s,%s,%s,%s), want (%s,%s,%s,%s)",
			gotTL, gotTR, gotBL, gotBR, wantTL, wantTR, wantBL, wantBR)
	}
}

func TestDecodeImageHonorsAllJPEGOrientations(t *testing.T) {
	raw := quadrantTestJPEG(t)
	cases := []struct {
		orient             uint16
		bigEndian          bool
		wantW, wantH       int
		tl, tr, bl, br     string
	}{
		{1, false, 40, 20, "R", "G", "B", "Y"},
		{2, false, 40, 20, "G", "R", "Y", "B"},
		{3, false, 40, 20, "Y", "B", "G", "R"},
		{4, false, 40, 20, "B", "Y", "R", "G"},
		{5, false, 20, 40, "R", "B", "G", "Y"},
		{6, false, 20, 40, "B", "R", "Y", "G"},
		{6, true, 20, 40, "B", "R", "Y", "G"},
		{7, false, 20, 40, "Y", "G", "B", "R"},
		{8, false, 20, 40, "G", "Y", "R", "B"},
		{8, true, 20, 40, "G", "Y", "R", "B"},
	}

	dir := t.TempDir()
	for _, tc := range cases {
		endian := "II"
		if tc.bigEndian {
			endian = "MM"
		}
		t.Run("orient-"+string(rune('0'+tc.orient))+"-"+endian, func(t *testing.T) {
			path := filepath.Join(dir, "orient-"+string(rune('0'+tc.orient))+"-"+endian+".jpg")
			if err := os.WriteFile(path, injectJPEGExifOrientation(raw, tc.orient, tc.bigEndian), 0o644); err != nil {
				t.Fatal(err)
			}
			loaded, err := loadImage(path)
			if err != nil {
				t.Fatalf("loadImage() error = %v", err)
			}
			assertCorners(t, loaded, tc.wantW, tc.wantH, tc.tl, tc.tr, tc.bl, tc.br)
		})
	}
}

func TestDecodeImageHonorsJPEGOrientationAfterXMPAPP1(t *testing.T) {
	// Prepend a non-EXIF XMP APP1 segment before the EXIF Orientation=6 APP1
	// segment; readJPEGOrientation must skip XMP and still honor EXIF.
	raw := quadrantTestJPEG(t)
	withExif := injectJPEGExifOrientation(raw, 6, false)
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
	assertCorners(t, loaded, 20, 40, "B", "R", "Y", "G")
}

func TestExifRotatedCachesProduceUprightOutputs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	raw := quadrantTestJPEG(t)
	srcDir := t.TempDir()
	path := filepath.Join(srcDir, "camera-portrait.jpg")
	if err := os.WriteFile(path, injectJPEGExifOrientation(raw, 6, false), 0o644); err != nil {
		t.Fatal(err)
	}

	thumbPath, err := GetThumbnail(path)
	if err != nil {
		t.Fatalf("GetThumbnail() error = %v", err)
	}
	thumbImg, err := loadImage(thumbPath)
	if err != nil {
		t.Fatalf("load thumbnail: %v", err)
	}
	if thumbImg.Bounds().Dx() >= thumbImg.Bounds().Dy() {
		t.Fatalf("expected portrait thumbnail, got %v", thumbImg.Bounds())
	}

	previewPath, err := GetPreview(path)
	if err != nil {
		t.Fatalf("GetPreview() error = %v", err)
	}
	previewImg, err := loadImage(previewPath)
	if err != nil {
		t.Fatalf("load preview: %v", err)
	}
	if previewImg.Bounds().Dx() >= previewImg.Bounds().Dy() {
		t.Fatalf("expected portrait preview, got %v", previewImg.Bounds())
	}

	blurPath, err := CreateBlurredVariant(path, t.TempDir())
	if err != nil {
		t.Fatalf("CreateBlurredVariant() error = %v", err)
	}
	blurImg, err := loadImage(blurPath)
	if err != nil {
		t.Fatalf("load blurred variant: %v", err)
	}
	if blurImg.Bounds().Dx() >= blurImg.Bounds().Dy() {
		t.Fatalf("expected portrait blurred variant, got %v", blurImg.Bounds())
	}
}
