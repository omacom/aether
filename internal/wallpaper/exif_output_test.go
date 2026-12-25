package wallpaper

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"aether/internal/platform"
)

// quadrantJPEG returns a JPEG with a red, green, blue and yellow quadrant, in
// reading order.
func quadrantJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{A: 255}
			switch {
			case x < w/2 && y < h/2:
				c.R = 255
			case y < h/2:
				c.G = 255
			case x < w/2:
				c.B = 255
			default:
				c.R, c.G = 255, 255
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// exifPayload returns an APP1 payload with only the orientation tag.
func exifPayload(order binary.AppendByteOrder, orientation uint16) []byte {
	mark := "II"
	if order == binary.AppendByteOrder(binary.BigEndian) {
		mark = "MM"
	}
	b := append([]byte("Exif\x00\x00"), mark...)
	b = order.AppendUint16(b, 42)
	b = order.AppendUint32(b, 8)
	b = order.AppendUint16(b, 1)
	b = order.AppendUint16(b, 0x0112)
	b = order.AppendUint16(b, 3)
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, orientation)
	b = order.AppendUint16(b, 0)
	return order.AppendUint32(b, 0)
}

// withAPP1 inserts the payloads as APP1 segments after the SOI marker.
func withAPP1(data []byte, payloads ...[]byte) []byte {
	out := append([]byte(nil), data[:2]...)
	for _, p := range payloads {
		out = append(out, 0xFF, 0xE1)
		out = binary.BigEndian.AppendUint16(out, uint16(len(p)+2))
		out = append(out, p...)
	}
	return append(out, data[2:]...)
}

func isolateDirs(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func decodeFile(t *testing.T, path string) image.Image {
	t.Helper()
	img, release, err := loadImage(path)
	defer release()
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return img
}

// corners names the color of the top left, top right, bottom left and bottom
// right corner.
func corners(img image.Image) string {
	b := img.Bounds()
	out := ""
	for _, p := range []image.Point{
		{b.Min.X + 1, b.Min.Y + 1}, {b.Max.X - 2, b.Min.Y + 1},
		{b.Min.X + 1, b.Max.Y - 2}, {b.Max.X - 2, b.Max.Y - 2},
	} {
		r, g, bl, _ := img.At(p.X, p.Y).RGBA()
		switch {
		case r > 0x8000 && g > 0x8000:
			out += "Y"
		case r > g && r > bl:
			out += "R"
		case g > r && g > bl:
			out += "G"
		default:
			out += "B"
		}
	}
	return out
}

// derived makes the thumbnail, the preview and the blurred variant.
func derived(t *testing.T, src string) map[string]string {
	t.Helper()
	thumb, err := GetThumbnail(src)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := GetPreview(src)
	if err != nil {
		t.Fatal(err)
	}
	if !IsPreviewCached(src) {
		t.Fatal("new preview is not reported as cached")
	}
	blurred, err := CreateBlurredVariant(src, platform.BlurDir())
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"thumbnail": thumb, "preview": preview, "blurred": blurred}
}

func checkDerived(t *testing.T, paths map[string]string, wantCorners string, portrait bool) {
	t.Helper()
	sizes := map[string]image.Point{"thumbnail": {300, 150}, "preview": {800, 400}, "blurred": {1280, 640}}
	for kind, path := range paths {
		img := decodeFile(t, path)
		want := sizes[kind]
		if portrait {
			want.X, want.Y = want.Y, want.X
		}
		if got := img.Bounds().Size(); got != want {
			t.Errorf("%s size = %v, want %v", kind, got, want)
		}
		if got := corners(img); got != wantCorners {
			t.Errorf("%s corners = %s, want %s", kind, got, wantCorners)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("Exif\x00")) {
			t.Errorf("%s keeps an EXIF tag, so the webview turns it again", kind)
		}
	}
}

// orientationCorners is the upright form of an RGBY image for each tag value.
var orientationCorners = [9]string{1: "RGBY", "GRYB", "YBGR", "BYRG", "RBGY", "BRYG", "YGBR", "GYRB"}

func TestDerivedImagesFollowOrientation(t *testing.T) {
	isolateDirs(t)
	raw := quadrantJPEG(t, 1280, 640)
	for orientation := 1; orientation <= 8; orientation++ {
		for _, order := range []binary.AppendByteOrder{binary.LittleEndian, binary.BigEndian} {
			// One rotation is enough to cover the big-endian form.
			if order == binary.AppendByteOrder(binary.BigEndian) && orientation != 6 {
				continue
			}
			t.Run(fmt.Sprintf("%d-%v", orientation, order), func(t *testing.T) {
				data := withAPP1(raw, exifPayload(order, uint16(orientation)))
				src := writeFile(t, "photo.jpg", data)
				checkDerived(t, derived(t, src), orientationCorners[orientation], orientation >= 5)
				after, err := os.ReadFile(src)
				if err != nil || !bytes.Equal(after, data) {
					t.Fatalf("source photo changed, error %v", err)
				}
			})
		}
	}
}

