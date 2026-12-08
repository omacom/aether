package omarchy

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aether/internal/color"
	"aether/internal/platform"
	"aether/internal/template"
)

type EditorTheme struct {
	Name            string                       `json:"name"`
	Dir             string                       `json:"dir"`
	ColorsPath      string                       `json:"colorsPath"`
	Mode            string                       `json:"mode"`
	Colors          map[string]string            `json:"colors"`
	ExplicitKeys    []string                     `json:"explicitKeys"`
	NativeColors    map[string]string            `json:"nativeColors"`
	Wallpapers      []string                     `json:"wallpapers"`
	ActiveWallpaper string                       `json:"activeWallpaper"`
	IsOmarchyTheme  bool                         `json:"isOmarchyTheme"`
	IsWritable      bool                         `json:"isWritable"`
	IsCurrent       bool                         `json:"isCurrent"`
	AppOverrides    map[string]map[string]string `json:"appOverrides"`
	HandWrittenApps []string                     `json:"handWrittenApps"`
}

type ThemeSummary struct {
	Name           string `json:"name"`
	Path           string `json:"path"`
	RealPath       string `json:"realPath"`
	Mode           string `json:"mode"`
	Background     string `json:"background"`
	Foreground     string `json:"foreground"`
	Accent         string `json:"accent"`
	WallpaperCount int    `json:"wallpaperCount"`
	IsCurrent      bool   `json:"isCurrent"`
	IsWritable     bool   `json:"isWritable"`
}

var canonicalToInternalKey = map[string]string{
	"darker_background":    "darker_bg",
	"dark_background":      "dark_bg",
	"lighter_background":   "lighter_bg",
	"dark_foreground":      "dark_fg",
	"light_foreground":     "light_fg",
	"bright_foreground":    "bright_fg",
	"selection_foreground": "selection_foreground",
	"selection":            "selection",
	"cursor":               "cursor",
	"accent":               "accent",
	"muted":                "muted",
	"orange":               "orange",
	"brown":                "brown",
}

var aliasToCanonicalKey = map[string]string{
	"bg":                   "background",
	"fg":                   "foreground",
	"dark_bg":              "dark_background",
	"darker_bg":            "darker_background",
	"lighter_bg":           "lighter_background",
	"dark_fg":              "dark_foreground",
	"light_fg":             "light_foreground",
	"bright_fg":            "bright_foreground",
	"purple":               "magenta",
	"bright_purple":        "bright_magenta",
	"selection_background": "selection",
}

func isPathWritable(dir string) bool {
	stockRoot := filepath.Clean(stockThemesDir())
	cleanDir := filepath.Clean(dir)
	if cleanDir == stockRoot || strings.HasPrefix(cleanDir, stockRoot+string(filepath.Separator)) {
		return false
	}
	info, err := os.Stat(cleanDir)
	return err == nil && info.IsDir()
}

// ListThemeSummaries returns installed Omarchy themes sorted by name with
// resolved real paths so symlinked git repos are transparent to the editor and MCP.
func ListThemeSummaries() ([]ThemeSummary, error) {
	themes, err := LoadAllThemes()
	if err != nil {
		return nil, err
	}
	out := make([]ThemeSummary, 0, len(themes))
	for _, t := range themes {
		realPath := t.Path
		if resolved, err := filepath.EvalSymlinks(t.Path); err == nil {
			realPath = resolved
		}
		accent := t.ExtendedColors["accent"]
		if accent == "" && len(t.Colors) > 4 {
			accent = t.Colors[4]
		}
		mode := t.Mode
		if mode == "" {
			mode = inferModeFromBackground(t.Background)
		}
		out = append(out, ThemeSummary{
			Name:           t.Name,
			Path:           t.Path,
			RealPath:       realPath,
			Mode:           mode,
			Background:     t.Background,
			Foreground:     t.Foreground,
			Accent:         accent,
			WallpaperCount: len(t.Wallpapers),
			IsCurrent:      t.IsCurrentTheme,
			IsWritable:     isPathWritable(realPath),
		})
	}
	return out, nil
}

func inferModeFromBackground(bg string) string {
	if color.IsHexColor(bg) && color.RelativeLuminance(bg) >= 0.35 {
		return "light"
	}
	return "dark"
}

