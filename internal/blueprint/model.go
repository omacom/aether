package blueprint

import (
	"encoding/json"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/theme"
)

// Blueprint represents a saved theme configuration.
type Blueprint struct {
	Name         string                       `json:"name"`
	Palette      PaletteData                  `json:"palette"`
	Adjustments  map[string]float64           `json:"adjustments,omitempty"`
	AppOverrides map[string]map[string]string `json:"appOverrides,omitempty"`
	Settings     Settings                     `json:"settings,omitempty"`
	Timestamp    int64                        `json:"timestamp"`
	// The theme.toml fields of theme.ThemeState. Older blueprints have none.
	Source    *theme.ThemeSource    `json:"source,omitempty"`
	OtherMode *theme.ModeState      `json:"otherMode,omitempty"`
	Look      *omarchy.LookSettings `json:"look,omitempty"`
	// Metadata (not persisted in the JSON, populated on load)
	Path     string `json:"-"`
	Filename string `json:"-"`
	// FromThemeToml marks a color import that read a theme.toml, so the caller
	// can say that only its colors came along (C14).
	FromThemeToml bool `json:"-"`
	// LookLeftOut names the look settings the load dropped as bad.
	LookLeftOut []string `json:"-"`
	// SourceDamaged marks a load that dropped a theme.toml it could not read.
	SourceDamaged bool `json:"-"`
	// storedToml is the source's text before the load cleaned it, and gone the
	// theme files that RestoreSource did not find again.
	storedToml string
	gone       []string
	restored   bool
}

// UnmarshalJSON removes state for integrations no longer supported by Aether.
// It also writes each "#rgb" color as "#rrggbb", because templates read 6 digits.
// A load does not write the file.
func (b *Blueprint) UnmarshalJSON(data []byte) error {
	type Alias Blueprint
	var decoded Alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*b = Blueprint(decoded)
	delete(b.AppOverrides, "gtk")
	for i, value := range b.Palette.Colors {
		b.Palette.Colors[i] = color.ExpandShortHex(value)
	}
	expandColors(b.Palette.ExtendedColors)
	if other := b.OtherMode; other != nil {
		for _, colors := range [][]string{other.Palette, other.BasePalette} {
			for i, value := range colors {
				colors[i] = color.ExpandShortHex(value)
			}
		}
		expandColors(other.ExtendedColors)
	}
	for _, overrides := range b.AppOverrides {
		expandColors(overrides)
	}
	b.cleanThemeData()
	return nil
}

func expandColors(colors map[string]string) {
	for key, value := range colors {
		colors[key] = color.ExpandShortHex(value)
	}
}

// PaletteData holds the palette colors and associated data.
type PaletteData struct {
	Colors           []string          `json:"colors"`
	Wallpaper        string            `json:"wallpaper,omitempty"`
	WallpaperBlur    bool              `json:"wallpaperBlur,omitempty"`
	WallpaperURL     string            `json:"wallpaperUrl,omitempty"`
	LightMode        bool              `json:"lightMode,omitempty"`
	Mode             string            `json:"mode,omitempty"` // "light"/"dark"/"" — preserves the three-valued mode LightMode collapses
	LockedColors     []int             `json:"lockedColors,omitempty"`
	ExtendedColors   map[string]string `json:"extendedColors,omitempty"`
	NativeColors     map[string]string `json:"nativeColors,omitempty"`
	AdditionalImages []string          `json:"additionalImages,omitempty"`
	WallpaperSource  string            `json:"wallpaperSource,omitempty"`
}

// UnmarshalJSON handles both formats for lockedColors:
//   - []int  — indices of locked colors, e.g. [0, 15]
//   - []bool — positional booleans, e.g. [false, true, ...] → [1]
func (p *PaletteData) UnmarshalJSON(data []byte) error {
	// Use an alias to avoid infinite recursion.
	type Alias PaletteData
	raw := struct {
		Alias
		RawLocked json.RawMessage `json:"lockedColors,omitempty"`
	}{}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = PaletteData(raw.Alias)

	if len(raw.RawLocked) == 0 || string(raw.RawLocked) == "null" {
		return nil
	}

	// Try []int first (the canonical format).
	var ints []int
	if err := json.Unmarshal(raw.RawLocked, &ints); err == nil {
		p.LockedColors = ints
		return nil
	}

	// Fall back to []bool (exported blueprint format).
	var bools []bool
	if err := json.Unmarshal(raw.RawLocked, &bools); err == nil {
		p.LockedColors = nil
		for i, locked := range bools {
			if locked {
				p.LockedColors = append(p.LockedColors, i)
			}
		}
		return nil
	}

	// Neither format — ignore the field rather than failing the whole import.
	p.LockedColors = nil
	return nil
}

// Settings holds theme generation settings.
type Settings struct {
	IncludeNeovim        *bool  `json:"includeNeovim,omitempty"`
	IncludeZed           *bool  `json:"includeZed,omitempty"`
	IncludeVscode        *bool  `json:"includeVscode,omitempty"`
	SelectedNeovimConfig string `json:"selectedNeovimConfig,omitempty"`
}
