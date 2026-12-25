package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLockDirStopsAtTheDeadline(t *testing.T) {
	timeout := LockTimeout
	t.Cleanup(func() { LockTimeout = timeout })
	LockTimeout = 50 * time.Millisecond

	dir := filepath.Join(t.TempDir(), "new")
	held, err := LockDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LockDir(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("second lock = %v, want an error that names the directory", err)
	}
	held.Close()
	again, err := LockDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	again.Close()
}

func TestTryLockFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "a.lock")
	held, err := TryLockFile(path)
	if err != nil || held == nil {
		t.Fatalf("first lock = %v, %v", held, err)
	}
	if other, err := TryLockFile(path); other != nil || err != nil {
		t.Fatalf("second lock = %v, %v; want no lock and no error", other, err)
	}

	// A child process that lives longer than the holder does not keep the lock.
	child := exec.Command("sleep", "30")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		child.Process.Kill()
		child.Wait()
	})
	held.Close()

	// The file stays, and it does not block the next holder.
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	again, err := TryLockFile(path)
	if err != nil || again == nil {
		t.Fatalf("lock after close = %v, %v", again, err)
	}
	again.Close()
}
