package main

import (
	"fmt"
	"os"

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
