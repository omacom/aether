package cli

import (
	"encoding/json"
	"os"
	"path/filepath"

	"aether/internal/platform"
	"aether/internal/theme"
)

// ApplySettings are the settings of an apply that no editor sends. A theme
// whose colorscheme was changed while it was open takes the saved choice, as
// the editor does (C21). Without it the theme's own [neovim] would go.
func ApplySettings(source *theme.ThemeSource) theme.Settings {
	settings := theme.DefaultApplySettings()
	if source == nil || !source.NeovimChanged {
		return settings
	}
	var saved theme.Settings
	data, err := os.ReadFile(filepath.Join(platform.ConfigDir(), "settings.json"))
	if err == nil && json.Unmarshal(data, &saved) == nil {
		settings.SelectedNeovimConfig = saved.SelectedNeovimConfig
	}
	return settings
}