// LoadEditorTheme opens an Omarchy theme by name (slug or display name),
// directory path, or direct colors.toml file path.
func LoadEditorTheme(nameOrPath string) (*EditorTheme, error) {
	target := strings.TrimSpace(nameOrPath)
	if target == "" {
		target = GetCurrentThemeName()
	}
	if strings.HasPrefix(target, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			target = filepath.Join(home, target[2:])
		}
	}

	var themeName, themeDir, colorsPath string
	var wallpapers []string
	var isOmarchy, isCurrent bool

	if info, err := os.Stat(target); err == nil {
		if info.IsDir() {
			themeDir = target
			colorsPath = filepath.Join(target, "colors.toml")
		} else {
			colorsPath = target
			themeDir = filepath.Dir(target)
		}
		if resolved, err := filepath.EvalSymlinks(themeDir); err == nil {
			themeDir = resolved
			colorsPath = filepath.Join(resolved, filepath.Base(colorsPath))
		}
		themeName = filepath.Base(themeDir)
		wallpapers = listBackgrounds(filepath.Join(themeDir, "backgrounds"))

		if themes, err := LoadAllThemes(); err == nil {
			for _, t := range themes {
				resolved, _ := filepath.EvalSymlinks(t.Path)
				if filepath.Clean(resolved) == filepath.Clean(themeDir) || filepath.Clean(t.Path) == filepath.Clean(themeDir) {
					themeName = t.Name
					isOmarchy = true
					isCurrent = t.IsCurrentTheme
					if len(t.Wallpapers) > 0 {
						wallpapers = t.Wallpapers
					}
					break
				}
			}
		}
	} else {
		themes, loadErr := LoadAllThemes()
		if loadErr != nil {
			return nil, fmt.Errorf("list Omarchy themes: %w", loadErr)
		}
		slug := SlugifyThemeName(target)
		var matched *Theme
		for i := range themes {
			t := &themes[i]
			if strings.EqualFold(t.Name, target) || t.Name == slug {
				matched = t
				break
			}
		}
		if matched == nil {
			return nil, fmt.Errorf("theme %q not found", nameOrPath)
		}
		themeName = matched.Name
		themeDir = matched.Path
		if resolved, err := filepath.EvalSymlinks(themeDir); err == nil {
			themeDir = resolved
		}
		colorsPath = filepath.Join(themeDir, "colors.toml")
		if _, statErr := os.Stat(colorsPath); statErr != nil {
			if found := firstThemeFile(matched.Sources, "colors.toml"); found != "" {
				colorsPath = found
			}
		}
		wallpapers = matched.Wallpapers
		isOmarchy = true
		isCurrent = matched.IsCurrentTheme
	}

	raw, err := os.ReadFile(colorsPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", colorsPath, err)
	}
	content := string(raw)

	palette, bg, fg, mode, extended := ParseColorsTomlFull(content)
	native := ParseNativeColors(content)
	if mode == "" {
		mode = inferModeFromBackground(bg)
	}
	lightMode := mode == "light"

	accent := extended["accent"]
	if accent == "" {
		accent = palette[4]
	}
	cursor := extended["cursor"]
	if cursor == "" {
		cursor = fg
	}
	selFg := extended["selection_foreground"]
	if selFg == "" {
		selFg = bg
	}
	selBg := extended["selection_background"]
	if selBg == "" {
		selBg = fg
	}

	roles := template.ColorRoles{
		Background: bg, Foreground: fg,
		Black: palette[0], Red: palette[1], Green: palette[2], Yellow: palette[3],
		Blue: palette[4], Magenta: palette[5], Cyan: palette[6], White: palette[7],
		BrightBlack: palette[8], BrightRed: palette[9], BrightGreen: palette[10],
		BrightYellow: palette[11], BrightBlue: palette[12], BrightMagenta: palette[13],
		BrightCyan: palette[14], BrightWhite: palette[15],
		Accent: accent, Cursor: cursor,
		SelectionForeground: selFg, SelectionBackground: selBg,
	}
	colors := editorColorsFromRoles(roles, lightMode, extended)

	kv := ParseColorsKV(content)
	explicitSet := make(map[string]bool)
	for rawKey, val := range kv {
		if !color.IsHexColor(val) {
			continue
		}
		canon := rawKey
		if mapped, ok := aliasToCanonicalKey[rawKey]; ok {
			canon = mapped
		}
		if _, exists := colors[canon]; exists {
			colors[canon] = strings.ToLower(val)
			explicitSet[canon] = true
		}
	}
	explicitKeys := make([]string, 0, len(explicitSet))
	for k := range explicitSet {
		explicitKeys = append(explicitKeys, k)
	}
	sort.Strings(explicitKeys)

	activeWP := ""
	if curBG := currentBackgroundPath(); curBG != "" {
		curBase := filepath.Base(curBG)
		for _, wp := range wallpapers {
			if filepath.Base(wp) == curBase {
				activeWP = wp
				break
			}
		}
	}
	if activeWP == "" && len(wallpapers) > 0 {
		activeWP = wallpapers[0]
	}

	return &EditorTheme{
		Name:            themeName,
		Dir:             themeDir,
		ColorsPath:      colorsPath,
		Mode:            mode,
		Colors:          colors,
		ExplicitKeys:    explicitKeys,
		NativeColors:    native,
		Wallpapers:      wallpapers,
		ActiveWallpaper: activeWP,
		IsOmarchyTheme:  isOmarchy,
		IsWritable:      isPathWritable(themeDir),
		IsCurrent:       isCurrent,
		AppOverrides:    LoadAppOverrides(themeDir),
		HandWrittenApps: HandWrittenApps(themeDir),
	}, nil
}

