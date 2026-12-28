package omarchy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aether/internal/platform"
)

// themeUnpackCommand is the tool omarchy theme set runs for a theme.toml.
const themeUnpackCommand = "omarchy-theme-unpack"

// ReadsThemeToml reports whether the installed Omarchy reads theme.toml. It
// looks for the tool on every call, so an Omarchy update needs no restart.
func ReadsThemeToml() bool {
	return platform.CommandExists(themeUnpackCommand)
}

// ChosenThemeMode returns the user's light/dark choice, or "".
func ChosenThemeMode() string {
	data, err := os.ReadFile(themeModeFile())
	if err != nil {
		return ""
	}
	mode := strings.TrimSpace(string(data))
	if mode != ModeLight && mode != ModeDark {
		return ""
	}
	return mode
}

// themeModeFile is where Omarchy keeps the choice, for every theme that has
// both modes.
func themeModeFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "omarchy", "theme-mode")
}

// writeThemeMode stores the choice and returns a function that puts back what
// was there: the earlier content, or no file.
func writeThemeMode(mode string) (restore func() error, err error) {
	path := themeModeFile()
	previous, err := os.ReadFile(path)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read Omarchy theme mode: %w", err)
	}
	if err := platform.EnsureDir(filepath.Dir(path)); err != nil {
		return nil, fmt.Errorf("create Omarchy state directory: %w", err)
	}
	if err := platform.WriteText(path, mode+"\n"); err != nil {
		return nil, fmt.Errorf("write Omarchy theme mode: %w", err)
	}
	return func() error {
		if existed {
			return platform.WriteText(path, string(previous))
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}, nil
}
