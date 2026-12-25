package wallpaper

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// endless repeats a byte pattern with no end.
type endless struct {
	pattern []byte
	i       int
}

func (e *endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = e.pattern[e.i%len(e.pattern)]
		e.i++
	}
	return len(p), nil
}

// patched returns a copy of an EXIF payload with other bytes at offset.
func patched(offset int, value ...byte) []byte {
	p := exifPayload(binary.LittleEndian, 6)
	copy(p[offset:], value)
	return p
}

func TestReadJPEGOrientationDamagedInput(t *testing.T) {
	soi := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	valid := withAPP1(soi, exifPayload(binary.LittleEndian, 6))
	if got := readJPEGOrientation(bytes.NewReader(valid)); got != 6 {
		t.Fatalf("valid input = %d, want 6", got)
	}
	cases := map[string][]byte{
		"empty":               nil,
		"not a JPEG":          []byte("GIF89a"),
		"SOI only":            soi[:2],
		"no marker":           {0xFF, 0xD8, 0x00, 0x01},
		"only fill bytes":     {0xFF, 0xD8, 0xFF, 0xFF, 0xFF},
		"length 0":            {0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x00},
		"length past the end": {0xFF, 0xD8, 0xFF, 0xE1, 0xFF, 0xFF, 'E'},
		"empty APP1":          withAPP1(soi, nil),
		"short header":        withAPP1(soi, []byte("Exif\x00\x00II")),
		"byte order":          withAPP1(soi, patched(6, 'X', 'X')),
		"magic number":        withAPP1(soi, patched(8, 0)),
		"IFD offset low":      withAPP1(soi, patched(10, 0)),
		"IFD offset large":    withAPP1(soi, patched(10, 0xFF, 0xFF, 0xFF, 0xFF)),
		"IFD offset at end":   withAPP1(soi, patched(10, 25)),
		"entry count large":   withAPP1(soi, patched(14, 0xFF, 0xFF, 0x00, 0x00)),
		"wrong type":          withAPP1(soi, patched(18, 4)),
		"value count large":   withAPP1(soi, patched(20, 0xFF, 0xFF, 0xFF, 0xFF)),
		"value 0":             withAPP1(soi, patched(24, 0)),
		"value 9":             withAPP1(soi, patched(24, 9)),
		"after image data":    append([]byte{0xFF, 0xD8, 0xFF, 0xDA}, valid[2:]...),
	}
	for name, data := range cases {
		if got := readJPEGOrientation(bytes.NewReader(data)); got != 1 {
			t.Errorf("%s = %d, want 1", name, got)
		}
	}
	for n := range 30 {
		if got := readJPEGOrientation(bytes.NewReader(valid[:n])); got != 1 {
			t.Errorf("cut at %d bytes = %d, want 1", n, got)
		}
	}
}

func TestReadJPEGOrientationStops(t *testing.T) {
	for name, pattern := range map[string][]byte{
		"fill bytes":       {0xFF},
		"restart markers":  {0xFF, 0xD0},
		"empty segments":   {0xFF, 0xE1, 0x00, 0x02},
		"comment segments": {0xFF, 0xFE, 0x00, 0x04, 0x00, 0x00},
	} {
		r := &countingReader{r: io.MultiReader(bytes.NewReader([]byte{0xFF, 0xD8}), &endless{pattern: pattern})}
		if got := readJPEGOrientation(r); got != 1 || r.n > maxExifScan {
			t.Errorf("%s: orientation %d after %d bytes", name, got, r.n)
		}
	}
}

func FuzzReadJPEGOrientation(f *testing.F) {
	soi := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	f.Add(withAPP1(soi, exifPayload(binary.LittleEndian, 6)))
	f.Add(withAPP1(soi, exifPayload(binary.BigEndian, 8)))
	f.Add(withAPP1(soi, patched(10, 0xFF, 0xFF, 0xFF, 0xFF)))
	f.Fuzz(func(t *testing.T, data []byte) {
		if got := readJPEGOrientation(bytes.NewReader(data)); got < 1 || got > 8 {
			t.Fatalf("orientation = %d", got)
		}
	})
}
