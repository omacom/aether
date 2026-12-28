package main

import (
	"fmt"
	"log"
	"os"
	"sync"

	"aether/cli"
	"aether/internal/blueprint"
	"aether/internal/events"
	"aether/internal/pending"
	"aether/internal/theme"
)

// pendingImportState holds the most recent pending import surfaced to the
// frontend. The dialog reads it via GetPendingExternalImport, then either
// confirms (applying the assets verbatim, no extraction) or cancels.
type pendingImportState struct {
	mu   sync.Mutex
	curr *pending.Import
}

// ExternalImportPreview is the payload sent to the frontend so the
// confirmation dialog can render swatches + wallpaper preview without making
// extra calls back into Go.
type ExternalImportPreview struct {
	HasExternalTheme bool     `json:"has_external_theme"`
	HasColors        bool     `json:"has_colors"`
	HasWallpaper     bool     `json:"has_wallpaper"`
	SourceURL        string   `json:"source_url"`
	Palette          []string `json:"palette,omitempty"`
	Wallpaper        string   `json:"wallpaper,omitempty"`
	ThemeName        string   `json:"theme_name,omitempty"`
	Mode             string   `json:"mode,omitempty"` // "light" | "dark" | ""
	Edit             bool     `json:"edit"`           // load into the editor without applying (aether://...&edit=true)
	OmarchyThemeName string   `json:"omarchy_theme_name,omitempty"`
	// Plan says what a confirmed import writes, ignores and leaves out.
	Plan *theme.OutputPlan `json:"plan,omitempty"`
}

// loadPendingImport reads the staged file, stores it in memory, and emits
// "external-import-requested" to the frontend. Safe to call from startup
// and from the IPC handler — repeated calls just refresh the in-memory
// snapshot and re-emit. Browser imports always reach this confirmation path.
func (a *App) loadPendingImport() {
	imp, err := pending.Read()
	if err != nil {
		log.Printf("pending-import: %v", err)
		return
	}
	if imp == nil {
		return
	}

	a.pending.mu.Lock()
	a.pending.curr = imp
	a.pending.mu.Unlock()

	if a.ctx != nil {
		preview := a.buildPreview(imp)
		events.Emit("external-import-requested", preview)
	}
}

// buildPreview reads the staged assets enough to populate the dialog.
// For external_theme + colors it parses the file so swatches can be shown.
// Errors degrade gracefully (preview shows what it can).
func (a *App) buildPreview(imp *pending.Import) ExternalImportPreview {
	preview := ExternalImportPreview{
		SourceURL:        imp.SourceURL,
		HasExternalTheme: imp.ExternalTheme != "",
		HasColors:        imp.ColorsToml != "",
		HasWallpaper:     imp.Wallpaper != "",
		Wallpaper:        imp.Wallpaper,
		Mode:             imp.Mode,
		Edit:             imp.Edit,
		OmarchyThemeName: imp.OmarchyThemeName,
	}

	if imp.ExternalTheme != "" {
		if bp, err := blueprint.ImportJSON(imp.ExternalTheme); err == nil {
			bp.ShowMode(imp.Mode)
			preview.ThemeName = bp.Name
			preview.Palette = clonePalette(bp.Palette.Colors)
		} else {
			log.Printf("pending-import: parse external_theme: %v", err)
		}
	} else if imp.ColorsToml != "" {
		if bp, err := blueprint.ImportColorsTomlMode(imp.ColorsToml, imp.Mode); err == nil {
			preview.ThemeName = bp.Name
			preview.Palette = clonePalette(bp.Palette.Colors)
		} else {
			log.Printf("pending-import: parse colors.toml: %v", err)
		}
	}

	// Nothing is written without the notices on screen (C12).
	if !imp.Edit {
		state := a.state.Clone()
		if _, err := a.applyImport(&state, imp); err == nil {
			name := "aether"
			if imp.OmarchyThemeName != "" {
				name = imp.OmarchyThemeName
			}
			if plan, err := theme.PlanThemeOutput(&state, cli.ApplySettings(state.Source), name, false); err == nil {
				preview.Plan = &plan
			} else {
				log.Printf("pending-import: plan: %v", err)
			}
		}
	}

	return preview
}