func TestDerivedImagesWithXMPBeforeEXIF(t *testing.T) {
	isolateDirs(t)
	data := withAPP1(quadrantJPEG(t, 1280, 640),
		[]byte("http://ns.adobe.com/xap/1.0/\x00<x:xmpmeta/>"),
		exifPayload(binary.LittleEndian, 6))
	// The content decides the type, not the extension.
	checkDerived(t, derived(t, writeFile(t, "photo.png", data)), orientationCorners[6], true)
}

// legacyPaths returns the cache names of earlier versions.
func legacyPaths(t *testing.T, src string) map[string]string {
	t.Helper()
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	name := func(suffix string) string {
		return filepath.Join(platform.ThumbnailDir(), fmt.Sprintf("%x.png", md5.Sum([]byte(src+suffix))))
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("v1|%s|%d|%d|640|32", src, info.Size(), info.ModTime().UnixNano())))
	return map[string]string{
		"thumbnail": name(""),
		"preview":   name("-preview"),
		"blurred":   filepath.Join(platform.BlurDir(), "photo-blurred-"+hex.EncodeToString(sum[:8])+".jpg"),
	}
}

func TestUnrotatedImagesKeepCacheNames(t *testing.T) {
	isolateDirs(t)
	raw := quadrantJPEG(t, 1280, 640)
	var pngData bytes.Buffer
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	damaged := exifPayload(binary.LittleEndian, 6)
	for name, data := range map[string][]byte{
		"no tag":     raw,
		"tag 1":      withAPP1(raw, exifPayload(binary.LittleEndian, 1)),
		"tag 9":      withAPP1(raw, exifPayload(binary.LittleEndian, 9)),
		"cut EXIF":   withAPP1(raw, damaged[:20]),
		"other type": pngData.Bytes(),
	} {
		t.Run(name, func(t *testing.T) {
			src := writeFile(t, "photo.jpg", data)
			got, want := derived(t, src), legacyPaths(t, src)
			for kind := range want {
				if got[kind] != want[kind] {
					t.Errorf("%s path = %s, want %s", kind, got[kind], want[kind])
				}
			}
			checkDerived(t, got, "RGBY", false)
		})
	}
}

func TestSidewaysCacheFromEarlierVersionIsReplaced(t *testing.T) {
	isolateDirs(t)
	src := writeFile(t, "photo.jpg", withAPP1(quadrantJPEG(t, 1280, 640), exifPayload(binary.LittleEndian, 6)))
	stale := legacyPaths(t, src)
	for _, path := range stale {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("sideways"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if IsPreviewCached(src) {
		t.Error("sideways preview is reported as cached")
	}
	got := derived(t, src)
	for kind := range stale {
		if got[kind] == stale[kind] {
			t.Errorf("%s reuses the sideways file", kind)
		}
	}
	checkDerived(t, got, orientationCorners[6], true)
}

// The palette comes from DecodeImage, so it must ignore the tag.
func TestDecodeImageIgnoresOrientation(t *testing.T) {
	raw := quadrantJPEG(t, 64, 32)
	want := decodeFile(t, writeFile(t, "plain.jpg", raw)).(*image.YCbCr)
	got := decodeFile(t, writeFile(t, "tagged.jpg", withAPP1(raw, exifPayload(binary.LittleEndian, 6)))).(*image.YCbCr)
	if got.Rect != want.Rect || !bytes.Equal(got.Y, want.Y) || !bytes.Equal(got.Cb, want.Cb) || !bytes.Equal(got.Cr, want.Cr) {
		t.Error("orientation tag changes the decoded pixels")
	}
}

// A rotated thumbnail must not need a second copy of the source pixels.
func TestRotatedThumbnailMemory(t *testing.T) {
	isolateDirs(t)
	raw := quadrantJPEG(t, 4000, 3000) // A second copy needs 48 MB.
	allocated := func(orientation uint16) uint64 {
		src := writeFile(t, "photo.jpg", withAPP1(raw, exifPayload(binary.LittleEndian, orientation)))
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if _, err := GetThumbnail(src); err != nil {
			t.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	upright, rotated := allocated(1), allocated(6)
	if rotated > upright+4<<20 {
		t.Errorf("tag 6 allocates %d bytes, tag 1 allocates %d bytes", rotated, upright)
	}
}
