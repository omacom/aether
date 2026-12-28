package blueprint

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/wallpaper"
)

// ImportJSON imports a blueprint from a local JSON file.
func ImportJSON(filePath string) (*Blueprint, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var bp Blueprint
	if err := json.Unmarshal(data, &bp); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	if bp.Name == "" {
		bp.Name = strings.TrimSuffix(filepath.Base(filePath), ".json")
	}
	bp.Timestamp = time.Now().UnixMilli()
	if err := validateBlueprint(&bp); err != nil {
		return nil, fmt.Errorf("validate blueprint: %w", err)
	}

	return &bp, nil
}

// ImportFromURL downloads and imports a blueprint from a URL.
func ImportFromURL(url string) (*Blueprint, error) {
	path, err := wallpaper.DownloadToCache(url, wallpaper.MaxDocumentBytes)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read download: %w", err)
	}

	var bp Blueprint
	if err := json.Unmarshal(data, &bp); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	if bp.Name == "" {
		bp.Name = extractNameFromURL(url)
	}
	bp.DropLocalFiles()
	bp.Timestamp = time.Now().UnixMilli()
	if err := validateBlueprint(&bp); err != nil {
		return nil, fmt.Errorf("validate blueprint: %w", err)
	}

	return &bp, nil
}

// ImportBase16 parses a Base16 YAML file into a blueprint.
// Base16 YAML format: base00-base0F keys with hex values.
//
// Base16 colour mapping to ANSI 16-colour palette:
//
//	base00 → 0  (black / background)
//	base03 → 8  (bright black / comments)
//	base05 → 7  (white / foreground)
//	base07 → 15 (bright white)
//	base08 → 1  (red)          + 9  (bright red)
//	base0B → 2  (green)        + 10 (bright green)
//	base0A → 3  (yellow)       + 11 (bright yellow)
//	base0D → 4  (blue)         + 12 (bright blue)
//	base0E → 5  (magenta)      + 13 (bright magenta)
//	base0C → 6  (cyan)         + 14 (bright cyan)
func ImportBase16(filePath string) (*Blueprint, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	return ParseBase16(data, strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)))
}

// ParseBase16 parses the content of a Base16 YAML file into a blueprint.
// The blueprint takes the name of the "scheme:" line, or fallbackName when
// the file has no such line. ImportBase16 calls it with the file stem.
func ParseBase16(data []byte, fallbackName string) (*Blueprint, error) {
	content := string(data)
	base := make(map[int]string, 16)
	var scheme, author, variant string

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || (strings.HasPrefix(line, "#") && !strings.Contains(line, ":")) {
			continue
		}

		if strings.HasPrefix(line, "scheme:") {
			scheme = parseYAMLValue(strings.TrimPrefix(line, "scheme:"))
		}
		if strings.HasPrefix(line, "author:") {
			author = parseYAMLValue(strings.TrimPrefix(line, "author:"))
		}
		if strings.HasPrefix(line, "variant:") {
			variant = parseYAMLValue(strings.TrimPrefix(line, "variant:"))
		}

		// Parse base00-base0F
		for i := 0; i < 16; i++ {
			key := fmt.Sprintf("base%02X:", i)
			if strings.HasPrefix(line, key) {
				val := parseYAMLValue(strings.TrimPrefix(line, key))
				// Strip inline comments: "090300" #  ---- → 090300
				if idx := strings.Index(val, "#"); idx > 0 {
					before := val[:idx]
					if strings.TrimSpace(before) != "" {
						val = strings.TrimSpace(before)
					}
				}
				val = strings.Trim(val, `"' `)
				if val != "" && !strings.HasPrefix(val, "#") {
					val = "#" + val
				}
				base[i] = color.ExpandShortHex(val)
			}
		}
	}

	// Validate we got enough base colours
	if len(base) < 8 {
		return nil, fmt.Errorf("not enough colors found (got %d)", len(base))
	}

	// Map base16 to ANSI 16-colour palette
	colors := [16]string{
		base[0x00], // 0  black / background
		base[0x08], // 1  red
		base[0x0B], // 2  green
		base[0x0A], // 3  yellow
		base[0x0D], // 4  blue
		base[0x0E], // 5  magenta
		base[0x0C], // 6  cyan
		base[0x05], // 7  white / foreground
		base[0x03], // 8  bright black
		base[0x08], // 9  bright red
		base[0x0B], // 10 bright green
		base[0x0A], // 11 bright yellow
		base[0x0D], // 12 bright blue
		base[0x0E], // 13 bright magenta
		base[0x0C], // 14 bright cyan
		base[0x07], // 15 bright white
	}

	name := scheme
	if name == "" {
		name = fallbackName
	}
	_ = author

	bp := &Blueprint{
		Name: name,
		Palette: PaletteData{
			Colors:    colors[:],
			LightMode: isLightScheme(variant, colors[0]),
		},
		Timestamp: time.Now().UnixMilli(),
	}
	if err := validateBlueprint(bp); err != nil {
		return nil, fmt.Errorf("validate Base16 scheme: %w", err)
	}

	return bp, nil
}

