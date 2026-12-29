package main

// The App side of theme.toml: the fields every request carries, the 3 calls of
// the editor, and the refusals the frontend explains. Every value of a request
// is untrusted: the backend reads and copies only the files of real theme
// folders and the wallpapers, which have to be images.

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"aether/internal/blueprint"
	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ThemeFileFields are the theme.toml parts of a theme, beside the palette on
// screen. All absent is a colors.toml theme with one palette. An absent
// OtherMode or Look keeps what the source has; a Look that is present is the
// whole wanted set.
type ThemeFileFields struct {
	Source    *theme.ThemeSource    `json:"source,omitempty"`
	OtherMode *theme.ModeState      `json:"otherMode,omitempty"`
	Look      *omarchy.LookSettings `json:"look,omitempty"`
}

// PlanThemeOutputRequest is what would be written, to the theme folder Name or
// as an export.
type PlanThemeOutputRequest struct {
	ApplyThemeRequest
	Name   string `json:"name"`
	Export bool   `json:"export"`
}

// LoadThemeForEditing reads the Library theme called name, both palettes
// included. It writes nothing.
func (a *App) LoadThemeForEditing(name string) (*theme.ThemeDocument, error) {
	return theme.LoadThemeDocument(name)
}

// PlanThemeOutput says what a save, apply or export of the request writes. It
// writes nothing.
func (a *App) PlanThemeOutput(req PlanThemeOutputRequest) (theme.OutputPlan, error) {
	return theme.PlanThemeOutput(requestState(req.ApplyThemeRequest), req.Settings, req.Name, req.Export)
}

// AddPalette returns the other mode of the palette on screen. It changes
// nothing.
func (a *App) AddPalette(req ApplyThemeRequest) (*theme.ModeState, error) {
	return theme.AddPalette(requestState(req))
}

// requestState is the theme state that a request stands for.
func requestState(req ApplyThemeRequest) *theme.ThemeState {
	palette, roles := buildColorRoles(req.Palette, req.ExtendedColors)
	appOverrides := req.AppOverrides
	if appOverrides == nil {
		appOverrides = make(map[string]map[string]string)
	}
	return &theme.ThemeState{
		Palette:          palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		ColorRoles:       roles,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AdditionalImages: req.AdditionalImages,
		AppOverrides:     appOverrides,
		Source:           req.Source,
		OtherMode:        req.OtherMode,
		Look:             req.Look,
	}
}

func stateFields(state *theme.ThemeState) ThemeFileFields {
	return ThemeFileFields{Source: state.Source, OtherMode: state.OtherMode, Look: state.Look}
}

// checkWallpapers refuses a main wallpaper that is not named like an image. An
// additional image does not stop a write: the writer leaves it out when it is no
// picture or video, so that no request or blueprint can name any other file of
// the user's.
func checkWallpapers(state *theme.ThemeState) error {
	paths := []string{state.WallpaperPath}
	if other := state.OtherMode; other != nil {
		paths = append(paths, other.WallpaperPath)
	}
	for _, path := range paths {
		if path != "" && !theme.IsImageFile(path) {
			return fmt.Errorf("unsupported image file: %s", path)
		}
	}
	return nil
}

// nameSource keeps the theme's name on the source a write returns, so that a
// blueprint can find the theme's files again. A plain apply writes the "aether"
// folder, which the next apply replaces, so it keeps the earlier name.
func nameSource(result *theme.ApplyResult, from *theme.ThemeSource) {
	if result == nil || result.Source == nil {
		return
	}
	result.Source.Name = filepath.Base(result.ThemePath)
	if filepath.Clean(result.ThemePath) == filepath.Clean(platform.OmarchyThemeDir()) && from != nil && from.Name != "" {
		result.Source.Name = from.Name
	}
}

