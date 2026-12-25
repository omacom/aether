package wallpaper

import (
	"crypto/md5"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	// Register decoders for common image formats.
	_ "image/gif"
	_ "image/jpeg"

	"golang.org/x/image/draw"

	"aether/internal/platform"
)

const thumbnailSize = 300
const previewSize = 800

// cachePath returns the cache file for an image. A rotated JPEG gets its own
// name, so a sideways file from an earlier version is not used. The name of
// each other image does not change.
func cachePath(imagePath, suffix string, orientation int) string {
	if orientation > 1 {
		suffix += fmt.Sprintf("|orientation=%d", orientation)
	}
	hash := fmt.Sprintf("%x", md5.Sum([]byte(imagePath+suffix)))
	return filepath.Join(platform.ThumbnailDir(), hash+".png")
}

// GetThumbnail returns a cached thumbnail path for the given image, generating
// it if the cache entry is missing or stale. The thumbnail is a 300x300 PNG
// stored in ~/.cache/aether/thumbnails/.
func GetThumbnail(imagePath string) (string, error) {
	orientation := Orientation(imagePath)
	thumbPath := cachePath(imagePath, "", orientation)

	// Check if the source image exists.
	srcInfo, err := os.Stat(imagePath)
	if err != nil {
		return "", fmt.Errorf("source image not found: %w", err)
	}

	// If a cached thumbnail exists and is newer than the source, return it.
	if thumbInfo, err := os.Stat(thumbPath); err == nil {
		if thumbInfo.ModTime().After(srcInfo.ModTime()) {
			return thumbPath, nil
		}
	}

	// Generate the thumbnail.
	if err := platform.EnsureDir(platform.ThumbnailDir()); err != nil {
		return "", fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	src, release, err := loadImage(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to load image %s: %w", imagePath, err)
	}
	defer release()
	thumb := applyOrientation(scaleThumbnail(src, thumbnailSize), orientation)

	if err := writePNG(thumbPath, thumb); err != nil {
		return "", fmt.Errorf("failed to write thumbnail: %w", err)
	}

	return thumbPath, nil
}

// GetPreview returns a cached preview path (800px) for the slider widget.
func GetPreview(imagePath string) (string, error) {
	orientation := Orientation(imagePath)
	previewPath := cachePath(imagePath, "-preview", orientation)

	srcInfo, err := os.Stat(imagePath)
	if err != nil {
		return "", fmt.Errorf("source image not found: %w", err)
	}

	if pInfo, err := os.Stat(previewPath); err == nil {
		if pInfo.ModTime().After(srcInfo.ModTime()) {
			return previewPath, nil
		}
	}

	if err := platform.EnsureDir(platform.ThumbnailDir()); err != nil {
		return "", fmt.Errorf("failed to create preview directory: %w", err)
	}

	src, release, err := loadImage(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to load image: %w", err)
	}
	defer release()
	preview := applyOrientation(scaleThumbnail(src, previewSize), orientation)
	if err := writePNG(previewPath, preview); err != nil {
		return "", fmt.Errorf("failed to write preview: %w", err)
	}

	return previewPath, nil
}

// IsPreviewCached returns true if a fresh preview exists for the given path.
func IsPreviewCached(imagePath string) bool {
	previewPath := cachePath(imagePath, "-preview", Orientation(imagePath))
	srcInfo, err := os.Stat(imagePath)
	if err != nil {
		return false
	}
	pInfo, err := os.Stat(previewPath)
	if err != nil {
		return false
	}
	return pInfo.ModTime().After(srcInfo.ModTime())
}

// loadImage opens and decodes an image file. Call release when the image is
// no longer used.
func loadImage(path string) (img image.Image, release func(), err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, func() {}, err
	}
	defer f.Close()

	return DecodeImage(f)
}

func writePNG(path string, img image.Image) error {
	out, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	if err := png.Encode(out, img); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), path)
}

// scaleThumbnail scales an image to fit within a size x size bounding box,
// preserving aspect ratio.
func scaleThumbnail(src image.Image, size int) *image.RGBA {
	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()

	if srcW == 0 || srcH == 0 {
		return image.NewRGBA(image.Rectangle{})
	}

	var dstW, dstH int
	if srcW >= srcH {
		dstW = size
		dstH = size * srcH / srcW
	} else {
		dstH = size
		dstW = size * srcW / srcH
	}

	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	return dst
}
