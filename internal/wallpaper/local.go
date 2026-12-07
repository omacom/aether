package wallpaper

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"aether/internal/platform"
)

// WallpaperInfo describes a local wallpaper image file.
type WallpaperInfo struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

// ScanDirectory recursively scans a directory tree for image files.
// Hidden directories (names starting with ".") and symlinked directories are
// skipped. Files in subfolders are returned with a relative path as Name so
// the UI can disambiguate files that share a basename across folders.
func ScanDirectory(dir string) ([]WallpaperInfo, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		root = dir
	}

	results := make([]WallpaperInfo, 0)
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Ignore unreadable entries; keep walking the rest of the tree.
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}

		if !IsImageFile(path) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		name := d.Name()
		if rel, err := filepath.Rel(root, path); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			name = rel
		}

		results = append(results, WallpaperInfo{
			Path:    path,
			Name:    name,
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
		})
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	return results, nil
}

// ScanDefaultDirs scans ~/Wallpapers (creating it if missing) alongside
// ~/Pictures/Camera and ~/Pictures when present, deduplicating overlapping
// paths so Camera shots appear cleanly under the "Camera/" prefix.
func ScanDefaultDirs() ([]WallpaperInfo, error) {
	dir := platform.WallpaperDir()
	if err := platform.EnsureDir(dir); err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	canonical := func(p string) string {
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Clean(resolved)
		}
		return filepath.Clean(p)
	}

	var combined []WallpaperInfo
	appendDir := func(root, prefix string, required bool) error {
		info, err := os.Stat(root)
		if err != nil {
			if !required {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			return nil
		}
		items, err := ScanDirectory(root)
		if err != nil {
			if !required {
				return nil
			}
			return err
		}
		for _, item := range items {
			key := canonical(item.Path)
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			if prefix != "" {
				item.Name = filepath.Join(prefix, item.Name)
			}
			combined = append(combined, item)
		}
		return nil
	}

	// Scan Camera first so ~/Pictures/Camera shots keep their Camera/ prefix
	// before the broader ~/Pictures walk sees them.
	_ = appendDir(platform.CameraPicturesDir(), "Camera", false)
	_ = appendDir(platform.PicturesDir(), "Pictures", false)
	if err := appendDir(dir, "", true); err != nil {
		return nil, err
	}

	if combined == nil {
		return make([]WallpaperInfo, 0), nil
	}
	return combined, nil
}
