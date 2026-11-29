package wallpaper

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dataURL(mime string, data []byte) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func TestDecodeDataURLValid(t *testing.T) {
	got, err := DecodeDataURL(dataURL("image/png", []byte("abc")), 1024)
	if err != nil {
		t.Fatalf("DecodeDataURL() error = %v", err)
	}
	if string(got) != "abc" {
		t.Errorf("got %q, want abc", got)
	}
}

func TestDecodeDataURLRejectsNonImage(t *testing.T) {
	for _, in := range []string{
		dataURL("text/plain", []byte("abc")),
		"data:image/png,abc",
		"https://example.com/a.png",
		"data:image/png;base64",
		dataURL("image/png", []byte("abc"))[:len("data:image/png;base64,")+2],
	} {
		if _, err := DecodeDataURL(in, 1024); err == nil {
			t.Errorf("DecodeDataURL(%.40q) returned no error", in)
		}
	}
}

func TestDecodeDataURLRejectsOversize(t *testing.T) {
	big := dataURL("image/png", []byte(strings.Repeat("x", 2048)))
	if _, err := DecodeDataURL(big, 1024); err == nil {
		t.Fatal("want an error for an oversize payload")
	}
}

func TestWriteDataURLFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	if err := WriteDataURLFile(dataURL("image/png", []byte("abc")), path); err != nil {
		t.Fatalf("WriteDataURLFile() error = %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "abc" {
		t.Errorf("file holds %q", b)
	}
}
