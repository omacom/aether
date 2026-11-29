package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunAsyncReapsTheChild(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "pid")
	tool := writeScript(t, "echo $$ > '"+marker+"'")
	if err := RunAsync(tool); err != nil {
		t.Fatal(err)
	}
	var pid string
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if b, _ := os.ReadFile(marker); len(b) > 0 && b[len(b)-1] == '\n' {
			pid = string(b[:len(b)-1])
			if _, err := os.Stat("/proc/" + pid); os.IsNotExist(err) {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if pid == "" {
		t.Fatal("script did not start")
	}
	t.Fatalf("process %s is still in /proc: not reaped", pid)
}

func TestRunStdoutReturnsStdoutOnly(t *testing.T) {
	tool := writeScript(t, "echo out\necho err >&2")
	got, err := RunStdout(5*time.Second, 1024, tool)
	if err != nil {
		t.Fatal(err)
	}
	if got != "out\n" {
		t.Errorf("RunStdout() = %q, want %q", got, "out\n")
	}
}

func TestRunStdoutNonZeroExit(t *testing.T) {
	tool := writeScript(t, "echo out\nexit 3")
	if _, err := RunStdout(5*time.Second, 1024, tool); err == nil {
		t.Fatal("RunStdout() returned no error for exit code 3")
	}
}

func TestRunStdoutStartError(t *testing.T) {
	if _, err := RunStdout(time.Second, 1024, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("RunStdout() returned no error for a missing command")
	}
}

func TestRunStdoutOutputLimit(t *testing.T) {
	tool := writeScript(t, "head -c 5000 /dev/zero | tr '\\0' a")
	_, err := RunStdout(5*time.Second, 100, tool)
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("RunStdout() error = %v, want ErrOutputTooLarge", err)
	}
}

func TestRunStdoutOutputAtLimit(t *testing.T) {
	tool := writeScript(t, "printf 12345")
	got, err := RunStdout(5*time.Second, 5, tool)
	if err != nil || got != "12345" {
		t.Fatalf("RunStdout() = %q, %v", got, err)
	}
}

func TestRunStdoutTimeoutWithChildHoldingPipe(t *testing.T) {
	tool := writeScript(t, "sleep 30 &\nsleep 30")
	start := time.Now()
	_, err := RunStdout(500*time.Millisecond, 1024, tool)
	if err == nil {
		t.Fatal("RunStdout() returned no error after the time limit")
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("RunStdout() took %s, want 4s or less", elapsed)
	}
}
