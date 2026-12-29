package theme

// A save or apply replaces the whole theme folder. This file keeps what Aether
// did not write:
//
//   - A record in Aether's data directory lists what each write made, with the
//     size and time of each file. It stays outside the theme, so the theme is
//     the same as without it.
//   - A folder from an older Aether has no record. There a file counts as
//     Aether's only when it has a name that Aether writes and is as old as the
//     ownership marker. That is a guess, so such a file gets a recovery copy
//     before it goes.
//   - Everything else is foreign. A named theme keeps it. The "aether" theme
//     must hold nothing of an earlier theme, so it moves to the recovery folder.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aether/internal/platform"
	"aether/internal/wallpaper"
)

const ownershipMarker = ".aether-managed"

// recoveryLimit bounds all recovery copies together. A write that would pass it
// fails and changes nothing, so no earlier copy is ever deleted to make room.
var recoveryLimit int64 = 1 << 30

// legacyWindow is how close to the ownership marker a file of a folder without
// a record must be to count as written by the same save.
const legacyWindow = 2 * time.Minute

// writtenNames are the top-level files that any Aether version wrote into a
// theme folder, apart from previews and the marker. icons.theme is not one of
// them: Aether no longer writes it, and a user can add it by hand.
var writtenNames = map[string]bool{
	"aether.override.css": true, "aether.zed.json": true, "alacritty.toml": true,
	"btop.theme": true, "chromium.theme": true, "colors.toml": true, "foot.ini": true,
	"ghostty.conf": true, "hyprland.conf": true, "hyprlock.conf": true, "kitty.conf": true,
	"mako.ini": true, "neovim.lua": true, "swayosd.css": true, "vencord.theme.css": true,
	"vscode-theme.json": true, "vscode.json": true, "walker.css": true, "warp.yaml": true,
	"waybar.css": true, "wofi.css": true, "zellij.kdl": true,
}

// stagedOnlyDirs are the subfolders of backgrounds/ that Omarchy reads as part
// of a theme. The "aether" theme does not carry them over to the next theme.
var stagedOnlyDirs = map[string]bool{"light": true, "dark": true, "intros": true, "loops": true}

type fileStamp struct {
	Size    int64 `json:"size"`
	ModTime int64 `json:"modTime"`
}

// themeRecord maps a slash path inside a theme folder to the file Aether wrote.
type themeRecord map[string]fileStamp

func stampOf(info fs.FileInfo) fileStamp {
	return fileStamp{Size: info.Size(), ModTime: info.ModTime().UnixNano()}
}

func themeRecordPath(target string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(target)))
	return filepath.Join(platform.DataDir(), "theme-records", hex.EncodeToString(sum[:8])+".json")
}

// saveThemeRecord writes without a sync, which live apply would wait for. A
// record cut short by a crash does not parse, and the folder then counts as one
// without a record.
func saveThemeRecord(target string, record themeRecord) {
	recordPath := themeRecordPath(target)
	data, err := json.Marshal(record)
	if err == nil {
		err = platform.EnsureDir(filepath.Dir(recordPath))
	}
	if err == nil {
		err = os.WriteFile(recordPath, data, 0o644)
	}
	if err != nil {
		log.Printf("Warning: could not record the files of theme %s: %v", target, err)
		// An outdated record would call every new file foreign.
		if err := platform.DeleteFile(recordPath); err != nil {
			log.Printf("Warning: could not remove the outdated theme record %s: %v", recordPath, err)
		}
	}
}

type claim int

const (
	claimForeign claim = iota
	claimLikely        // a guess, for folders without a record
	claimOwned
)

// previousTheme is the theme folder that a write replaces.
type previousTheme struct {
	target   string
	root     string // target with its symlinks resolved
	external bool   // target is a symlink, so nothing below root gets destroyed
	record   themeRecord
	written  time.Time // of the marker, for a folder without a record
}

// openPreviousTheme returns nil when there is no folder at target.
func openPreviousTheme(target string) (*previousTheme, error) {
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect existing theme: %w", err)
	}
	root, err := filepath.EvalSymlinks(target)
	if err != nil {
		return nil, fmt.Errorf("resolve existing theme: %w", err)
	}
	previous := &previousTheme{target: target, root: root, external: info.Mode()&os.ModeSymlink != 0}
	record, err := platform.ReadJSON[themeRecord](themeRecordPath(target))
	if err == nil {
		previous.record = record
		return previous, nil
	}
	if !os.IsNotExist(err) {
		log.Printf("Warning: ignoring the unreadable record of theme %s: %v", target, err)
	}
	for _, name := range []string{ownershipMarker, "colors.toml"} {
		if info, err := os.Stat(filepath.Join(root, name)); err == nil {
			previous.written = info.ModTime()
			break
		}
	}
	return previous, nil
}

