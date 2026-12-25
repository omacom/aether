package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// LockTimeout is the longest time that LockDir waits for another holder.
var LockTimeout = 10 * time.Second

// LockDir takes an exclusive lock on dir and creates dir when necessary. Each
// writer that loads, changes and saves the same file in dir, in each process,
// must hold this lock from the load to the save. Close the result to release
// the lock.
//
// The lock is on the directory, because an atomic save replaces the file. It
// leaves no lock file behind.
func LockDir(dir string) (*os.File, error) {
	if err := EnsureDir(dir); err != nil {
		return nil, err
	}
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(LockTimeout)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			f.Close()
			return nil, fmt.Errorf("lock %s: %w", dir, err)
		}
		if time.Now().After(deadline) {
			f.Close()
			return nil, fmt.Errorf("another Aether process still holds the lock on %s after %s: close it, then try again", dir, LockTimeout)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TryLockFile takes an exclusive lock on the file at path and does not wait. It
// creates the file and its folder when necessary. It returns a nil file and no
// error when another holder has the lock. The lock ends when the file closes or
// the process ends. Go opens each file with close-on-exec, so a child process
// does not keep the lock.
func TryLockFile(path string) (*os.File, error) {
	if err := EnsureDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		return f, nil
	}
	f.Close()
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, nil
	}
	return nil, fmt.Errorf("lock %s: %w", path, err)
}
