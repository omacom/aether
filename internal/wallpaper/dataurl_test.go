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
	if err := WriteDataURLFile(dataURL("image/png", []byte("abc")), path, MaxDataURLBytes); err != nil {
		t.Fatalf("WriteDataURLFile() error = %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "abc" {
		t.Errorf("file holds %q", b)
	}
}

func TestWriteDataURLFileRejectsPayloadOverLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	big := dataURL("image/png", []byte(strings.Repeat("x", 2048)))
	if err := WriteDataURLFile(big, path, 1024); err == nil {
		t.Fatal("want an error for a payload over the limit")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the file exists after a rejected write")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 0 {
		t.Errorf("the folder holds %d entries after a rejected write", len(entries))
	}
	// The same payload passes under a limit that is large enough.
	if err := WriteDataURLFile(big, path, 4096); err != nil {
		t.Fatalf("WriteDataURLFile() error = %v", err)
	}
}

func TestWriteDataURLFileMissingFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "a.png")
	if err := WriteDataURLFile(dataURL("image/png", []byte("abc")), path, MaxDataURLBytes); err == nil {
		t.Fatal("want an error for a folder that does not exist")
	}
}

func TestWriteDataURLFileRejectsNonImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	if err := WriteDataURLFile(dataURL("text/plain", []byte("abc")), path, MaxDataURLBytes); err == nil {
		t.Fatal("want an error for a non-image data URL")
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("no file may exist after a rejected write")
	}
}

func TestWriteDataURLFileReplacesSymlinkNotTarget(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "a.png")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip("symlinks are not available")
	}
	if err := WriteDataURLFile(dataURL("image/png", []byte("abc")), link, MaxDataURLBytes); err != nil {
		t.Fatalf("WriteDataURLFile() error = %v", err)
	}
	if b, _ := os.ReadFile(outside); string(b) != "keep" {
		t.Errorf("the file behind the symlink changed to %q", b)
	}
	if b, _ := os.ReadFile(link); string(b) != "abc" {
		t.Errorf("link path holds %q", b)
	}
}

func TestWriteDataURLFileLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteDataURLFile(dataURL("image/png", []byte("abc")), filepath.Join(dir, "a.png"), MaxDataURLBytes); err == nil {
		t.Fatal("want an error when the path is a folder")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("folder holds %d entries, want 1", len(entries))
	}
}
