package blueprint

// A blueprint with a theme.toml or two palettes. The file is untrusted input:
// anyone can write one, so a load keeps nothing that would give it more trust
// than it has (C8).

import (
	"maps"
	"slices"
	"strings"

	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"

	toml "github.com/pelletier/go-toml/v2"
)

// cleanThemeData makes the theme.toml fields of a decoded blueprint safe. The
// source's folders and trust flag are never taken from the file, what Omarchy
// refuses from a stranger's theme.toml is removed, and bad look values go.
func (b *Blueprint) cleanThemeData() {
	b.SourceDamaged = false
	if source := b.Source; source != nil {
		source.Trusted = false
		source.Dirs = []string{}
		b.storedToml = source.Toml
		if source.Toml != "" {
			clean, removed, err := omarchy.Sanitize(source.Toml)
			if err != nil {
				b.Source, b.SourceDamaged = nil, true
			}
			source.Toml = clean
			for _, name := range removed {
				if !slices.Contains(source.LeftOut, name) {
					source.LeftOut = append(source.LeftOut, name)
				}
			}
		}
	}
	b.cleanLook()
}

// RestoreSource finds the folders of the source theme again by its name, so
// that the theme's own files come along (C13, C6). The Library does it on each
// load; an imported file gets its folders only once it is in the Library.
func (b *Blueprint) RestoreSource() {
	source := b.Source
	if source == nil || source.Name == "" {
		return
	}
	b.gone, b.restored = theme.RestoreSource(source, b.storedToml), true
	// What came back is not left out any more.
	_, back, err := omarchy.Sanitize(source.Toml)
	if err != nil {
		return
	}
	source.LeftOut = slices.DeleteFunc(source.LeftOut, func(name string) bool {
		return slices.Contains(back, name)
	})
}

// DropLocalFiles removes every path on this computer, and the name that would
// bring in an installed theme's files. A remote blueprint must pick neither.
func (b *Blueprint) DropLocalFiles() {
	b.Palette.Wallpaper, b.Palette.WallpaperSource, b.Palette.AdditionalImages = "", "", nil
	b.Palette.WallpaperBlur = b.Palette.WallpaperBlur && b.Palette.WallpaperURL != ""
	if other := b.OtherMode; other != nil {
		other.WallpaperPath, other.WallpaperBlur, other.AdditionalImages = "", false, nil
	}
	if b.Source != nil {
		b.Source.Name, b.Source.Dirs = "", []string{}
	}
}

// cleanLook drops and names every look setting Omarchy would not take.
func (b *Blueprint) cleanLook() {
	b.LookLeftOut = nil
	if b.Look == nil {
		return
	}
	// A border gradient may name colors, which differ between the modes.
	shown := omarchy.ModeDark
	if b.Palette.LightMode {
		shown = omarchy.ModeLight
	}
	palettes := map[string]string{shown: colorsToml(b.Palette.Colors, b.Palette.ExtendedColors, b.Palette.NativeColors)}
	if other := b.OtherMode; other != nil {
		mode := omarchy.ModeDark
		if other.LightMode {
			mode = omarchy.ModeLight
		}
		if mode != shown {
			palettes[mode] = colorsToml(other.Palette, other.ExtendedColors, other.NativeColors)
		}
	}
	for _, layer := range []struct {
		mode   string
		values map[string]omarchy.LookValue
	}{{"", b.Look.Both}, {omarchy.ModeLight, b.Look.Light}, {omarchy.ModeDark, b.Look.Dark}} {
		applies := slices.Sorted(maps.Keys(palettes))
		if _, ok := palettes[layer.mode]; ok {
			applies = []string{layer.mode}
		}
		for _, key := range slices.Sorted(maps.Keys(layer.values)) {
			entry := layer.values[key]
			ok := isLookKey(key)
			switch {
			case !ok:
			case entry.State == omarchy.LookOK:
				value := entry.Value
				for _, mode := range applies {
					if ok {
						entry.Value, ok = omarchy.CheckLookValue(key, value, palettes[mode])
					}
				}
			case entry.State == omarchy.LookRejected || entry.State == omarchy.LookLocked:
				// The source's own value, which no write takes from here.
				entry.Value = nil
			default:
				ok = false
			}
			if ok {
				layer.values[key] = entry
				continue
			}
			delete(layer.values, key)
			name := key
			if layer.mode != "" {
				name = layer.mode + "." + key
			}
			b.LookLeftOut = append(b.LookLeftOut, name)
		}
	}
}

func isLookKey(key string) bool {
	return slices.Contains([]string{
		omarchy.LookGapsIn, omarchy.LookGapsOut, omarchy.LookBorderSize,
		omarchy.LookActiveBorder, omarchy.LookInactiveBorder, omarchy.LookRounding,
		omarchy.LookBlurEnabled, omarchy.LookBlurSize, omarchy.LookShadowEnabled,
		omarchy.LookShadowRange, omarchy.LookTermOpacity,
	}, key)
}