func editorColorsFromRoles(roles template.ColorRoles, lightMode bool, extended map[string]string) map[string]string {
	vars := template.BuildVariables(roles, lightMode, extended)
	colors := make(map[string]string, len(color.AllCanonicalKeys))
	for _, key := range color.AllCanonicalKeys {
		lookup := key
		if mapped, ok := canonicalToInternalKey[key]; ok {
			lookup = mapped
		}
		if val := vars[lookup]; color.IsHexColor(val) {
			colors[key] = strings.ToLower(val)
		}
	}
	return colors
}

// EditorColorsFromPalette expands a 16-color ANSI palette (slot 0 is the
// background, slot 7 the foreground) into the full editor key set.
func EditorColorsFromPalette(p [16]string, lightMode bool) map[string]string {
	roles := template.ColorRoles{
		Background: p[0], Foreground: p[7],
		Black: p[0], Red: p[1], Green: p[2], Yellow: p[3],
		Blue: p[4], Magenta: p[5], Cyan: p[6], White: p[7],
		BrightBlack: p[8], BrightRed: p[9], BrightGreen: p[10],
		BrightYellow: p[11], BrightBlue: p[12], BrightMagenta: p[13],
		BrightCyan: p[14], BrightWhite: p[15],
		Accent: p[4], Cursor: p[7],
		SelectionForeground: p[0], SelectionBackground: p[7],
	}
	return editorColorsFromRoles(roles, lightMode, nil)
}

// SaveColorsToml surgically updates colors.toml in place, preserving existing
// comments, blank lines, ordering, and non-palette keys.
func SaveColorsToml(
	colorsPath string,
	mode string,
	colors map[string]string,
	nativeColors map[string]string,
	includeKeys map[string]bool,
	archiveBackup bool,
) (string, error) {
	if colorsPath == "" {
		return "", fmt.Errorf("colors.toml path is required")
	}
	if resolved, err := filepath.EvalSymlinks(colorsPath); err == nil {
		colorsPath = resolved
	}
	if !isPathWritable(filepath.Dir(colorsPath)) {
		return "", fmt.Errorf("refusing to write to stock Omarchy theme %s", colorsPath)
	}

	if mode != "light" && mode != "dark" {
		mode = inferModeFromBackground(colors["background"])
	}

	existing, readErr := os.ReadFile(colorsPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		return "", fmt.Errorf("read %s: %w", colorsPath, readErr)
	}

	backupPath := ""
	if archiveBackup && readErr == nil && len(existing) > 0 {
		archiveDir := filepath.Join(filepath.Dir(colorsPath), "archive", "palettes")
		if err := os.MkdirAll(archiveDir, 0o755); err != nil {
			return "", fmt.Errorf("create palette archive: %w", err)
		}
		backupPath = filepath.Join(archiveDir, fmt.Sprintf("colors-%s.toml", time.Now().Format("20060102-150405")))
		if err := os.WriteFile(backupPath, existing, 0o644); err != nil {
			return "", fmt.Errorf("write palette archive: %w", err)
		}
	}

	desired := make(map[string]string, len(colors)+len(nativeColors)+1)
	desired["mode"] = mode
	for _, k := range color.AllCanonicalKeys {
		if hex := strings.ToLower(strings.TrimSpace(colors[k])); color.IsHexColor(hex) {
			desired[k] = hex
		}
	}
	for k, v := range nativeColors {
		if strings.TrimSpace(v) != "" {
			desired[k] = v
		}
	}

	var outLines []string
	written := make(map[string]bool)

	if readErr == nil {
		lines := strings.Split(string(existing), "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		for _, line := range lines {
			updated, key, matched := replaceTomlLine(line, desired)
			if matched {
				outLines = append(outLines, updated)
				written[key] = true
				if canon, ok := aliasToCanonicalKey[key]; ok {
					written[canon] = true
				}
				continue
			}
			outLines = append(outLines, line)
		}
	}

	var extras []string
	if !written["mode"] {
		extras = append(extras, fmt.Sprintf("mode = %q", mode))
	}
	for _, k := range color.AllCanonicalKeys {
		if written[k] {
			continue
		}
		if includeKeys != nil && !includeKeys[k] {
			continue
		}
		if val, ok := desired[k]; ok {
			extras = append(extras, fmt.Sprintf("%s = %q", k, val))
		}
	}
	nativeKeys := make([]string, 0, len(nativeColors))
	for k := range nativeColors {
		if !written[k] && strings.TrimSpace(nativeColors[k]) != "" {
			nativeKeys = append(nativeKeys, k)
		}
	}
	sort.Strings(nativeKeys)
	for _, k := range nativeKeys {
		extras = append(extras, fmt.Sprintf("%s = %q", k, nativeColors[k]))
	}

	if len(extras) > 0 {
		if len(outLines) > 0 && strings.TrimSpace(outLines[len(outLines)-1]) != "" {
			outLines = append(outLines, "")
		}
		outLines = append(outLines, extras...)
	}

	content := strings.Join(outLines, "\n") + "\n"
	if err := platform.WriteText(colorsPath, content); err != nil {
		return backupPath, fmt.Errorf("write %s: %w", colorsPath, err)
	}
	return backupPath, nil
}

