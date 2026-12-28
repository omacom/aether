package omarchy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadsThemeTomlFollowsTheToolOnEveryCall(t *testing.T) {
	binDir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", binDir)

	if ReadsThemeToml() || DetectCapabilities().ThemeToml {
		t.Fatal("theme.toml reported as read without the unpack tool")
	}
	tool := filepath.Join(binDir, "omarchy-theme-unpack")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !ReadsThemeToml() || !DetectCapabilities().ThemeToml {
		t.Fatal("unpack tool on PATH not detected")
	}
	if err := os.Remove(tool); err != nil {
		t.Fatal(err)
	}
	if ReadsThemeToml() {
		t.Fatal("detection was cached")
	}
}

func TestChosenThemeMode(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if got := ChosenThemeMode(); got != "" {
		t.Fatalf("ChosenThemeMode() without a file = %q", got)
	}
	for content, want := range map[string]string{"light\n": "light", " dark ": "dark", "sepia\n": "", "": ""} {
		writeThemeName(t, themeModeFile(), content)
		if got := ChosenThemeMode(); got != want {
			t.Errorf("ChosenThemeMode() for %q = %q, want %q", content, got, want)
		}
	}
}

// The fake omarchy logs each command with the mode file as it is at that moment
// and fails the command named by AETHER_FAIL.
const modeScript = `#!/bin/sh
mode=none
[ -f "$HOME/.local/state/omarchy/theme-mode" ] && read -r mode < "$HOME/.local/state/omarchy/theme-mode"
printf '%s|%s\n' "$*" "$mode" >> "$AETHER_COMMAND_LOG"
case "$1 $2" in
  "$AETHER_FAIL") echo "failed" >&2; exit 7 ;;
esac
`

func TestActivateThemeWithModeWritesItOrPutsItBack(t *testing.T) {
	tests := []struct {
		name      string
		fail      string // fake command that fails
		installed string // where install itself fails: "before" or "after"
		wantErr   bool
	}{
		{name: "success"},
		{name: "background fails", fail: "theme bg", wantErr: true},
		{name: "theme set fails", fail: "theme set", wantErr: true},
		{name: "install fails first", installed: "before", wantErr: true},
		{name: "install fails after activation", installed: "after", wantErr: true},
	}
	for _, tt := range tests {
		for _, earlier := range []string{"", "dark\n", "custom"} {
			t.Run(tt.name+"/"+strings.TrimSpace(earlier), func(t *testing.T) {
				home := t.TempDir()
				binDir := t.TempDir()
				logPath := filepath.Join(home, "commands")
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
				t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
				t.Setenv("PATH", binDir)
				t.Setenv("AETHER_COMMAND_LOG", logPath)
				t.Setenv("AETHER_FAIL", tt.fail)
				if err := os.WriteFile(filepath.Join(binDir, "omarchy"), []byte(modeScript), 0o755); err != nil {
					t.Fatal(err)
				}
				if earlier != "" {
					writeThemeName(t, themeModeFile(), earlier)
				}

				err := ActivateThemeWithOptions("aether", filepath.Join(home, "new.png"), ActivateOptions{Mode: ModeLight}, func(activate func() error) error {
					if tt.installed == "before" {
						return os.ErrPermission
					}
					if err := activate(); err != nil {
						return err
					}
					if tt.installed == "after" {
						return os.ErrPermission
					}
					return nil
				})
				if (err != nil) != tt.wantErr {
					t.Fatalf("error = %v, want error %v", err, tt.wantErr)
				}

				want := earlier
				if !tt.wantErr {
					want = "light\n"
				}
				data, err := os.ReadFile(themeModeFile())
				if want == "" {
					if !os.IsNotExist(err) {
						t.Fatalf("mode file = %q, %v; want none", data, err)
					}
				} else if string(data) != want {
					t.Fatalf("mode file = %q, %v; want %q", data, err, want)
				}

				if tt.name == "success" {
					before := strings.TrimSpace(earlier)
					if before == "" {
						before = "none"
					}
					log, err := os.ReadFile(logPath)
					if err != nil {
						t.Fatal(err)
					}
					wantLog := "theme bg set " + filepath.Join(home, "new.png") + "|" + before + "\ntheme set aether|light\n"
					if string(log) != wantLog {
						t.Fatalf("commands = %q, want %q", log, wantLog)
					}
				}
			})
		}
	}
}

func TestActivateThemeModeWithoutWallpaper(t *testing.T) {
	home := t.TempDir()
	binDir := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("PATH", binDir)
	t.Setenv("AETHER_COMMAND_LOG", filepath.Join(home, "commands"))
	if err := os.WriteFile(filepath.Join(binDir, "omarchy"), []byte(modeScript), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := ActivateThemeWithOptions("aether", "", ActivateOptions{Mode: ModeDark}, nil); err != nil {
		t.Fatal(err)
	}
	if got := ChosenThemeMode(); got != ModeDark {
		t.Fatalf("mode = %q, want dark", got)
	}
	// No mode leaves the choice alone.
	if err := ActivateTheme("aether", ""); err != nil {
		t.Fatal(err)
	}
	if got := ChosenThemeMode(); got != ModeDark {
		t.Fatalf("mode after plain activation = %q, want dark", got)
	}
	if err := ActivateThemeWithOptions("aether", "", ActivateOptions{Mode: "sepia"}, nil); err == nil {
		t.Fatal("invalid mode accepted")
	}
}

func TestActivateThemeDoesNotSetThemeWhenModeCannotBeWritten(t *testing.T) {
	home := t.TempDir()
	binDir := t.TempDir()
	logPath := filepath.Join(home, "commands")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("PATH", binDir)
	t.Setenv("AETHER_COMMAND_LOG", logPath)
	if err := os.WriteFile(filepath.Join(binDir, "omarchy"), []byte(modeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(themeModeFile(), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := ActivateThemeWithOptions("aether", "", ActivateOptions{Mode: ModeLight}, nil); err == nil {
		t.Fatal("activation succeeded with an unreadable mode file")
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatalf("theme was set: %v", err)
	}
}