// colorsToml writes a palette under Omarchy's names, as CheckLookValue reads it.
func colorsToml(colors []string, extended, native map[string]string) string {
	values := maps.Clone(native)
	if values == nil {
		values = map[string]string{}
	}
	slots := []string{
		"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
		"muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
	}
	for i := 0; i < len(slots) && i < len(colors); i++ {
		values[slots[i]] = colors[i]
	}
	long := map[string]string{
		"dark_bg": "dark_background", "darker_bg": "darker_background", "lighter_bg": "lighter_background",
		"dark_fg": "dark_foreground", "light_fg": "light_foreground", "bright_fg": "bright_foreground",
	}
	for key, value := range extended {
		if name, ok := long[key]; ok {
			key = name
		}
		if value != "" {
			values[key] = value
		}
	}
	var out strings.Builder
	for _, key := range slices.Sorted(maps.Keys(values)) {
		out.WriteString(key + " = \"" + values[key] + "\"\n")
	}
	return out.String()
}

// ThemeDetails is what the stored theme.toml says about itself.
type ThemeDetails struct {
	KeptSections []string
	TerminalBlur map[string]bool
	HasFrame     bool
}

// ThemeDetails reads the details from the stored text, so that a blueprint
// cannot claim anything else.
func (b *Blueprint) ThemeDetails() ThemeDetails {
	details := ThemeDetails{KeptSections: []string{}, TerminalBlur: map[string]bool{}}
	if b.Source == nil || b.Source.Toml == "" {
		return details
	}
	file, err := omarchy.ParseThemeFile(b.Source.Toml, "")
	if err != nil {
		return details
	}
	details.KeptSections = append(details.KeptSections, file.Kept...)
	details.TerminalBlur = file.TerminalBlur
	var document map[string]any
	if toml.Unmarshal([]byte(file.Text), &document) == nil {
		for _, table := range []any{document, document[omarchy.ModeLight], document[omarchy.ModeDark]} {
			layer, _ := table.(map[string]any)
			windows, _ := layer["windows"].(map[string]any)
			if _, ok := windows["frame"]; ok {
				details.HasFrame = true
			}
		}
	}
	return details
}

// ShowMode puts the palette of mode, omarchy.ModeLight or omarchy.ModeDark, on
// screen when it is the other one. Each palette keeps its own wallpapers.
func (b *Blueprint) ShowMode(mode string) {
	other := b.OtherMode
	if other == nil || (mode != omarchy.ModeLight && mode != omarchy.ModeDark) {
		return
	}
	light := mode == omarchy.ModeLight
	if b.Palette.LightMode == light || other.LightMode != light {
		return
	}
	shown := b.Palette
	b.OtherMode = &theme.ModeState{
		LightMode:        shown.LightMode,
		Palette:          shown.Colors,
		BasePalette:      shown.Colors,
		ExtendedColors:   shown.ExtendedColors,
		NativeColors:     shown.NativeColors,
		WallpaperPath:    shown.Wallpaper,
		WallpaperBlur:    shown.WallpaperBlur,
		AdditionalImages: shown.AdditionalImages,
		Adjustments:      b.Adjustments,
		LockedColors:     shown.LockedColors,
		Edited:           other.Edited,
	}
	// The URL and source belong to the wallpaper that leaves the screen.
	b.Palette = PaletteData{
		Colors:           other.Palette,
		ExtendedColors:   other.ExtendedColors,
		NativeColors:     other.NativeColors,
		LightMode:        other.LightMode,
		Mode:             mode,
		Wallpaper:        other.WallpaperPath,
		WallpaperBlur:    other.WallpaperBlur,
		AdditionalImages: other.AdditionalImages,
		LockedColors:     other.LockedColors,
	}
	b.Adjustments = other.Adjustments
}

// MissingFiles names the pictures and theme files the blueprint refers to that
// are gone (C13). Without RestoreSource none of the theme's files come along.
func (b *Blueprint) MissingFiles() []string {
	missing := []string{}
	add := func(paths ...string) {
		for _, path := range paths {
			if path != "" && !platform.FileExists(path) && !slices.Contains(missing, path) {
				missing = append(missing, path)
			}
		}
	}
	// A wallpaper with a URL is downloaded again.
	if b.Palette.WallpaperURL == "" {
		add(b.Palette.Wallpaper)
	}
	add(b.Palette.AdditionalImages...)
	if other := b.OtherMode; other != nil {
		add(other.WallpaperPath)
		add(other.AdditionalImages...)
	}
	if b.Source != nil {
		files := b.Source.Files
		if b.restored {
			files = b.gone
		}
		for _, file := range files {
			if !slices.Contains(missing, file) {
				missing = append(missing, file)
			}
		}
	}
	return missing
}