// isLightScheme follows the "variant:" line of a Base16 file. Older files have
// none, so the background decides, by the same rule as isLightColor in the app.
func isLightScheme(variant, background string) bool {
	switch strings.ToLower(variant) {
	case "light":
		return true
	case "dark":
		return false
	}
	rgb := color.HexToRGB(background)
	return (rgb.R*299+rgb.G*587+rgb.B*114)/1000 > 128
}

// ImportColorsTomlFromURL downloads a colors.toml file into the web-import
// cache and parses it into a blueprint. See ImportColorsTomlMode for mode.
func ImportColorsTomlFromURL(url, mode string) (*Blueprint, error) {
	path, err := wallpaper.DownloadToCache(url, wallpaper.MaxDocumentBytes)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	bp, err := ImportColorsTomlMode(path, mode)
	if err != nil {
		return nil, err
	}
	if name := extractNameFromURL(url); name != "" && name != "imported_blueprint" {
		bp.Name = strings.TrimSuffix(name, ".toml")
	}
	return bp, nil
}

// ImportCurrentColorsToml loads the active Omarchy palette. It reads no other
// file.
func ImportCurrentColorsToml() (*Blueprint, error) {
	path := omarchy.CurrentThemeColorsPath()
	var bp *Blueprint
	var err error
	// Omarchy writes only the keys a theme.toml has.
	if _, statErr := os.Stat(filepath.Join(filepath.Dir(path), "theme.toml")); statErr == nil {
		bp, err = importResolvedColors(path)
	} else {
		bp, err = ImportColorsToml(path)
	}
	if err != nil {
		return nil, fmt.Errorf("load active Omarchy palette: %w", err)
	}
	return bp, nil
}

func importResolvedColors(filePath string) (*Blueprint, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	_, _, _, mode := omarchy.ParseColorsToml(string(data))
	return paletteBlueprint(filePath, mode, omarchy.PaletteFromColorsToml(string(data)))
}

// ImportColorsToml parses a colors.toml or theme.toml file into a blueprint. A
// theme.toml gives the palette of the mode Omarchy would show.
func ImportColorsToml(filePath string) (*Blueprint, error) {
	return ImportColorsTomlMode(filePath, "")
}

