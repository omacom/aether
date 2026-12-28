package theme

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"aether/internal/omarchy"
)

var omarchyThemeNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// ValidOmarchyThemeName reports whether name is safe as a theme directory and
// command argument.
func ValidOmarchyThemeName(name string) bool {
	return omarchyThemeNamePattern.MatchString(name)
}

// SaveAndApplyOmarchyTheme keeps bundle replacement and activation in one transaction.
func (w *Writer) SaveAndApplyOmarchyTheme(state *ThemeState, settings Settings, name string) (*ApplyResult, error) {
	if !ValidOmarchyThemeName(name) {
		return nil, fmt.Errorf("invalid Omarchy theme name %q", name)
	}
	target := filepath.Join(omarchy.UserThemesDir(), name)
	result, err := w.activateNativeTheme(state, settings, target, name)
	if result == nil {
		result = &ApplyResult{Success: false, IsOmarchy: true, ThemePath: target}
	}
	return result, err
}

// InstallOmarchyTheme generates a new named Omarchy theme and activates it.
// Existing themes are never overwritten by web imports.
func (w *Writer) InstallOmarchyTheme(state *ThemeState, settings Settings, name string) (*ApplyResult, error) {
	if !ValidOmarchyThemeName(name) {
		return nil, fmt.Errorf("invalid Omarchy theme name %q", name)
	}
	name = strings.ToLower(name)
	if !omarchy.IsInstalled() {
		return nil, fmt.Errorf("omarchy is not installed")
	}
	if omarchy.ThemeExists(name) {
		return nil, fmt.Errorf("Omarchy theme %q already exists", name)
	}

	targetDir := filepath.Join(omarchy.UserThemesDir(), name)
	result, err := w.activateNativeTheme(state, settings, targetDir, name)
	if err != nil {
		return nil, fmt.Errorf("install Omarchy theme %q: %w", name, err)
	}
	return result, nil
}
