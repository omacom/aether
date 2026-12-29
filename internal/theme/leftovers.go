package theme

// A write builds the new theme in a hidden staging folder, moves the old folder
// to a hidden backup and moves staging into its place. A process that is killed
// on the way leaves those folders, and between the two moves no theme folder at
// all. A kill after them leaves the backup beside the new theme. The next start
// or write clears that up.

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

	"aether/internal/omarchy"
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
// removes what such writes left.
func RecoverThemes() {
	recoverThemesDir(platform.OmarchyThemesDir())
}

func recoverThemesDir(dir string) {
	removeRecoveryTemps()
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

	// A backup beside a theme of Aether's is left of a write that died once the
	// new theme was in place. Every Aether that wrote such a folder with a pid
	// marked its themes, so a folder of the user's with a similar name stays.
	for _, backup := range found {
		target := filepath.Join(dir, backup.theme)
		if backup.kind != "backup" || backup.pid == "" || !isDir(backup.path) {
			continue
		}
		// A write that dies right after it reserves the name leaves an empty
		// folder. os.Remove cannot remove a folder that has content.
		if os.Remove(backup.path) == nil {
			continue
		}
		if !omarchy.IsManagedThemeDir(backup.path) || !omarchy.IsManagedThemeDir(target) {
			continue
		}
		if err := removeBackup(backup.path, target); err != nil {
			log.Printf("Keeping %s of an interrupted write: %v", backup.path, err)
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
	elsewhere := filesBySize(target)
	all := true
	err := filepath.WalkDir(staging, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if isTempFile(entry) {
			return nil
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
		if elsewhere.holds(file, info.Size()) {
			return nil
		}
		all = false
		return fs.SkipAll
	})
	return err == nil && all
}

// removeBackup removes the old folder of a theme. A file that Aether did not
// write, as far as the record of the theme can tell, and that neither the theme
// nor its recovery folder holds, goes to the recovery folder first. On an error
// the backup stays.
func removeBackup(backup, target string) error {
	// The record is saved after the backup is gone, so it lists the old folder.
	// Without one, no file counts as Aether's.
	record, err := platform.ReadJSON[themeRecord](themeRecordPath(target))
	if err != nil {
		record = nil
	}
	previous := &previousTheme{record: record}
	saved := recoveryOf(target)
	elsewhere := filesBySize(target, saved.dir)
	err = filepath.WalkDir(backup, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		name, err := filepath.Rel(backup, file)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(name)
		if isTempFile(entry) || previous.claimOf(rel, file, info) == claimOwned || elsewhere.holds(file, info.Size()) {
			return nil
		}
		return saved.keep(rel, file)
	})
	if err != nil {
		return err
	}
	return os.RemoveAll(backup)
}

// sizedFiles are files by their size, to find one with the same content.
type sizedFiles map[int64][]string

// filesBySize lists the files below the folders. A temporary file is left out,
// because it gets removed.
func filesBySize(dirs ...string) sizedFiles {
	files := sizedFiles{}
	for _, dir := range dirs {
		root, err := filepath.EvalSymlinks(dir)
		if err != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && !isTempFile(entry) {
				if info, err := entry.Info(); err == nil {
					files[info.Size()] = append(files[info.Size()], file)
				}
			}
			return nil
		})
	}
	return files
}

func (f sizedFiles) holds(file string, size int64) bool {
	for _, other := range f[size] {
		if same, err := sameContent(file, other); err == nil && same {
			return true
		}
	}
	return false
}

func isTempFile(entry fs.DirEntry) bool {
	return entry.Type().IsRegular() && platform.IsTempName(entry.Name())
}

func isDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// removeRecoveryTemps removes what a killed copy left in the recovery folder.
// The name has no pid, so only its age tells that the writer is gone.
func removeRecoveryTemps() {
	_ = filepath.WalkDir(recoveryRoot(), func(file string, entry fs.DirEntry, err error) error {
		if err != nil || !isTempFile(entry) {
			return nil
		}
		if info, err := entry.Info(); err == nil && !writerAlive("", info.ModTime()) {
			if err := os.Remove(file); err != nil {
				log.Printf("Warning: could not remove the temporary file %s: %v", file, err)
			}
		}
		return nil
	})
}
