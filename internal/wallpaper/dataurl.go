package wallpaper

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

// MaxDataURLBytes limits the decoded size of an image data URL.
const MaxDataURLBytes int64 = 16 << 20

// DecodeDataURL decodes a base64 image data URL such as
// "data:image/png;base64,...". It accepts image MIME types only and rejects a
// payload larger than maxBytes after decoding.
func DecodeDataURL(dataURL string, maxBytes int64) ([]byte, error) {
	const prefix = "data:"
	if !strings.HasPrefix(dataURL, prefix) {
		return nil, fmt.Errorf("not a data URL")
	}
	header, payload, ok := strings.Cut(dataURL[len(prefix):], ",")
	if !ok {
		return nil, fmt.Errorf("malformed data URL")
	}
	parts := strings.Split(header, ";")
	mime := strings.ToLower(strings.TrimSpace(parts[0]))
	if !strings.HasPrefix(mime, "image/") {
		return nil, fmt.Errorf("data URL is not an image")
	}
	if parts[len(parts)-1] != "base64" {
		return nil, fmt.Errorf("data URL is not base64")
	}
	// Reject early on the encoded length: 4 chars decode to at most 3 bytes.
	if int64(len(payload))/4*3 > maxBytes+3 {
		return nil, fmt.Errorf("image data is too large")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 data: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("image data is too large")
	}
	return data, nil
}

// WriteDataURLFile decodes an image data URL and writes it to path. The parent
// folder must exist.
func WriteDataURLFile(dataURL, path string) error {
	data, err := DecodeDataURL(dataURL, MaxDataURLBytes)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
