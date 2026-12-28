package omarchy

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// Mode names as theme.toml and Omarchy write them.
const (
	ModeLight = "light"
	ModeDark  = "dark"
)

// Look setting keys: the paths in theme.toml that Aether can edit.
const (
	LookGapsIn         = "hyprland.gaps_in"
	LookGapsOut        = "hyprland.gaps_out"
	LookBorderSize     = "hyprland.border_size"
	LookActiveBorder   = "hyprland.active_border"
	LookInactiveBorder = "hyprland.inactive_border"
	LookRounding       = "hyprland.rounding"
	LookBlurEnabled    = "hyprland.blur.enabled"
	LookBlurSize       = "hyprland.blur.size"
	LookShadowEnabled  = "hyprland.shadow.enabled"
	LookShadowRange    = "hyprland.shadow.range"
	LookTermOpacity    = "terminal.opacity"
)

// LookValue states.
const (
	LookOK       = "ok"
	LookRejected = "rejected" // Omarchy refuses the value
	LookLocked   = "locked"   // Aether has no safe edit for it
)

// ThemeFileError codes.
const (
	ErrUnsafeEdit = "unsafe-edit"
	ErrUnmanaged  = "unmanaged"
	ErrDamaged    = "damaged"
	ErrActivation = "activation"
	// ErrRefusedNew: Omarchy did not read a theme.toml made from no source, and
	// a colors.toml alone would lose a part of the theme.
	ErrRefusedNew = "refused-new"
)

// ApplyBlockedNeedsNewer is the Theme.ApplyBlockedReason of a theme that only
// a newer Omarchy can apply (C16).
const ApplyBlockedNeedsNewer = "needs-newer-omarchy"

// ThemePalette is one mode of a theme, fully resolved as Omarchy does it.
type ThemePalette struct {
	Colors   [16]string        `json:"colors"`
	Extended map[string]string `json:"extended"` // every editable key, so no Aether-derived shade shows
	Native   map[string]string `json:"native"`
}

// ThemeFile is a parsed theme.toml.
type ThemeFile struct {
	Text      string
	Mode      string // shown mode
	Preferred string
	Modes     []string
	Palettes  map[string]ThemePalette
	Kept      []string // sections Aether keeps but cannot edit (C4)
	Look      LookSettings
	// TerminalBlur is terminal.blur as each mode resolves it. It turns window
	// blur on when hyprland.blur.enabled is not set.
	TerminalBlur map[string]bool
}

// LookValue is one look setting as the file or the editor has it.
//
// Value is a whole number, a number (terminal.opacity), a bool, four whole
// numbers (gaps_out) or a gradient string (the borders). A value that came
// through JSON holds float64 and []any, so check it against the key before a
// write: Omarchy takes 8 and refuses 8.0.
type LookValue struct {
	Value any    `json:"value,omitempty"`
	Raw   string `json:"raw,omitempty"` // source text when State is not LookOK
	State string `json:"state"`         // LookOK, LookRejected or LookLocked
}

// LookSettings holds the look settings by key. An absent key is "not set".
type LookSettings struct {
	Both  map[string]LookValue `json:"both"`
	Light map[string]LookValue `json:"light"`
	Dark  map[string]LookValue `json:"dark"`
}

// ThemeEdits is the wanted end state of an edited theme. A zero field keeps
// what the file has.
type ThemeEdits struct {
	// Palettes holds the wanted colors by mode. A mode that the file lacks is
	// added (C22). A mode without an entry is not changed. In a palette, an
	// empty slot or a missing Extended key is left to Omarchy's fallbacks, a
	// missing Native key keeps the file's, and Extended["cursor"] is ignored,
	// as Omarchy always takes bright_foreground.
	Palettes map[string]ThemePalette
	// Mode is the new mode of a one-palette theme. Palettes then has the new
	// name, and Look still the loaded layers.
	Mode string
	// Look, when not nil, is every look setting the file is to have: a key that
	// is missing is cleared. An entry whose State is not LookOK stays as it is.
	Look         *LookSettings
	BrowserColor string  // [browser] color
	Neovim       *string // Neovim preset source; "" removes [neovim]
}