// GetPendingExternalImport returns the active preview for the dialog. nil
// (zero value) when nothing is pending — the frontend mounts the dialog on
// the event, then pulls this for the actual payload.
func (a *App) GetPendingExternalImport() *ExternalImportPreview {
	a.pending.mu.Lock()
	imp := a.pending.curr
	a.pending.mu.Unlock()
	if imp == nil {
		return nil
	}
	preview := a.buildPreview(imp)
	return &preview
}

// stageImportIntoState consumes the pending import and writes its assets into
// the app state. It pushes an undo snapshot and clears the handoff file, but
// does NOT apply the theme to disk or emit to the frontend; callers decide
// whether to apply (ConfirmExternalImport) or just load it for editing
// (OpenExternalImportInEditor).
func (a *App) stageImportIntoState(expectedSourceURL string) (*pending.Import, ThemeNotices, error) {
	a.pending.mu.Lock()
	imp := a.pending.curr
	if imp == nil || imp.SourceURL != expectedSourceURL {
		a.pending.mu.Unlock()
		return nil, ThemeNotices{}, fmt.Errorf("pending import changed; review the latest request")
	}
	a.pending.curr = nil
	a.pending.mu.Unlock()

	defer pending.Clear()

	a.history.Push(*a.state)

	notices, err := a.applyImport(a.state, imp)
	if err != nil {
		return nil, ThemeNotices{}, err
	}
	return imp, notices, nil
}

// applyImport puts an import into state: the colors.toml (or external_theme
// JSON) becomes the palette without re-extraction, the wallpaper is set as the
// background, and light/dark mode is resolved. The preview of the confirmation
// dialog runs it on a copy, so both agree.
func (a *App) applyImport(state *theme.ThemeState, imp *pending.Import) (ThemeNotices, error) {
	var notices ThemeNotices
	var bp *blueprint.Blueprint
	var err error
	switch {
	case imp.ExternalTheme != "":
		bp, err = blueprint.ImportJSON(imp.ExternalTheme)
	case imp.ColorsToml != "":
		bp, err = blueprint.ImportColorsTomlMode(imp.ColorsToml, imp.Mode)
	}
	if err != nil {
		return notices, fmt.Errorf("parse import: %w", err)
	}
	replaces := imp.ExternalTheme != ""
	if bp != nil {
		notices.FromThemeToml = bp.FromThemeToml
		notices.LookLeftOut, notices.SourceDamaged = bp.LookLeftOut, bp.SourceDamaged
	}
	if replaces && bp != nil {
		// A remote theme brings no file of this computer along.
		bp.DropLocalFiles()
		bp.ShowMode(imp.Mode)
	}
	if bp == nil && imp.OmarchyThemeName != "" {
		if current, loadErr := blueprint.ImportCurrentColorsToml(); loadErr == nil {
			bp = current
		} else {
			return notices, fmt.Errorf("load current palette for wallpaper-only install: %w", loadErr)
		}
	}

	// A color import keeps the open theme. The mode of the colors picks the
	// palette it changes.
	if !replaces && bp != nil {
		mode := imp.Mode
		if mode == "" {
			mode = bp.Palette.Mode
		}
		if other := state.OtherMode; other != nil && mode != "" &&
			state.LightMode != (mode == "light") && other.LightMode == (mode == "light") {
			a.showOtherPalette(state)
		}
	}

	if bp != nil {
		// Merge extended colors before SetPalette so buildColorRoles uses the
		// imported accent/cursor/selection instead of re-deriving them.
		state.ExtendedColors = make(map[string]string, len(bp.Palette.ExtendedColors))
		for k, v := range bp.Palette.ExtendedColors {
			state.ExtendedColors[k] = v
		}
		state.NativeColors = make(map[string]string, len(bp.Palette.NativeColors))
		for k, v := range bp.Palette.NativeColors {
			state.NativeColors[k] = v
		}

		var palette [16]string
		for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
			palette[i] = bp.Palette.Colors[i]
		}
		state.SetPalette(palette)
		state.WallpaperBlur = bp.Palette.WallpaperBlur
		if replaces {
			state.Source, state.OtherMode, state.Look = bp.Source, bp.OtherMode, bp.Look
			if bp.OtherMode != nil {
				state.LightMode = bp.Palette.LightMode
			}
		}
	}

	if imp.Wallpaper != "" {
		if _, statErr := os.Stat(imp.Wallpaper); statErr == nil {
			state.WallpaperPath = imp.Wallpaper
		}
	}

	// Light/dark precedence: explicit URL mode= wins. Otherwise use the
	// colors.toml's own `mode = "..."` (parsed into bp.Palette.Mode, handles
	// both light and dark explicitly). Otherwise an external_theme JSON may
	// have set LightMode=true. Otherwise leave the current setting alone. With
	// two palettes the mode is already the one on screen.
	if state.OtherMode != nil {
		return notices, nil
	}
	switch imp.Mode {
	case "light":
		state.LightMode = true
	case "dark":
		state.LightMode = false
	default:
		applied := false
		if bp != nil {
			switch bp.Palette.Mode {
			case "light":
				state.LightMode = true
				applied = true
			case "dark":
				state.LightMode = false
				applied = true
			}
		}
		if !applied && bp != nil && bp.Palette.LightMode {
			state.LightMode = true
		}
	}

	return notices, nil
}

