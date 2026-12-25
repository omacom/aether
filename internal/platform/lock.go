package platform

import (
	"errors"
	"fmt"
	"os"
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
