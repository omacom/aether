package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The start of the window and `make install` must remove the same files.
func TestRemoveOldURLHandler(t *testing.T) {
	entry := func(line string) string { return "[Desktop Entry]\nName=Aether URL Handler\n" + line + "\n" }
	tests := []struct {
		name    string
		content string
		link    bool
		removed bool
	}{
		{name: "written at start", content: entry(`Exec="/usr/bin/aether" --handle-url %u`), removed: true},
		{name: "written from a folder with spaces", content: entry(`Exec="/home/a b/aether-linux-amd64" --handle-url %u`), removed: true},
		{name: "copied by make install", content: entry("Exec=aether --handle-url %u"), removed: true},
		{name: "other program", content: entry("Exec=other --handle-url %u")},
		{name: "wrapper of the user", content: entry("Exec=env A=1 /usr/bin/aether --handle-url %u")},
		{name: "other option", content: entry("Exec=aether --handle-urls %u")},
		{name: "no Exec line", content: entry("# aether --handle-url")},
		{name: "link", content: entry("Exec=aether --handle-url %u"), link: true},
	}
	setup := func(t *testing.T, content string, link bool) (home, path string) {
		home = t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", "")
		path = filepath.Join(home, ".local", "share", "applications", oldURLHandlerFile)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		target := path
		if link {
			target = filepath.Join(home, "own.desktop")
			if err := os.Symlink(target, path); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return home, path
	}
	check := func(t *testing.T, path string, removed bool) {
		t.Helper()
		if _, err := os.Lstat(path); os.IsNotExist(err) != removed {
			t.Errorf("removed = %v, want %v (%v)", os.IsNotExist(err), removed, err)
		}
	}
	for _, tt := range tests {
		t.Run("start/"+tt.name, func(t *testing.T) {
			_, path := setup(t, tt.content, tt.link)
			if err := RemoveOldURLHandler(); err != nil {
				t.Fatal(err)
			}
			check(t, path, tt.removed)
		})
		t.Run("make install/"+tt.name, func(t *testing.T) {
			home, path := setup(t, tt.content, tt.link)
			cmd := exec.Command("make", "-C", "../..", "remove-old-url-handler", "HOME="+home)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("make: %v\n%s", err, out)
			}
			check(t, path, tt.removed)
		})
	}
}

func TestRemoveOldURLHandlerUsesXDGDataHome(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	path := filepath.Join(data, "applications", oldURLHandlerFile)
	if err := RemoveOldURLHandler(); err != nil {
		t.Fatalf("no file: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("Exec=aether --handle-url %u\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveOldURLHandler(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("file stayed: %v", err)
	}
}
