package wallpaper

import (
	"strings"
	"testing"
)

func TestCheckMedia(t *testing.T) {
	media := map[string]string{
		"png":             "\x89PNG\r\n\x1a\n",
		"jpeg":            "\xff\xd8\xff\xe0",
		"gif87a":          "GIF87a",
		"gif89a":          "GIF89a",
		"webp":            "RIFF\x00\x00\x00\x00WEBPVP8 ",
		"avi":             "RIFF\x00\x00\x00\x00AVI LIST",
		"bmp":             "BM\x36\x00\x00\x00\x00\x00\x00\x00",
		"tiff le":         "II*\x00",
		"tiff be":         "MM\x00*",
		"jxl":             "\xff\x0a",
		"jxl box":         "\x00\x00\x00\x0cJXL \r\n",
		"webm and mkv":    "\x1a\x45\xdf\xa3",
		"avif":            "\x00\x00\x00\x1cftypavif",
		"mp4":             "\x00\x00\x00\x20ftypisom",
		"mov":             "\x00\x00\x00\x14ftypqt  ",
		"mov, no ftyp":    "\x00\x00\x00\x08wide",
		"mov, moov first": "\x00\x00\x10\x00moov",
	}
	for name, head := range media {
		if err := CheckMedia(strings.NewReader(head)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	other := map[string]string{
		"empty":            "",
		"ssh key":          "-----BEGIN OPENSSH PRIVATE KEY-----\n",
		"credentials":      "[default]\naws_access_key_id = x\n",
		"short":            "GIF",
		"text with BM":     "BMW_TOKEN=abcdef\n",
		"text with a box":  "keepfree = true\n",
		"wave, not avi":    "RIFF\x00\x00\x00\x00WAVEfmt ",
		"git lfs pointer":  "version https://git-lfs.github.com/spec/v1\n",
		"shell history":    "cat ~/.ssh/id_rsa\n",
		"binary key store": "\x00\x01\x02\x03\x04\x05\x06\x07",
	}
	for name, head := range other {
		if err := CheckMedia(strings.NewReader(head)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