// ConfirmExternalImport stages the pending assets, then applies them or installs
// the requested named Omarchy theme. Used by the confirmation dialog.
func (a *App) ConfirmExternalImport(expectedSourceURL string) (*theme.ApplyResult, error) {
	imp, notices, err := a.stageImportIntoState(expectedSourceURL)
	if err != nil {
		return nil, err
	}

	if imp.OmarchyThemeName != "" {
		result, err := a.writer.InstallOmarchyTheme(a.state, cli.ApplySettings(a.state.Source), imp.OmarchyThemeName)
		if err != nil {
			return nil, fmt.Errorf("install Omarchy theme: %w", err)
		}
		a.emitThemeReplaced(notices)
		return result, nil
	}

	result, err := a.writer.ApplyTheme(a.state, cli.ApplySettings(a.state.Source))
	if err != nil {
		return nil, fmt.Errorf("apply: %w", err)
	}
	if !result.Success {
		return nil, fmt.Errorf("apply returned failure")
	}
	a.emitThemeReplaced(notices)
	return result, nil
}

// OpenExternalImportInEditor loads the staged assets into the editor without
// applying them: the palette, extended colors, wallpaper, and light/dark mode
// become the current editing state and are pushed to the frontend, but nothing
// is written to disk. Backs the aether://...&edit=true flow so a user can tweak
// an imported theme and apply it manually when ready.
func (a *App) OpenExternalImportInEditor(expectedSourceURL string) error {
	_, notices, err := a.stageImportIntoState(expectedSourceURL)
	if err != nil {
		return err
	}
	a.emitThemeReplaced(notices)
	return nil
}

// CancelExternalImport drops the staged import without touching theme state.
func (a *App) CancelExternalImport(expectedSourceURL string) {
	a.pending.mu.Lock()
	if a.pending.curr == nil || a.pending.curr.SourceURL != expectedSourceURL {
		a.pending.mu.Unlock()
		return
	}
	a.pending.curr = nil
	a.pending.mu.Unlock()
	_ = pending.Clear()
}

func clonePalette(colors []string) []string {
	out := make([]string, len(colors))
	copy(out, colors)
	return out
}
