package wallpaper

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"aether/internal/platform"
)

// FolderSetting is the settings.json key that overrides the local wallpaper directory.
const FolderSetting = "wallpaperFolder"

// WallpaperInfo describes a local wallpaper image file.
type WallpaperInfo struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

// ScanDirectory recursively scans a directory tree for image files.
// A symlinked root directory is followed, while symlinked subdirectories and
// hidden directories (names starting with ".") are skipped. Symlinked image
// files are resolved to check that their target is a regular file and report
// its size and modification time. Files in subfolders are returned with a
// relative path as Name so the UI can disambiguate files that share a basename
// across folders.
func ScanDirectory(dir string) ([]WallpaperInfo, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		root = filepath.Clean(dir)
	}

	walkRoot := root
	if rootInfo, err := os.Lstat(root); err == nil && rootInfo.Mode()&fs.ModeSymlink != 0 {
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			if targetInfo, err := os.Stat(resolved); err == nil && targetInfo.IsDir() {
				walkRoot = resolved
			}
		}
	}

	results := make([]WallpaperInfo, 0)
	walkErr := filepath.WalkDir(walkRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Ignore unreadable entries; keep walking the rest of the tree.
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if path != walkRoot && strings.HasPrefix(d.Name(), ".") {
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
		if info.Mode()&fs.ModeSymlink != 0 {
			info, err = os.Stat(path)
			if err != nil {
				return nil
			}
		}
		if !info.Mode().IsRegular() {
			return nil
		}

		name := d.Name()
		entryPath := path
		if rel, err := filepath.Rel(walkRoot, path); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			name = rel
			if walkRoot != root {
				entryPath = filepath.Join(root, rel)
			}
		}

		results = append(results, WallpaperInfo{
			Path:    entryPath,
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

// ScanDefaultDirs scans ~/Wallpapers (recursively), creating it if missing.
func ScanDefaultDirs() ([]WallpaperInfo, error) {
	dir := platform.WallpaperDir()
	if err := platform.EnsureDir(dir); err != nil {
		return nil, err
	}
	return ScanDirectory(dir)
}

// ResolveDir returns the local wallpaper folder configured in settings, or
// platform.WallpaperDir() when the setting is absent or blank. A leading "~"
// or "~/" is expanded against the current user's home directory, and the
// resulting path is cleaned.
func ResolveDir(settings map[string]interface{}) string {
	folder, ok := settings[FolderSetting].(string)
	if !ok {
		return platform.WallpaperDir()
	}
	folder = strings.TrimSpace(folder)
	if folder == "" {
		return platform.WallpaperDir()
	}
	if folder == "~" || strings.HasPrefix(folder, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if folder == "~" {
				folder = home
			} else {
				folder = filepath.Join(home, folder[2:])
			}
		}
	}
	return filepath.Clean(folder)
}

// ConfiguredDir reads settings.json from the Aether config directory and
// resolves the effective local wallpaper folder.
func ConfiguredDir() string {
	settings, err := platform.ReadJSON[map[string]interface{}](filepath.Join(platform.ConfigDir(), "settings.json"))
	if err != nil {
		return platform.WallpaperDir()
	}
	return ResolveDir(settings)
}

// ScanConfiguredDir scans the configured wallpaper folder recursively.
// When no custom folder is configured, it falls back to ScanDefaultDirs
// (creating ~/Wallpapers if needed). When a custom folder is configured, it is
// neither created if missing nor replaced with ~/Wallpapers.
func ScanConfiguredDir() ([]WallpaperInfo, error) {
	dir := ConfiguredDir()
	if dir == platform.WallpaperDir() {
		return ScanDefaultDirs()
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("access wallpaper folder: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("wallpaper folder is not a directory: %s", dir)
	}
	return ScanDirectory(dir)
}
