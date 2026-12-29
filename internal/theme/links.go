package theme

// Links in a theme folder. No copy, export or save of a theme takes the content
// of a file outside the theme's real folders, whether the theme is trusted or
// not: a theme from a zip file has no .git and is trusted. The one exception is
// a linked wallpaper of a trusted theme that really is an image. A save in
// place keeps links as links, and no write goes through one.

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"aether/internal/platform"
	"aether/internal/wallpaper"
)

// realRoots are the folders of a theme with their links resolved. A file under
// one of them is inside the theme.
func realRoots(layers []themeLayer) []string {
	var roots []string
	for _, layer := range layers {
		if root, err := filepath.EvalSymlinks(layer.dir); err == nil {
			roots = append(roots, root)
		}
	}
	return roots
}

func within(dir, file string) bool {
	rel, err := filepath.Rel(dir, file)
	return err == nil && filepath.IsLocal(rel)
}

func insideAny(roots []string, file string) bool {
	return slices.ContainsFunc(roots, func(root string) bool { return within(root, file) })
}

// themeFileOf finds the theme folder that file is named in: the theme's name
// and the path below its folder.
func themeFileOf(file string) (name, rel string, ok bool) {
	file, err := filepath.Abs(file)
	if err != nil {
		return "", "", false
	}
	for _, root := range append(themeRoots(), filepath.Clean(packagedThemesDir())) {
		below, err := filepath.Rel(root, file)
		if err != nil || !filepath.IsLocal(below) {
			continue
		}
		name, rel, ok = strings.Cut(filepath.ToSlash(below), "/")
		if ok && validLayerName(name) {
			return name, rel, true
		}
	}
	return "", "", false
}

func isWallpaperFolder(rel string) bool {
	return rel == "backgrounds" || rel == "backgrounds/light" || rel == "backgrounds/dark"
}

// openImage opens a regular file whose content is a supported image. The caller
// copies from the file that was checked.
func openImage(file string) (*os.File, error) {
	return openChecked(file, wallpaper.CheckImage, "not a supported image")
}

// openChecked opens a regular file that check takes, at its start.
func openChecked(file string, check func(io.Reader) error, refusal string) (*os.File, error) {
	// Opening a pipe or a device would block or never end.
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	opened, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	if err := check(opened); err == nil {
		if _, err = opened.Seek(0, 0); err == nil {
			return opened, nil
		}
	}
	opened.Close()
	return nil, errors.New(refusal)
}

func isImage(file string) bool {
	opened, err := openImage(file)
	if err != nil {
		return false
	}
	opened.Close()
	return true
}

// linkedWallpaper is a wallpaper that a theme folder reaches outside itself.
type linkedWallpaper struct {
	rel     string // below the theme folder
	target  string // the file it leads to
	trusted bool
	allowed bool
}

// wallpaperLink reports whether file is named in a theme folder and leads out of
// the theme, and whether it may be copied all the same: only in a trusted theme,
// from a wallpaper folder, with image content. A folder inside a linked
// backgrounds folder is never taken.
func wallpaperLink(file string) (linkedWallpaper, bool) {
	var link linkedWallpaper
	name, rel, ok := themeFileOf(file)
	if !ok {
		return link, false
	}
	layers := themeLayers(name)
	roots := realRoots(layers)
	target, err := filepath.EvalSymlinks(file)
	if err != nil || insideAny(roots, target) {
		return link, false
	}
	link = linkedWallpaper{rel: rel, target: target, trusted: layersTrusted(layers)}
	parts := strings.Split(rel, "/")
	base := parts[len(parts)-1]
	if !link.trusted || !isWallpaperFolder(strings.Join(parts[:len(parts)-1], "/")) ||
		strings.HasPrefix(base, ".") || !IsImageFile(base) {
		return link, true
	}
	if len(parts) == 3 {
		folder := strings.TrimSuffix(filepath.Clean(file), filepath.FromSlash("/"+parts[1]+"/"+base))
		if real, err := filepath.EvalSymlinks(folder); err != nil || !insideAny(roots, real) {
			return link, true
		}
	}
	link.allowed = isImage(target)
	return link, true
}

func refusedWallpaper(file string) bool {
	link, out := wallpaperLink(file)
	return out && !link.allowed
}

// unusableImage reports whether a file is there and is no picture or video. A
// file that is gone is not one: the plan names it as missing.
func unusableImage(file string) bool {
	if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
		return false
	}
	opened, err := openChecked(file, wallpaper.CheckMedia, "not an image or a video")
	if err != nil {
		return true
	}
	opened.Close()
	return false
}

