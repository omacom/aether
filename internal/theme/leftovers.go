package theme

// A write builds the new theme in a hidden staging folder, moves the old folder
// to a hidden backup and moves staging into its place. A process that is killed
// on the way leaves those folders, and between the two moves no theme folder at
// all. The next start or write clears that up.

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"aether/internal/platform"
)

// leftoverPattern is .<theme>.<aether or backup>-<pid>-<random>. Earlier
// versions wrote no pid.
var leftoverPattern = regexp.MustCompile(`^\.(.+)\.(aether|backup)-(?:(\d+)-)?\d+$`)

// leftoverAge keeps a folder without a pid, whose writer cannot be checked.
const leftoverAge = 10 * time.Minute

func leftoverDirPattern(target, kind string) string {
	return "." + filepath.Base(target) + "." + kind + "-" + strconv.Itoa(os.Getpid()) + "-"
}

type leftover struct {
	path, theme, kind, pid string
	modified               time.Time
}

// RecoverThemes puts back a theme folder that a killed write had moved away, and
// removes the staging folders such writes left.
func RecoverThemes() {
	recoverThemesDir(platform.OmarchyThemesDir())
}

func recoverThemesDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var found []leftover
	for _, entry := range entries {
		match := leftoverPattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		info, err := entry.Info()
		if err != nil || writerAlive(match[3], info.ModTime()) {
			continue
		}
		found = append(found, leftover{
			path: filepath.Join(dir, entry.Name()), theme: match[1], kind: match[2], pid: match[3], modified: info.ModTime(),
		})
	}

	// Only a backup beside its own staging folder comes from a write that died
	// between the two moves. Any other may be of a theme the user has removed.
	for _, staging := range found {
		if staging.kind != "aether" {
			continue
		}
		target := filepath.Join(dir, staging.theme)
		if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var backup *leftover
		for i, other := range found {
			if other.kind == "backup" && other.theme == staging.theme && other.pid == staging.pid &&
				(backup == nil || other.modified.After(backup.modified)) {
				backup = &found[i]
			}
		}
		if backup == nil {
			continue
		}
		if err := os.Rename(backup.path, target); err != nil {
			log.Printf("Warning: could not restore theme %s from %s: %v", target, backup.path, err)
		} else {
			log.Printf("Restored theme %s from the backup of an interrupted write", target)
		}
	}

	for _, staging := range found {
		if staging.kind != "aether" {
			continue
		}
		if !disposable(staging.path, filepath.Join(dir, staging.theme)) {
			log.Printf("Keeping %s of an interrupted write: it has files that are nowhere else", staging.path)
			continue
		}
		if err := os.RemoveAll(staging.path); err != nil {
			log.Printf("Warning: could not remove the staging folder %s: %v", staging.path, err)
		}
	}
}

func writerAlive(pid string, modified time.Time) bool {
	n, err := strconv.Atoi(pid)
	if err != nil {
		return time.Since(modified) < leftoverAge
	}
	err = syscall.Kill(n, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// disposable reports whether removing a staging folder loses no file: each is
// one Aether generates, has another hard link, or is in the theme folder too.
func disposable(staging, target string) bool {
	bySize := map[int64][]string{}
	if root, err := filepath.EvalSymlinks(target); err == nil {
		_ = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				if info, err := entry.Info(); err == nil {
					bySize[info.Size()] = append(bySize[info.Size()], file)
				}
			}
			return nil
		})
	}
	all := true
	err := filepath.WalkDir(staging, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
			return nil
		}
		name, err := filepath.Rel(staging, file)
		if err != nil {
			return err
		}
		if writtenNames[name] || isPreviewName(name) || name == themeTomlName || name == ownershipMarker {
			return nil
		}
		for _, other := range bySize[info.Size()] {
			if same, err := sameContent(file, other); err == nil && same {
				return nil
			}
		}
		all = false
		return fs.SkipAll
	})
	return err == nil && all
}
