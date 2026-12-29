package cli

import (
	"embed"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// The handler file of Aether 5.3.0 can call this until the window removes it.
func TestOldHandleURLOptionFailsAndWritesNothing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, filepath.Join(home, name))
	}
	var code int
	stderr := captureStderr(t, func() {
		code = Run([]string{"--handle-url", "aether://apply?colors=https://example.com/colors.toml&silent=true"}, embed.FS{})
	})
	if code == 0 {
		t.Error("exit code = 0, want an error")
	}
	if !strings.Contains(stderr, "Unknown command: --handle-url") {
		t.Errorf("stderr = %q", stderr)
	}
	err := filepath.WalkDir(home, func(path string, _ fs.DirEntry, err error) error {
		if path != home {
			t.Errorf("wrote %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
