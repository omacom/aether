package wallpaper

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// IsThemeWallpaper reports whether a file of a theme folder can be a wallpaper.
// It reads only the first bytes. The "._" files of macOS are never wallpapers.
func IsThemeWallpaper(file string) bool {
	if strings.HasPrefix(filepath.Base(file), "._") {
		return false
	}
	// Opening a pipe or a device would block or never end.
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return false
	}
	opened, err := os.Open(file)
	if err != nil {
		return false
	}
	defer opened.Close()
	return CheckMedia(opened) == nil
}

// CheckMedia reports whether r starts like a picture or a video, by content. It
// does not decode and has no size limit: it only tells a wallpaper apart from
// another file. CheckImage is the check for a file that Aether decodes.
func CheckMedia(r io.Reader) error {
	var head [16]byte
	n, err := io.ReadFull(r, head[:])
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}
	if !isMediaHeader(head[:n]) {
		return errors.New("not an image or a video")
	}
	return nil
}

func isMediaHeader(head []byte) bool {
	at := func(offset int, signature string) bool {
		return len(head) >= offset+len(signature) && string(head[offset:offset+len(signature)]) == signature
	}
	switch {
	case at(0, "\x89PNG\r\n\x1a\n"), at(0, "\xff\xd8\xff"), at(0, "GIF87a"), at(0, "GIF89a"),
		at(0, "RIFF") && (at(8, "WEBP") || at(8, "AVI ")),
		// The 4 reserved bytes of a BMP header are zero.
		at(0, "BM") && at(6, "\x00\x00\x00\x00"),
		at(0, "II*\x00"), at(0, "MM\x00*"), // TIFF
		at(0, "\xff\x0a"), at(0, "\x00\x00\x00\x0cJXL "),
		at(0, "\x1a\x45\xdf\xa3"), // WebM and Matroska
		at(4, "ftyp"):             // AVIF, HEIC, MP4 and MOV
		return true
	}
	// An older QuickTime file has no ftyp box. The size of its first box starts
	// with a zero byte, which a text file does not.
	return at(0, "\x00") && (at(4, "moov") || at(4, "mdat") || at(4, "wide") || at(4, "free") || at(4, "skip"))
}
