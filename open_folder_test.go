package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenContainingFolder(t *testing.T) {
	bin := t.TempDir()
	out := filepath.Join(t.TempDir(), "opened")
	script := "#!/bin/sh\nprintf '%s' \"$1\" > " + out + ".tmp && mv " + out + ".tmp " + out + "\n"
	if err := os.WriteFile(filepath.Join(bin, "xdg-open"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	dir := filepath.Join(t.TempDir(), "my exports #1")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (&App{}).OpenContainingFolder(filepath.Join(dir, "favorites.zip")); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		if got, err := os.ReadFile(out); err == nil {
			if string(got) != dir {
				t.Fatalf("opened %q, want %q", got, dir)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("xdg-open did not run")
}

func TestOpenContainingFolderRejectsBadPaths(t *testing.T) {
	for path, want := range map[string]string{
		"favorites.zip":                 "absolute",
		"/no/such/folder/favorites.zip": "open folder",
	} {
		err := (&App{}).OpenContainingFolder(path)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("OpenContainingFolder(%q) = %v, want an error with %q", path, err, want)
		}
	}
}
