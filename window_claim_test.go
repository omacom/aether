package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aether/internal/platform"
	"aether/ipc"
)

// isolateConfig gives the test its own socket and lock. A socket path has a low
// length limit, which t.TempDir can pass.
func isolateConfig(t *testing.T) {
	t.Helper()
	config, err := os.MkdirTemp("", "claim")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(config) })
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
}

// holdWindowLock acts as a window process that loads and has no socket yet.
func holdWindowLock(t *testing.T) *os.File {
	t.Helper()
	lock, err := platform.TryLockFile(ipc.DefaultSocketPath() + ".lock")
	if err != nil || lock == nil {
		t.Fatalf("hold the lock: %v, %v", lock, err)
	}
	t.Cleanup(func() { lock.Close() })
	return lock
}

type claim struct {
	lock *os.File
	code int
	done bool
}

func claimLater(args []string, image string, stderr io.Writer) <-chan claim {
	result := make(chan claim, 1)
	go func() {
		lock, code, done := claimWindow(args, image, stderr)
		result <- claim{lock, code, done}
	}()
	return result
}

func receive(t *testing.T, result <-chan claim) claim {
	t.Helper()
	select {
	case got := <-result:
		t.Cleanup(func() { got.lock.Close() })
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("claimWindow does not return")
		return claim{}
	}
}

func stillWaits(t *testing.T, result <-chan claim) {
	t.Helper()
	select {
	case got := <-result:
		t.Fatalf("claimWindow returned %+v, want it to wait", got)
	case <-time.After(200 * time.Millisecond):
	}
}

// A lock file that stays after a crash does not block the next start.
func TestClaimWindowAfterCrash(t *testing.T) {
	isolateConfig(t)
	touch(t, ipc.DefaultSocketPath()+".lock")

	got := receive(t, claimLater(nil, "", io.Discard))
	if got.done || got.lock == nil {
		t.Fatalf("claim = %+v, want the window", got)
	}
}

func TestClaimWindowWaitsForTheSocket(t *testing.T) {
	isolateConfig(t)
	holdWindowLock(t)
	photo := touch(t, filepath.Join(t.TempDir(), "b.png"))
	var stderr bytes.Buffer
	result := claimLater([]string{photo}, photo, &stderr)
	stillWaits(t, result)

	app := &App{state: newSeededState()}
	srv, err := ipc.NewServer(ipc.DefaultSocketPath(), app)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	got := receive(t, result)
	if !got.done || got.code != 0 {
		t.Fatalf("claim = %+v, want a handoff, %s", got, &stderr)
	}
	if image := app.TakeOpenImage(); image != photo {
		t.Errorf("window got %q, want %q", image, photo)
	}
}

func TestClaimWindowAfterTheFirstProcessDies(t *testing.T) {
	isolateConfig(t)
	first := holdWindowLock(t)
	result := claimLater(nil, "", io.Discard)
	stillWaits(t, result)

	first.Close()
	if got := receive(t, result); got.done || got.lock == nil {
		t.Fatalf("claim = %+v, want the window", got)
	}
}

func TestClaimWindowStopsAtTheDeadline(t *testing.T) {
	isolateConfig(t)
	holdWindowLock(t)
	wait := windowWait
	t.Cleanup(func() { windowWait = wait })
	windowWait = 100 * time.Millisecond

	var stderr bytes.Buffer
	got := receive(t, claimLater(nil, "", &stderr))
	if !got.done || got.code != 1 || !strings.Contains(stderr.String(), "does not answer") {
		t.Fatalf("claim = %+v, %q; want an error", got, &stderr)
	}
}

// A window of an earlier version has a socket and holds no lock.
func TestClaimWindowWithAWindowWithoutLock(t *testing.T) {
	app := &App{state: newSeededState()}
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	startRunningWindow(t, app)
	photo := touch(t, filepath.Join(t.TempDir(), "photo.png"))

	got := receive(t, claimLater([]string{photo}, photo, io.Discard))
	if !got.done || got.code != 0 {
		t.Fatalf("claim = %+v, want a handoff", got)
	}
	if image := app.TakeOpenImage(); image != photo {
		t.Errorf("window got %q, want %q", image, photo)
	}
}

// TestClaimWindowProcess is 1 start of TestClaimWindowFiveStarts. It does
// nothing in a normal test run.
func TestClaimWindowProcess(t *testing.T) {
	image := os.Getenv("AETHER_CLAIM_IMAGE")
	if image == "" {
		return
	}
	lock, code, done := claimWindow([]string{image}, image, os.Stderr)
	if done {
		os.Exit(code)
	}
	defer lock.Close()
	time.Sleep(300 * time.Millisecond) // The window loads.
	app := &App{state: newSeededState(), openImage: image}
	srv, err := ipc.NewServer(ipc.DefaultSocketPath(), app)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	io.Copy(io.Discard, os.Stdin) // The parent ends the window.
	fmt.Printf("window %s\n", app.TakeOpenImage())
}

func TestClaimWindowFiveStarts(t *testing.T) {
	isolateConfig(t)
	dir := t.TempDir()
	type start struct {
		image  string
		stdin  io.Closer
		output bytes.Buffer
		err    error
	}
	ended := make(chan *start, 5)
	var starts []*start
	for i := range 5 {
		s := &start{image: touch(t, filepath.Join(dir, fmt.Sprintf("%d.png", i)))}
		cmd := exec.Command(os.Args[0], "-test.run=^TestClaimWindowProcess$")
		cmd.Env = append(os.Environ(), "AETHER_CLAIM_IMAGE="+s.image)
		cmd.Stdout, cmd.Stderr = &s.output, &s.output
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		s.stdin = stdin
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill() })
		starts = append(starts, s)
		go func() {
			s.err = cmd.Wait()
			ended <- s
		}()
	}
	next := func() *start {
		select {
		case s := <-ended:
			return s
		case <-time.After(20 * time.Second):
			t.Fatal("more than 1 process stays")
			return nil
		}
	}

	for range 4 {
		if s := next(); s.err != nil {
			t.Fatalf("second start: %v, %s", s.err, &s.output)
		}
	}
	for _, s := range starts {
		s.stdin.Close()
	}
	window := next()
	if window.err != nil {
		t.Fatalf("window: %v, %s", window.err, &window.output)
	}
	_, shown, found := strings.Cut(window.output.String(), "window ")
	shown, _, _ = strings.Cut(shown, "\n")
	if !found || filepath.Dir(shown) != dir {
		t.Fatalf("window shows %q, want 1 of the images, %s", shown, &window.output)
	}
}