func (p *previousTheme) claimOf(rel, file string, info fs.FileInfo) claim {
	if rel == ownershipMarker {
		return claimOwned
	}
	// A junk file in backgrounds/ is never a wallpaper, so the editor does not
	// load it. A save must not remove it for that.
	if strings.HasPrefix(rel, "backgrounds/") && info.Mode().IsRegular() && !wallpaper.IsThemeWallpaper(file) {
		return claimForeign
	}
	if p.record != nil {
		if stamp, ok := p.record[rel]; ok && stamp == stampOf(info) {
			return claimOwned
		}
		return claimForeign
	}
	if rel == "gtk.css" {
		if _, owned, err := inspectLegacyGTKStylesheet(file, false); err == nil && owned {
			return claimOwned
		}
	}
	dir, name := path.Split(rel)
	named := dir == "backgrounds/" || dir == "" && (writtenNames[name] || isPreviewName(name))
	if named && info.Mode().IsRegular() && info.ModTime().Sub(p.written).Abs() <= legacyWindow {
		return claimLikely
	}
	return claimForeign
}

func isPreviewName(name string) bool {
	switch name {
	case "preview.png", "preview.jpg", "preview.jpeg", "preview.webp", "preview.gif", "preview.bmp":
		return true
	}
	return false
}

// recordOf lists what Aether wrote into staging. A wallpaper or preview that was
// already there as a foreign file stays foreign, so a later write does not drop
// a file that only the user added.
func (p *previousTheme) recordOf(staging string, added []string) (themeRecord, error) {
	record := themeRecord{}
	err := filepath.WalkDir(staging, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(staging, file)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if p != nil && (strings.HasPrefix(rel, "backgrounds/") || isPreviewName(rel) || slices.Contains(added, rel)) {
			old := filepath.Join(p.root, relative)
			if oldInfo, err := os.Lstat(old); err == nil && p.claimOf(rel, old, oldInfo) == claimForeign {
				same, err := sameContent(old, file)
				if err != nil || same {
					return err
				}
			}
		}
		record[rel] = stampOf(info)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("record theme files: %w", err)
	}
	return record, nil
}

// carryOver brings the foreign files of the previous folder into staging, or
// copies them to the recovery folder when the new theme cannot hold them. A
// theme.toml also goes there when dropThemeToml says the new theme must not
// have one, and a wallpaper in placed is in staging already. It changes nothing
// in the previous folder.
func (p *previousTheme) carryOver(staging string, isAether, dropThemeToml bool, placed []string) error {
	if p == nil {
		return nil
	}
	saved := recoveryOf(p.target)
	// A symlinked theme folder is replaced by a real one, so its relative links
	// move with it.
	movedRoot := ""
	if p.external {
		movedRoot = p.root
	}
	var walk func(dir, prefix, into string) error
	walk = func(dir, prefix, into string) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			file, rel := filepath.Join(dir, name), path.Join(prefix, name)
			info, err := os.Lstat(file)
			if err != nil {
				return err
			}
			// into is empty once the new theme cannot hold this subtree.
			staged, stagedInfo := "", fs.FileInfo(nil)
			if into != "" {
				staged = filepath.Join(into, name)
				if stagedInfo, err = os.Lstat(staged); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
			if info.IsDir() {
				child := ""
				switch {
				case stagedInfo != nil && stagedInfo.IsDir():
					child = staged
				case stagedInfo == nil && staged != "" && !isAether:
					if err := os.Mkdir(staged, 0o700); err != nil {
						return err
					}
					child = staged
				}
				if err := walk(file, rel, child); err != nil {
					return err
				}
				if child != "" && stagedInfo == nil {
					if err := os.Chmod(child, info.Mode().Perm()); err != nil {
						return err
					}
				}
				continue
			}
			// The user's own link stays a link in a theme that keeps its files.
			isLink := info.Mode()&os.ModeSymlink != 0
			if stagedInfo != nil && isLink && !isAether {
				kept, err := keepLink(file, staged, movedRoot)
				if err != nil {
					return fmt.Errorf("keep the link %q: %w", rel, err)
				}
				if kept {
					continue
				}
			}
			owner := p.claimOf(rel, file, info)
			if owner == claimOwned || slices.Contains(placed, filepath.Join(p.target, filepath.FromSlash(rel))) {
				continue
			}
			if stagedInfo != nil {
				same, err := sameContent(file, staged)
				if err != nil {
					return err
				}
				if same {
					continue
				}
			} else if owner == claimForeign && !isAether && staged != "" && !(dropThemeToml && rel == themeTomlName) {
				var err error
				if isLink {
					err = copyLink(file, staged, movedRoot)
				} else {
					err = linkOrCopy(file, staged, !p.external)
				}
				if err != nil {
					return fmt.Errorf("keep %q: %w", rel, err)
				}
				continue
			}
			if p.external {
				continue
			}
			if err := saved.keep(rel, file); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(p.root, "", staging); err != nil {
		return fmt.Errorf("keep the files of theme %q that Aether did not write: %w", filepath.Base(p.target), err)
	}
	return nil
}

// linkOrCopy puts src at dst, which must not exist. A hard link costs nothing
// for large files and is safe for a folder that gets replaced, because Aether
// never writes into a file in place. A symlink is copied as a symlink.
func linkOrCopy(src, dst string, link bool) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		pointsTo, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(pointsTo, dst)
	case !info.Mode().IsRegular():
		return fmt.Errorf("cannot preserve non-regular file: %s", src)
	}
	if link && os.Link(src, dst) == nil {
		return nil
	}
	return platform.CopyFile(src, dst)
}

