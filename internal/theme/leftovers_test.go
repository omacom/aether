package theme

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// deadPid is the pid of a process that has ended.
func deadPid(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("/bin/true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(cmd.Process.Pid)
}

// A write killed between its two moves leaves no theme folder. The next write
// puts the old one back first, so the user's file in it is still there.
func TestInterruptedWriteIsRecovered(t *testing.T) {
	setupWriterTestEnv(t)
	target := saveTo(t, NewThemeState(), "mine")
	writeWriterTestFile(t, filepath.Join(target, "cursors.theme"), "Mine\n")
	themes, pid := filepath.Dir(target), deadPid(t)
	backup, staging := filepath.Join(themes, ".mine.backup-"+pid+"-1"), filepath.Join(themes, ".mine.aether-"+pid+"-2")
	if err := os.Rename(target, backup); err != nil {
		t.Fatal(err)
	}
	writeWriterTestFile(t, filepath.Join(staging, "colors.toml"), "new")

	saveTo(t, NewThemeState(), "mine")
	if got := readTestFile(t, filepath.Join(target, "cursors.theme")); got != "Mine\n" {
		t.Errorf("cursors.theme = %q", got)
	}
	assertMissing(t, backup)
	assertMissing(t, staging)
}

func TestRecoveryKeepsWhatItCannotReplace(t *testing.T) {
	setupWriterTestEnv(t)
	target := saveTo(t, NewThemeState(), "mine")
	writeWriterTestFile(t, filepath.Join(target, "backgrounds", "a.png"), "picture")
	themes, dead, own := filepath.Dir(target), deadPid(t), strconv.Itoa(os.Getpid())

	copied := filepath.Join(themes, ".mine.aether-"+dead+"-1")
	writeWriterTestFile(t, filepath.Join(copied, "preview.png"), "picture")
	writeWriterTestFile(t, filepath.Join(copied, "backgrounds", "a.png"), "picture")
	only := filepath.Join(themes, ".mine.aether-"+dead+"-2")
	writeWriterTestFile(t, filepath.Join(only, "backgrounds", "b.png"), "nowhere else")
	running := filepath.Join(themes, ".mine.aether-"+own+"-3")
	writeWriterTestFile(t, filepath.Join(running, "colors.toml"), "x")
	// The user removed this theme: a backup alone must not bring it back.
	removed := filepath.Join(themes, ".gone.backup-"+dead+"-4")
	writeWriterTestFile(t, filepath.Join(removed, "colors.toml"), "x")

	RecoverThemes()
	assertMissing(t, copied)
	assertMissing(t, filepath.Join(themes, "gone"))
	for _, dir := range []string{only, running, removed} {
		if _, err := os.Stat(dir); err != nil {
			t.Error(err)
		}
	}
}

// tempName has the shape of the temporary file of an atomic write.
const tempName = ".aether-0123456789abcdef0123456789abcdef.tmp"

// A write killed at a rename leaves a temporary file in its staging folder. A
// file of the user's with a similar name keeps the folder.
func TestRecoveryRemovesStagingWithTemporaryFiles(t *testing.T) {
	setupWriterTestEnv(t)
	themes, dead := filepath.Dir(saveTo(t, NewThemeState(), "mine")), deadPid(t)
	killed := filepath.Join(themes, ".mine.aether-"+dead+"-1")
	writeWriterTestFile(t, filepath.Join(killed, ".backgrounds-2", "backgrounds", tempName), "half")
	similar := []string{".aether-notes.tmp", tempName + ".bak", ".aether-0123456789ABCDEF0123456789ABCDEF.tmp", ".aether-0123.tmp"}
	for i, name := range similar {
		writeWriterTestFile(t, filepath.Join(themes, ".mine.aether-"+dead+"-"+strconv.Itoa(i+3), name), "mine")
	}

	RecoverThemes()
	assertMissing(t, killed)
	for i, name := range similar {
		if _, err := os.Stat(filepath.Join(themes, ".mine.aether-"+dead+"-"+strconv.Itoa(i+3), name)); err != nil {
			t.Error(err)
		}
	}
}

// A write killed during activation leaves the old folder beside the new theme.
// It goes, and what only it holds is in the recovery folder afterwards.
func TestRecoveryRemovesBackupBesideNewTheme(t *testing.T) {
	setupWriterTestEnv(t)
	target := saveTo(t, NewThemeState(), "mine")
	themes, dead := filepath.Dir(target), deadPid(t)
	backup := filepath.Join(themes, ".mine.backup-"+dead+"-1")
	// The record is still that of the old folder, which the rename keeps as it was.
	if err := os.Rename(target, backup); err != nil {
		t.Fatal(err)
	}
	writeWriterTestFile(t, filepath.Join(target, ownershipMarker), "")
	writeWriterTestFile(t, filepath.Join(target, "colors.toml"), "new")
	writeWriterTestFile(t, filepath.Join(target, "both"), "both")
	writeWriterTestFile(t, filepath.Join(backup, "both"), "both")
	writeWriterTestFile(t, filepath.Join(backup, "cursors.theme"), "Mine\n")
	// A name that Aether writes, but not the file that it wrote.
	writeWriterTestFile(t, filepath.Join(backup, "neovim.lua"), "by hand")

	RecoverThemes()
	assertMissing(t, backup)
	got := recovered(t, "mine")
	want := map[string]string{"cursors.theme": "Mine\n", "neovim.lua": "by hand"}
	if !maps.Equal(got, want) {
		t.Errorf("recovery = %v, want %v", got, want)
	}
}

func TestRecoveryKeepsBackupsItMustNotRemove(t *testing.T) {
	setupWriterTestEnv(t)
	target := saveTo(t, NewThemeState(), "mine")
	themes, dead := filepath.Dir(target), deadPid(t)
	old := func(name string) string {
		dir := filepath.Join(themes, name)
		writeWriterTestFile(t, filepath.Join(dir, ownershipMarker), "")
		writeWriterTestFile(t, filepath.Join(dir, "cursors.theme"), "Mine\n")
		return dir
	}
	running := old(".mine.backup-" + strconv.Itoa(os.Getpid()) + "-1")
	removed := old(".gone.backup-" + dead + "-2")
	dated := old(".mine.backup-20240101")
	unmarked := filepath.Join(themes, ".mine.backup-"+dead+"-3")
	writeWriterTestFile(t, filepath.Join(unmarked, "cursors.theme"), "Mine\n")
	// The recovery folder has no room, so the only copy stays where it is.
	full := old(".mine.backup-" + dead + "-4")
	limit := recoveryLimit
	recoveryLimit = 1
	t.Cleanup(func() { recoveryLimit = limit })

	RecoverThemes()
	assertMissing(t, filepath.Join(themes, "gone"))
	for _, dir := range []string{running, removed, dated, unmarked, full} {
		if got := readTestFile(t, filepath.Join(dir, "cursors.theme")); got != "Mine\n" {
			t.Errorf("%s: cursors.theme = %q", dir, got)
		}
	}
}

func TestRecoveryRemovesOldTemporaryFilesFromRecovery(t *testing.T) {
	setupWriterTestEnv(t)
	dir := filepath.Join(recoveryRoot(), "mine", "backgrounds")
	old := time.Now().Add(-2 * leftoverAge)
	write := func(name string, modified time.Time) string {
		file := filepath.Join(dir, name)
		writeWriterTestFile(t, file, "x")
		if err := os.Chtimes(file, modified, modified); err != nil {
			t.Fatal(err)
		}
		return file
	}
	stray := write(tempName, old)
	fresh := write(".aether-ffffffffffffffffffffffffffffffff.tmp", time.Now())
	similar := write(".aether-mine.tmp", old)

	RecoverThemes()
	assertMissing(t, stray)
	for _, file := range []string{fresh, similar} {
		if _, err := os.Stat(file); err != nil {
			t.Error(err)
		}
	}
}

// A write that is killed right after it reserves the backup name leaves an
// empty folder. Only that goes: the writer has to be gone, and the name has to
// be one that Aether writes.
func TestRecoveryRemovesAnEmptyBackup(t *testing.T) {
	setupWriterTestEnv(t)
	themes, dead, own := filepath.Dir(saveTo(t, NewThemeState(), "mine")), deadPid(t), strconv.Itoa(os.Getpid())
	mkdir := func(name string) string {
		dir := filepath.Join(themes, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	empty := []string{mkdir(".mine.backup-" + dead + "-1"), mkdir(".gone.backup-" + dead + "-2")}
	kept := []string{
		mkdir(".mine.backup-" + own + "-3"), // its writer runs
		mkdir(".mine.backup-4"),             // no pid
		mkdir(".mine.backup-" + dead + "-x"),
		mkdir("mine.backup-" + dead + "-5"),
	}
	full := mkdir(".other.backup-" + dead + "-6")
	writeWriterTestFile(t, filepath.Join(full, "colors.toml"), "x")
	nested := mkdir(filepath.Join(".other.backup-"+dead+"-7", "empty"))

	// A link and a file of the user's stay, also with the name of a backup.
	link := filepath.Join(themes, ".mine.backup-"+dead+"-8")
	symlink(t, mkdir("linked"), link)
	file := filepath.Join(themes, ".mine.backup-"+dead+"-9")
	writeWriterTestFile(t, file, "")

	RecoverThemes()
	for _, dir := range empty {
		assertMissing(t, dir)
	}
	for _, dir := range append(kept, full, nested, link, file) {
		if _, err := os.Lstat(dir); err != nil {
			t.Error(err)
		}
	}
}