// NewTheme is the input of a theme.toml that has no source file (C19).
type NewTheme struct {
	Mode         string            // theme.mode
	Colors       map[string]string // rendered colors.toml by mode, one or two
	Look         *LookSettings
	BrowserColor string
	Neovim       string // Neovim preset source
}

// ThemeFileError is every refusal the UI must explain. The UI translates it
// from the fields; the Go text is for the log, the CLI and IPC. Wails sends the
// fields as the cause of the failed call, so an App method must return it
// unwrapped or the service must unwrap it in MarshalError.
type ThemeFileError struct {
	Code    string `json:"code"`
	Section string `json:"section,omitempty"`
	Key     string `json:"key,omitempty"`
	Line    int    `json:"line,omitempty"`
}

func (e *ThemeFileError) Error() string {
	if e.Code == ErrRefusedNew {
		return "Omarchy could not read the new theme.toml, so nothing was saved."
	}
	parts := []string{"theme.toml: " + e.Code}
	if e.Section != "" {
		parts = append(parts, "section "+e.Section)
	}
	if e.Key != "" {
		parts = append(parts, "key "+e.Key)
	}
	if e.Line > 0 {
		parts = append(parts, "line "+strconv.Itoa(e.Line))
	}
	return strings.Join(parts, ", ")
}

// ParseThemeFile reads a theme.toml. chosenMode is the user's light/dark
// choice, or "". A file Omarchy refuses gives a *ThemeFileError.
func ParseThemeFile(text, chosenMode string) (*ThemeFile, error) {
	doc, err := parseTomlDoc(text)
	if err != nil {
		return nil, err
	}
	a := analyzeTheme(doc)
	if err := a.usable(chosenMode); err != nil {
		return nil, err
	}
	file := &ThemeFile{
		Text:         text,
		Mode:         a.layout.shown(chosenMode),
		Preferred:    a.layout.preferred,
		Modes:        slices.Clone(a.layout.modes),
		Palettes:     map[string]ThemePalette{},
		Kept:         keptSections(doc.values),
		Look:         readLook(doc, a.layout, a.resolved),
		TerminalBlur: map[string]bool{},
	}
	for _, mode := range a.layout.modes {
		file.Palettes[mode] = paletteOf(a.raw[mode], a.resolved[mode].colors)
		blur, _ := lookupPath(a.layout.documents[mode], []string{"terminal", "blur"})
		file.TerminalBlur[mode] = blur == true
	}
	return file, nil
}

var reColorsTable = regexp.MustCompile(`(?m)^[ \t]*\[[ \t]*(?:(?:light|dark)[ \t]*\.[ \t]*)?colors[ \t]*\]`)

// IsThemeFile reports by content whether text is a theme.toml rather than a
// colors.toml: it has a [colors] table. A file that is not valid TOML counts
// when it has the header, so that it is reported as a damaged theme.toml.
func IsThemeFile(text string) bool {
	var values map[string]any
	if err := toml.Unmarshal([]byte(text), &values); err != nil {
		return reColorsTable.MatchString(text)
	}
	// A terminal config such as alacritty.toml has only tables under [colors].
	hasColors := func(table map[string]any) bool {
		for _, value := range tableOf(table["colors"]) {
			if _, ok := value.(string); ok {
				return true
			}
		}
		return false
	}
	return hasColors(values) || hasColors(tableOf(values[ModeLight])) || hasColors(tableOf(values[ModeDark]))
}

// Edit returns the file text with changes made and every other byte kept. A
// *ThemeFileError names the value it cannot change with certainty (C9).
func (f *ThemeFile) Edit(changes ThemeEdits) (string, error) {
	text, err := f.edit(changes)
	if err != nil {
		return "", err
	}
	return text, nil
}

// NewThemeFile writes a theme.toml for a theme that has no source file. It
// leaves out colors Omarchy would drop, so ask ThemeTomlHolds first. Look
// entries whose State is not LookOK are left out.
func NewThemeFile(theme NewTheme) (string, error) {
	return newThemeFile(theme)
}

// Sanitize removes what Omarchy refuses from an untrusted theme.toml and names
// what it removed (C8).
func Sanitize(text string) (clean string, removed []string, err error) {
	return sanitizeThemeFile(text)
}