func replaceTomlLine(line string, desired map[string]string) (string, string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return line, "", false
	}
	eqIdx := strings.IndexByte(line, '=')
	if eqIdx < 0 {
		return line, "", false
	}
	rawKey := strings.TrimSpace(line[:eqIdx])
	lookupKey := rawKey
	if canon, ok := aliasToCanonicalKey[rawKey]; ok {
		if _, hasRaw := desired[rawKey]; !hasRaw {
			lookupKey = canon
		}
	}
	newVal, ok := desired[lookupKey]
	if !ok {
		return line, "", false
	}

	prefix := line[:eqIdx]
	rhs := line[eqIdx+1:]
	leadingWS := rhs[:len(rhs)-len(strings.TrimLeft(rhs, " \t"))]
	rest := strings.TrimLeft(rhs, " \t")

	comment := ""
	var quote byte
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case '"', '\'':
			if quote == 0 {
				quote = rest[i]
			} else if quote == rest[i] && (i == 0 || rest[i-1] != '\\') {
				quote = 0
			}
		case '#':
			if quote == 0 && i > 0 && (rest[i-1] == ' ' || rest[i-1] == '\t') {
				comment = strings.TrimLeft(rest[i:], " \t")
				i = len(rest)
			}
		}
	}

	if leadingWS == "" {
		leadingWS = " "
	}
	formatted := fmt.Sprintf("%s=%s%q", prefix, leadingWS, newVal)
	if comment != "" {
		formatted += " " + comment
	}
	return formatted, rawKey, true
}

// ApplyThemeSkipBackground activates an Omarchy theme while preserving the
// current desktop wallpaper so live color tweaks do not cycle backgrounds.
func ApplyThemeSkipBackground(name string) error {
	if !IsInstalled() {
		return fmt.Errorf("omarchy is not installed")
	}
	if err := validateThemeName(name); err != nil {
		return err
	}
	if _, err := platform.RunSyncEnv(
		map[string]string{"OMARCHY_THEME_SKIP_BACKGROUND": "1"},
		"omarchy", "theme", "set", name,
	); err != nil {
		return fmt.Errorf("activate Omarchy theme %q: %w", name, err)
	}
	return nil
}

// ApplyLivePreview writes the current palette to Aether's managed scratch theme
// and activates it without modifying any user theme repo or cycling wallpapers.
func ApplyLivePreview(mode string, colors map[string]string, nativeColors map[string]string) error {
	if !IsInstalled() {
		return fmt.Errorf("omarchy is not installed")
	}
	previewDir := filepath.Join(UserThemesDir(), "aether")
	if err := os.MkdirAll(previewDir, 0o755); err != nil {
		return fmt.Errorf("create preview theme directory: %w", err)
	}
	if err := MarkManagedTheme(previewDir); err != nil {
		return fmt.Errorf("mark preview theme: %w", err)
	}
	if err := rememberPreviousTheme("aether"); err != nil {
		return err
	}
	colorsPath := filepath.Join(previewDir, "colors.toml")
	include := make(map[string]bool, len(color.AllCanonicalKeys))
	for _, k := range color.AllCanonicalKeys {
		if k != "selection_foreground" && k != "cursor" {
			include[k] = true
		}
	}
	if _, err := SaveColorsToml(colorsPath, mode, colors, nativeColors, include, false); err != nil {
		return err
	}
	return ApplyThemeSkipBackground("aether")
}