// ImportColorsTomlMode is ImportColorsToml with the mode to load from a
// theme.toml: omarchy.ModeLight, omarchy.ModeDark or "" for the shown one. A
// mode the theme lacks gives the shown one. A colors.toml has one palette.
func ImportColorsTomlMode(filePath, mode string) (*Blueprint, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	if omarchy.IsThemeFile(string(data)) {
		return importThemeFile(filePath, string(data), mode)
	}

	colors, bg, fg, parsedMode, extended := omarchy.ParseColorsTomlFull(string(data))

	// Fill empty slots: use bg for dark colors (0,8), fg for light colors (7,15)
	if bg == "" {
		bg = "#1a1b26"
	}
	if fg == "" {
		fg = "#a9b1d6"
	}
	for i := range colors {
		if colors[i] == "" {
			if i == 0 || i == 8 {
				colors[i] = bg
			} else if i == 7 || i == 15 {
				colors[i] = fg
			} else {
				// Still empty — leave as-is, will be caught below
			}
		}
	}

	filled := 0
	for _, c := range colors {
		if c != "" {
			filled++
		}
	}
	if filled < 2 {
		return nil, fmt.Errorf("not enough colors found (got %d of 16)", filled)
	}

	name := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	// Preserve the theme's explicit accent/cursor/selection so the import
	// stays faithful instead of re-deriving them from the palette.
	ext := map[string]string{}
	for k, v := range extended {
		ext[k] = v
	}
	bp := &Blueprint{
		Name: name,
		Palette: PaletteData{
			Colors:         colors[:],
			ExtendedColors: ext,
			NativeColors:   omarchy.ParseNativeColors(string(data)),
			LightMode:      parsedMode == "light",
			Mode:           parsedMode,
		},
		Timestamp: time.Now().UnixMilli(),
	}
	if err := validateBlueprint(bp); err != nil {
		return nil, fmt.Errorf("validate colors.toml: %w", err)
	}

	return bp, nil
}

// importThemeFile takes one mode's colors from a theme.toml, and nothing else.
func importThemeFile(filePath, text, mode string) (*Blueprint, error) {
	if mode == "" {
		mode = omarchy.ChosenThemeMode()
	}
	file, err := omarchy.ParseThemeFile(text, mode)
	if err != nil {
		return nil, fmt.Errorf("parse theme.toml: %w", err)
	}
	bp, err := paletteBlueprint(filePath, file.Mode, file.Palettes[file.Mode])
	if err != nil {
		return nil, err
	}
	bp.FromThemeToml = true
	return bp, nil
}

// paletteBlueprint holds a palette as Omarchy resolved it. A hue the theme
// leaves out takes the foreground, so that the palette is complete.
func paletteBlueprint(filePath, mode string, palette omarchy.ThemePalette) (*Blueprint, error) {
	colors := palette.Colors
	if colors[0] == "" || colors[7] == "" {
		return nil, fmt.Errorf("no background and foreground color found")
	}
	for i := range colors {
		if colors[i] == "" {
			colors[i] = colors[7]
			if i == 8 {
				colors[i] = colors[0]
			}
		}
	}
	bp := &Blueprint{
		Name: strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)),
		Palette: PaletteData{
			Colors:         colors[:],
			ExtendedColors: palette.Extended,
			NativeColors:   palette.Native,
			LightMode:      mode == omarchy.ModeLight,
			Mode:           mode,
		},
		Timestamp: time.Now().UnixMilli(),
	}
	if err := validateBlueprint(bp); err != nil {
		return nil, fmt.Errorf("validate colors: %w", err)
	}
	return bp, nil
}

// parseYAMLValue extracts a clean value from a YAML line fragment.
func parseYAMLValue(raw string) string {
	v := strings.TrimSpace(raw)
	// Strip inline comments (# preceded by space)
	if idx := strings.Index(v, " #"); idx >= 0 {
		v = strings.TrimSpace(v[:idx])
	}
	v = strings.Trim(v, `"' `)
	return v
}

func extractNameFromURL(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		name := parts[len(parts)-1]
		name = strings.TrimSuffix(name, ".json")
		if name != "" {
			return name
		}
	}
	return "imported_blueprint"
}

// SaveImported saves an imported blueprint to the blueprints directory. When
// its name is taken, the import gets the next free one, such as "Ocean 2".
func SaveImported(bp *Blueprint) (string, error) {
	svc := NewService()
	blueprints, dir, err := svc.loadForUpdate()
	if err != nil {
		return "", err
	}
	defer dir.Close()
	name := bp.Name
	for i := 2; len(findNamed(blueprints, bp.Name)) > 0; i++ {
		bp.Name = fmt.Sprintf("%s %d", name, i)
	}

	stem := fmt.Sprintf("%s_imported_%d", bp.Name, time.Now().Unix())
	path, err := svc.availablePath(stem, nil)
	if err != nil {
		return "", err
	}
	if err := platform.WriteJSON(path, bp); err != nil {
		return "", err
	}
	return path, nil
}
