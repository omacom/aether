package theme

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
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