// showOtherPalette puts the other palette of s on screen. Each keeps its
// wallpapers.
func (a *App) showOtherPalette(s *theme.ThemeState) {
	other := s.OtherMode
	shown := &theme.ModeState{
		LightMode:        s.LightMode,
		Palette:          slices.Clone(s.Palette[:]),
		BasePalette:      slices.Clone(s.BasePalette[:]),
		ExtendedColors:   maps.Clone(s.ExtendedColors),
		NativeColors:     maps.Clone(s.NativeColors),
		WallpaperPath:    s.WallpaperPath,
		WallpaperBlur:    s.WallpaperBlur,
		AdditionalImages: s.AdditionalImages,
		Adjustments:      adjustmentsMap(s.Adjustments),
		Edited:           other.Edited,
	}
	for index, locked := range s.LockedColors {
		if locked {
			shown.LockedColors = append(shown.LockedColors, index)
		}
	}
	slices.Sort(shown.LockedColors)

	var palette, base [16]string
	copy(palette[:], other.Palette)
	base = palette
	copy(base[:], other.BasePalette)
	s.ExtendedColors = maps.Clone(other.ExtendedColors)
	if s.ExtendedColors == nil {
		s.ExtendedColors = map[string]string{}
	}
	s.NativeColors = maps.Clone(other.NativeColors)
	s.SetPalette(palette)
	s.BasePalette = base
	s.LightMode = other.LightMode
	s.WallpaperPath, s.WallpaperBlur = other.WallpaperPath, other.WallpaperBlur
	s.AdditionalImages = slices.Clone(other.AdditionalImages)
	s.Adjustments = a.adjustmentsFromBlueprint(&blueprint.Blueprint{Adjustments: other.Adjustments})
	s.LockedColors = map[int]bool{}
	for _, index := range other.LockedColors {
		s.LockedColors[index] = true
	}
	s.OtherMode = shown
}

func adjustmentsMap(adj color.Adjustments) map[string]float64 {
	var values map[string]float64
	if data, err := json.Marshal(adj); err == nil {
		_ = json.Unmarshal(data, &values)
	}
	return values
}

// ThemeNotices is what the editor says about a theme that another source
// loaded: a blueprint, a remote command or an imported file.
type ThemeNotices struct {
	Missing       []string        `json:"missing,omitempty"`     // pictures and theme files that are gone
	LookLeftOut   []string        `json:"lookLeftOut,omitempty"` // bad window settings that were dropped
	SourceDamaged bool            `json:"sourceDamaged,omitempty"`
	KeptSections  []string        `json:"keptSections,omitempty"`
	TerminalBlur  map[string]bool `json:"terminalBlur,omitempty"`
	HasFrame      bool            `json:"hasFrame,omitempty"`
	// FromThemeToml says that only the colors of a theme.toml were imported.
	FromThemeToml bool `json:"fromThemeToml,omitempty"`
}

// blueprintNotices reads the details from the blueprint's stored theme.toml.
func blueprintNotices(bp *blueprint.Blueprint) ThemeNotices {
	notices := ThemeNotices{
		Missing:       bp.MissingFiles(),
		LookLeftOut:   bp.LookLeftOut,
		SourceDamaged: bp.SourceDamaged,
	}
	if bp.Source != nil {
		details := bp.ThemeDetails()
		notices.KeptSections, notices.TerminalBlur, notices.HasFrame = details.KeptSections, details.TerminalBlur, details.HasFrame
	}
	return notices
}

// fields are the notices as the keys of a map that goes to the frontend.
func (n ThemeNotices) fields() map[string]interface{} {
	values := map[string]interface{}{}
	if data, err := json.Marshal(n); err == nil {
		_ = json.Unmarshal(data, &values)
	}
	return values
}

// addThemeFields adds a blueprint's theme.toml parts and notices to its
// ListBlueprints entry. A plain blueprint with its files adds nothing.
func addThemeFields(entry map[string]interface{}, bp *blueprint.Blueprint) {
	notices := blueprintNotices(bp)
	// The editor downloads nothing, so a gone wallpaper with a URL counts too.
	if path := bp.Palette.Wallpaper; bp.Palette.WallpaperURL != "" && path != "" && !platform.FileExists(path) {
		notices.Missing = append([]string{path}, notices.Missing...)
	}
	maps.Copy(entry, notices.fields())
	if bp.Source != nil || bp.OtherMode != nil {
		entry["missing"] = notices.Missing
	}
	if bp.Look != nil {
		entry["look"] = bp.Look
	}
	if bp.OtherMode != nil {
		entry["otherMode"] = bp.OtherMode
	}
	if bp.Source != nil {
		entry["source"] = bp.Source
	}
}

// marshalBindingError makes the fields of a refused write the cause of the
// failed call, also when the error is wrapped. Nil keeps the default.
func marshalBindingError(err error) []byte {
	var cause any
	var refusal *omarchy.ThemeFileError
	var full *theme.RecoveryFullError
	switch {
	case errors.As(err, &refusal):
		cause = refusal
	case errors.As(err, &full):
		cause = map[string]string{"code": "recovery-full", "path": full.Path}
	default:
		return nil
	}
	data, marshalErr := json.Marshal(cause)
	if marshalErr != nil {
		return nil
	}
	return data
}

func appService(app *App) application.Service {
	return application.NewServiceWithOptions(app, application.ServiceOptions{MarshalError: marshalBindingError})
}

func modeName(light bool) string {
	if light {
		return omarchy.ModeLight
	}
	return omarchy.ModeDark
}
