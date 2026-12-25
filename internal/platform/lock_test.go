package platform

import (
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