// screenWallpapers returns state without the wallpapers that a write must not
// copy. It names the links in leftOut (of an untrusted theme) or linksOut, and
// the other additional images that are no picture or video in unusable. A main
// wallpaper stays, so that copyWallpaper refuses the write.
func screenWallpapers(state *ThemeState) (screened *ThemeState, leftOut, linksOut, unusable []string) {
	refused := map[string]bool{}
	keep := func(file string) string {
		if file == "" {
			return ""
		}
		link, out := wallpaperLink(file)
		if !out || link.allowed {
			return file
		}
		if !refused[file] {
			refused[file] = true
			if link.trusted {
				linksOut = append(linksOut, link.rel)
			} else {
				leftOut = append(leftOut, link.rel)
			}
		}
		return ""
	}
	keepAll := func(main string, files []string) []string {
		var kept []string
		for _, file := range files {
			switch {
			case keep(file) == "":
			case file != main && unusableImage(file):
				if !slices.Contains(unusable, file) {
					unusable = append(unusable, file)
				}
			default:
				kept = append(kept, file)
			}
		}
		return kept
	}
	clean := *state
	clean.WallpaperPath = keep(state.WallpaperPath)
	clean.WallpaperBlur = state.WallpaperBlur && clean.WallpaperPath != ""
	clean.OriginalWallpaperPath = keep(state.OriginalWallpaperPath)
	clean.AdditionalImages = keepAll(state.WallpaperPath, state.AdditionalImages)
	if state.OtherMode != nil {
		other := *state.OtherMode
		other.WallpaperPath = keep(other.WallpaperPath)
		other.WallpaperBlur = other.WallpaperBlur && other.WallpaperPath != ""
		other.AdditionalImages = keepAll(other.WallpaperPath, other.AdditionalImages)
		clean.OtherMode = &other
	}
	if len(refused) == 0 && len(unusable) == 0 {
		return state, nil, nil, nil
	}
	return &clean, leftOut, linksOut, unusable
}

// copyImage copies the file that the image check reads.
func copyImage(src, dst string) error {
	opened, err := openImage(src)
	if err != nil {
		return err
	}
	defer opened.Close()
	return platform.CopyOpenFile(opened, dst)
}

// copyWallpaper copies a wallpaper of the editor to dst. It takes only a file
// with the content of a picture or a video, whatever its name is, so that no
// blueprint or request can put another file of the user's into a theme. A large
// picture and a format that Aether cannot decode stay. It never writes through a
// link at dst.
func copyWallpaper(src, dst string) error {
	link, out := wallpaperLink(src)
	if out && !link.allowed {
		return errors.New("a link that points outside the theme")
	}
	if err := removeLink(dst); err != nil {
		return err
	}
	if out {
		src = link.target
	}
	opened, err := openChecked(src, wallpaper.CheckMedia, "not an image or a video")
	if err != nil {
		return err
	}
	defer opened.Close()
	return platform.CopyOpenFile(opened, dst)
}

// removeLink removes a symlink at file, so that a write makes a file there.
func removeLink(file string) error {
	if !isSymlink(file) {
		return nil
	}
	return os.Remove(file)
}

// copyLink makes dst a link like src. movedRoot, when set, is the theme folder
// that the links are moving out of: a relative link that leaves it would then
// lead elsewhere, so it keeps its file by an absolute path.
func copyLink(src, dst, movedRoot string) error {
	pointsTo, err := os.Readlink(src)
	if err != nil {
		return err
	}
	if movedRoot != "" && !filepath.IsAbs(pointsTo) {
		if target, err := filepath.EvalSymlinks(src); err == nil && !within(movedRoot, target) {
			pointsTo = target
		}
	}
	return os.Symlink(pointsTo, dst)
}

// keepLink puts the link at old back in place of staged, which holds a copy of
// what it leads to. It reports false when staged has something else: then
// staged stays, and in a folder the files of old join it as links.
func keepLink(old, staged, movedRoot string) (bool, error) {
	info, err := os.Lstat(staged)
	if err != nil {
		return false, err
	}
	replace := func() (bool, error) {
		if err := os.RemoveAll(staged); err != nil {
			return false, err
		}
		return true, copyLink(old, staged, movedRoot)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return replace()
	}
	target, err := filepath.EvalSymlinks(old)
	if err != nil {
		return false, nil
	}
	targetInfo, err := os.Stat(target)
	if err != nil {
		return false, nil
	}
	switch {
	case info.Mode().IsRegular() && targetInfo.Mode().IsRegular():
		if same, err := sameFileContent(target, staged); err != nil || !same {
			return false, err
		}
		return replace()
	case info.IsDir() && targetInfo.IsDir():
		held, err := heldBy(staged, target)
		if err != nil {
			return false, err
		}
		if held {
			return replace()
		}
		return false, linkInto(staged, target)
	}
	return false, nil
}

// heldBy reports whether folder has every file of staged with the same content.
func heldBy(staged, folder string) (bool, error) {
	held := true
	err := filepath.WalkDir(staged, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(staged, file)
		if err != nil {
			return err
		}
		same, err := sameFileContent(file, filepath.Join(folder, rel))
		if err != nil || !same {
			held = false
			return fs.SkipAll
		}
		return nil
	})
	return held, err
}

// linkInto fills staged, a folder of new files, with links to what folder has.
func linkInto(staged, folder string) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		source, dest := filepath.Join(folder, entry.Name()), filepath.Join(staged, entry.Name())
		have, err := os.Lstat(dest)
		if os.IsNotExist(err) {
			if err := os.Symlink(source, dest); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		switch {
		case have.IsDir() && entry.IsDir():
			if err := linkInto(dest, source); err != nil {
				return err
			}
		case have.Mode().IsRegular():
			if same, err := sameFileContent(source, dest); err != nil || !same {
				continue
			}
			if err := os.Remove(dest); err != nil {
				return err
			}
			if err := os.Symlink(source, dest); err != nil {
				return err
			}
		}
	}
	return nil
}
