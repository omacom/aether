package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"sync"

	"golang.org/x/image/draw"

	"aether/internal/extraction"
	"aether/internal/omarchy"
	"aether/internal/theme"
	"aether/internal/wallpaper"
)

// GetDominantColors returns up to 8 dominant colors of an image with their
// share of the sampled pixels.
func (a *App) GetDominantColors(path string) ([]extraction.WeightedColor, error) {
	if !theme.IsImageFile(path) {
		return nil, fmt.Errorf("unsupported image file: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image: %w", err)
	}
	defer f.Close()
	img, err := wallpaper.DecodeImage(f)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	return extraction.DominantColorWeights(extraction.SamplePixels(img), 8)
}

// ExtractPalette builds a full editor palette from an image with one of the
// extraction modes. It changes no editor state.
func (a *App) ExtractPalette(path string, mode string, lightMode bool) (map[string]string, error) {
	if !theme.IsImageFile(path) {
		return nil, fmt.Errorf("unsupported image file: %s", path)
	}
	if mode == "" {
		mode = "normal"
	}
	palette, err := extraction.ExtractColors(path, lightMode, mode)
	if err != nil {
		return nil, err
	}
	return omarchy.EditorColorsFromPalette(palette, lightMode), nil
}

type thumbKey struct {
	path  string
	mtime int64
}

var (
	thumbMu    sync.Mutex
	thumbCache = map[thumbKey]string{}
)

// GetThumbnail returns a small JPEG data URL of an image for pickers.
func (a *App) GetThumbnail(path string) (string, error) {
	if !theme.IsImageFile(path) {
		return "", fmt.Errorf("unsupported image file: %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	key := thumbKey{path, info.ModTime().UnixNano()}
	thumbMu.Lock()
	if hit, ok := thumbCache[key]; ok {
		thumbMu.Unlock()
		return hit, nil
	}
	thumbMu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	src, err := wallpaper.DecodeImage(f)
	if err != nil {
		return "", fmt.Errorf("decode image: %w", err)
	}
	const width = 192
	b := src.Bounds()
	h := max(1, b.Dy()*width/max(1, b.Dx()))
	dst := image.NewRGBA(image.Rect(0, 0, width, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 80}); err != nil {
		return "", err
	}
	url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	thumbMu.Lock()
	thumbCache[key] = url
	thumbMu.Unlock()
	return url, nil
}
