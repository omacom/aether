package theme

import "aether/internal/omarchy"

// ThemeSource is the theme that the editor state was loaded from.
type ThemeSource struct {
	// Name is the folder name of the theme. A stored source finds its folders
	// again by it.
	Name          string   `json:"name,omitempty"`
	Toml          string   `json:"toml"` // already sanitized when untrusted
	Dirs          []string `json:"dirs"` // lowest layer first
	Trusted       bool     `json:"trusted"`
	Files         []string `json:"files"` // manifest, to name missing files
	LeftOut       []string `json:"leftOut"`
	LinksLeftOut  []string `json:"linksLeftOut"`  // links out of a trusted theme
	NeovimChanged bool     `json:"neovimChanged"` // C21
	// Baseline is what the editor held, by mode, when Toml was read or written.
	// A save changes only what differs from it. Nil means the colors of Toml.
	Baseline map[string]SourcePalette `json:"baseline,omitempty"`
}

// SourcePalette is the editor's colors of one mode.
type SourcePalette struct {
	Colors   []string          `json:"colors"`
	Extended map[string]string `json:"extended"`
	Native   map[string]string `json:"native"`
}

// ModeState is the palette of the mode that is not on screen.
type ModeState struct {
	LightMode        bool              `json:"lightMode"`
	Palette          []string          `json:"palette"`
	BasePalette      []string          `json:"basePalette"`
	ExtendedColors   map[string]string `json:"extendedColors"`
	NativeColors     map[string]string `json:"nativeColors"`
	WallpaperPath    string            `json:"wallpaperPath"`
	WallpaperBlur    bool              `json:"wallpaperBlur"`
	AdditionalImages []string          `json:"additionalImages"`
	// Adjustments and LockedColors let a blueprint keep both palettes as they
	// were (C13).
	Adjustments  map[string]float64 `json:"adjustments,omitempty"`
	LockedColors []int              `json:"lockedColors,omitempty"`
	Edited       bool               `json:"edited"`
}

// ModePalette is one mode of a ThemeDocument.
type ModePalette struct {
	Palette        []string            `json:"palette"`
	ExtendedColors map[string]string   `json:"extendedColors"`
	NativeColors   map[string]string   `json:"nativeColors"`
	Wallpapers     []DocumentWallpaper `json:"wallpapers"` // the first is the main one
}

// DocumentWallpaper is one wallpaper of a mode.
type DocumentWallpaper struct {
	Path   string `json:"path"`
	Shared bool   `json:"shared"` // both modes have it
}

// ThemeDocument is a theme as the editor loads it. A damaged theme gives a
// *omarchy.ThemeFileError instead.
type ThemeDocument struct {
	Source       *ThemeSource           `json:"source,omitempty"` // the editor sends it back on every write
	Modes        []string               `json:"modes"`
	ShownMode    string                 `json:"shownMode"`
	Palettes     map[string]ModePalette `json:"palettes"` // by mode
	Look         omarchy.LookSettings   `json:"look"`
	TerminalBlur map[string]bool        `json:"terminalBlur"` // by mode, see omarchy.ThemeFile
	KeptSections []string               `json:"keptSections"`
	Missing      []string               `json:"missing"`
	LinksLeftOut []string               `json:"linksLeftOut"`
	HasFrame     bool                   `json:"hasFrame"`
}

// OutputPlan.Format values.
const (
	FormatColorsToml = "colors.toml"
	FormatThemeToml  = "theme.toml"
)

// OutputPlan.Reason values: why the output is not the wanted theme.toml.
const (
	ReasonAppPicks    = "app-picks"
	ReasonNeovim      = "neovim"
	ReasonUnsupported = "unsupported"
	ReasonCheckFailed = "check-failed"
)

// OutputPlan.Folder values.
const (
	FolderNew              = "new"
	FolderSameSource       = "same-source"
	FolderReplacesSettings = "replaces-settings"
	FolderUnmanaged        = "unmanaged"
)

// OutputPlan says what a save, apply or export writes, and every notice that
// comes with it. Lists are empty, not nil.
type OutputPlan struct {
	Format       string   `json:"format"`
	Reason       string   `json:"reason"`
	IgnoredPicks []string `json:"ignoredPicks"` // app ids
	LookOnly     bool     `json:"lookOnly"`     // clearing look settings would make the picks work (C30)
	LookLeftOut  []string `json:"lookLeftOut"`  // look keys, no theme.toml in the output (C31)
	LeftOut      []string `json:"leftOut"`
	// LinksLeftOut are the links of a theme that is not from someone else
	// which point outside it.
	LinksLeftOut []string `json:"linksLeftOut"`
	// DroppedPalette is the mode of a second palette that the output cannot
	// hold, "light" or "dark".
	DroppedPalette string   `json:"droppedPalette"`
	Missing        []string `json:"missing"`
	// Unusable are the additional images that are no picture or video.
	Unusable   []string `json:"unusable"`
	NeedsNewer bool     `json:"needsNewer"`
	Folder     string   `json:"updatesFolder"`
}