// sameContent compares two files, or two symlinks by where they point.
func sameContent(first, second string) (bool, error) {
	a, err := os.Lstat(first)
	if err != nil {
		return false, err
	}
	b, err := os.Lstat(second)
	if err != nil {
		return false, err
	}
	if os.SameFile(a, b) {
		return true, nil
	}
	if a.Mode().Type() != b.Mode().Type() {
		return false, nil
	}
	if a.Mode()&os.ModeSymlink != 0 {
		x, errX := os.Readlink(first)
		y, errY := os.Readlink(second)
		return x == y, errors.Join(errX, errY)
	}
	if !a.Mode().IsRegular() || a.Size() != b.Size() {
		return false, nil
	}
	x, err := os.Open(first)
	if err != nil {
		return false, err
	}
	defer x.Close()
	y, err := os.Open(second)
	if err != nil {
		return false, err
	}
	defer y.Close()
	left, right := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, errX := io.ReadFull(x, left)
		m, errY := io.ReadFull(y, right)
		if !bytes.Equal(left[:n], right[:m]) {
			return false, nil
		}
		if errX == io.EOF || errX == io.ErrUnexpectedEOF {
			return true, nil
		}
		if err := errors.Join(errX, errY); err != nil {
			return false, err
		}
	}
}

// RecoveryFullError refuses a write that would pass recoveryLimit. Nothing was
// changed.
type RecoveryFullError struct{ Path string }

func (e *RecoveryFullError) Error() string {
	return fmt.Sprintf("the recovery folder %s is full (limit %d MB): empty it, or move your own files out of the theme", e.Path, recoveryLimit>>20)
}

// recovery holds the copies of one theme's foreign files.
type recovery struct {
	dir     string
	used    int64 // by all themes together, counted on the first copy
	counted bool
}

func recoveryRoot() string { return filepath.Join(platform.DataDir(), "theme-recovery") }

func recoveryOf(target string) *recovery {
	return &recovery{dir: filepath.Join(recoveryRoot(), filepath.Base(target))}
}

// keep copies file to rel in the recovery folder. An identical copy that is
// there already counts. A different one is never overwritten.
func (r *recovery) keep(rel, file string) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	// An earlier copy can be a symlink, so never go through one.
	dir := r.dir
	parts := strings.Split(rel, "/")
	for _, part := range parts[:len(parts)-1] {
		next := filepath.Join(dir, part)
		for {
			existing, err := os.Lstat(next)
			if os.IsNotExist(err) || err == nil && existing.IsDir() {
				break
			}
			if err != nil {
				return err
			}
			next += ".dir"
		}
		dir = next
	}
	dest := filepath.Join(dir, parts[len(parts)-1])
	ext := filepath.Ext(dest)
	stem := strings.TrimSuffix(dest, ext)
	for n := 1; ; n++ {
		if _, err := os.Lstat(dest); os.IsNotExist(err) {
			break
		} else if err != nil {
			return err
		}
		same, err := sameContent(file, dest)
		if err != nil || same {
			return err
		}
		dest = fmt.Sprintf("%s.%d%s", stem, n, ext)
	}
	if info.Mode().IsRegular() {
		if err := r.reserve(info.Size()); err != nil {
			return err
		}
	}
	if err := platform.EnsureDir(dir); err != nil {
		return err
	}
	if err := linkOrCopy(file, dest, false); err != nil {
		return fmt.Errorf("copy %q to the recovery folder: %w", rel, err)
	}
	log.Printf("Saved a copy of a file that Aether cannot confirm it wrote: %s", dest)
	return nil
}

func (r *recovery) reserve(size int64) error {
	root := filepath.Dir(r.dir)
	if !r.counted {
		err := filepath.WalkDir(root, func(_ string, entry fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil || !entry.Type().IsRegular() {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			r.used += info.Size()
			return nil
		})
		if err != nil {
			return err
		}
		r.counted = true
	}
	if r.used+size > recoveryLimit {
		return &RecoveryFullError{Path: root}
	}
	r.used += size
	return nil
}
