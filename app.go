package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/theme"
	"aether/ipc"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	editor       *editorState
	themeWatcher *theme.ThemeWatcher
	ipcServer    *ipc.Server
	initialTheme string
	support      omarchy.Support
}

func NewApp() *App {
	return newBlockedApp(omarchy.Support{State: omarchy.SupportSupported})
}

func newBlockedApp(support omarchy.Support) *App {
	return &App{
		editor:       newEditorState(),
		themeWatcher: theme.NewThemeWatcher(),
		support:      support,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if !a.support.Supported() {
		return
	}
	_ = platform.EnsureAllDirs()
	a.themeWatcher.Start(ctx)

	target := a.initialTheme
	if target == "" {
		target = omarchy.GetCurrentThemeName()
	}
	if target != "" {
		if loaded, err := omarchy.LoadEditorTheme(target); err == nil {
			a.editor.loadTheme(loaded)
		} else {
			log.Printf("initial theme %q: %v", target, err)
		}
	}

	srv, err := ipc.NewServer(ipc.DefaultSocketPath(), a)
	if err != nil {
		log.Printf("ipc: %v", err)
	} else {
		a.ipcServer = srv
	}
}

func (a *App) CloseIPC() {
	if a.ipcServer != nil {
		_ = a.ipcServer.Close()
	}
}

func (a *App) GetSupportStatus() omarchy.Support {
	return a.support
}

func (a *App) GetThemeColors() map[string]string {
	return a.themeWatcher.CurrentColors()
}

func (a *App) GetEditorState() EditorSnapshot {
	return a.editor.snapshot()
}

type SyncEditorRequest struct {
	Mode            string                       `json:"mode"`
	BaseColors      map[string]string            `json:"baseColors"`
	Colors          map[string]string            `json:"colors"`
	NativeColors    map[string]string            `json:"nativeColors"`
	Shifts          map[string]color.GroupShift  `json:"shifts"`
	LockedKeys      map[string]bool              `json:"lockedKeys"`
	ActiveWallpaper string                       `json:"activeWallpaper"`
	Variants        []Variant                    `json:"variants"`
	ActiveVariant   string                       `json:"activeVariant"`
	AppOverrides    map[string]map[string]string `json:"appOverrides"`
}

func (a *App) SyncEditorState(req SyncEditorRequest) EditorSnapshot {
	a.editor.mu.Lock()
	defer a.editor.mu.Unlock()

	if req.Mode == "light" || req.Mode == "dark" {
		a.editor.mode = req.Mode
	}
	if len(req.BaseColors) > 0 {
		a.editor.baseColors = cloneStringMap(req.BaseColors)
	}
	if req.Shifts != nil {
		next := make(map[string]color.GroupShift, len(req.Shifts))
		for k, v := range req.Shifts {
			if !v.IsZero() {
				next[k] = v
			}
		}
		a.editor.shifts = next
	}
	if req.LockedKeys != nil {
		next := make(map[string]bool, len(req.LockedKeys))
		for k, v := range req.LockedKeys {
			if v {
				next[k] = true
			}
		}
		a.editor.lockedKeys = next
	}
	if len(req.Colors) > 0 {
		a.editor.colors = cloneStringMap(req.Colors)
	} else {
		a.editor.recomputeLocked()
	}
	if req.NativeColors != nil {
		a.editor.nativeColors = cloneStringMap(req.NativeColors)
	}
	if req.ActiveWallpaper != "" {
		a.editor.activeWallpaper = req.ActiveWallpaper
	}
	if req.Variants != nil {
		variants := make([]Variant, len(req.Variants))
		for i, v := range req.Variants {
			variants[i] = Variant{
				Name:        v.Name,
				Description: v.Description,
				Mode:        v.Mode,
				Colors:      cloneStringMap(v.Colors),
			}
		}
		a.editor.variants = variants
	}
	a.editor.activeVariant = req.ActiveVariant
	if req.AppOverrides != nil {
		if clean, err := omarchy.CleanAppOverrides(req.AppOverrides); err == nil {
			a.editor.appOverrides = clean
		}
	}
	return a.editor.snapshotLocked()
}

func (a *App) ListThemes() ([]omarchy.ThemeSummary, error) {
	return omarchy.ListThemeSummaries()
}

func (a *App) OpenTheme(nameOrPath string) (EditorSnapshot, error) {
	loaded, err := omarchy.LoadEditorTheme(nameOrPath)
	if err != nil {
		return EditorSnapshot{}, err
	}
	snap := a.editor.loadTheme(loaded)
	return snap, nil
}

func (a *App) OpenThemeDialog() (EditorSnapshot, error) {
	dir, err := a.openDirectoryDialog(wailsrt.OpenDialogOptions{
		Title: "Open Omarchy Theme Folder",
	})
	if err != nil {
		return EditorSnapshot{}, err
	}
	if dir == "" {
		return a.editor.snapshot(), nil
	}
	return a.OpenTheme(dir)
}

func (a *App) ShiftColors(base map[string]string, shifts map[string]color.GroupShift, locked map[string]bool) map[string]string {
	return color.ApplyGroupShifts(base, shifts, locked)
}

func (a *App) AuditColors(colors map[string]string, opts color.AuditOptions) color.AuditReport {
	return color.AuditPalette(colors, opts)
}

type FixContrastResult struct {
	Colors  map[string]string `json:"colors"`
	Changed []string          `json:"changed"`
	Audit   color.AuditReport `json:"audit"`
}

func (a *App) FixContrastColors(colors map[string]string, locked map[string]bool, opts color.AuditOptions) FixContrastResult {
	fixed, changed := color.FixContrast(colors, locked, opts)
	return FixContrastResult{
		Colors:  fixed,
		Changed: changed,
		Audit:   color.AuditPalette(fixed, opts),
	}
}

type SaveThemeRequest struct {
	Path          string                       `json:"path,omitempty"`
	Mode          string                       `json:"mode,omitempty"`
	Colors        map[string]string            `json:"colors,omitempty"`
	NativeColors  map[string]string            `json:"nativeColors,omitempty"`
	ArchiveBackup bool                         `json:"archiveBackup,omitempty"`
	AppOverrides  map[string]map[string]string `json:"appOverrides,omitempty"`
	Apply         bool                         `json:"apply,omitempty"`
}

type SaveThemeResult struct {
	SavedPath  string         `json:"savedPath"`
	BackupPath string         `json:"backupPath,omitempty"`
	Applied    bool           `json:"applied"`
	State      EditorSnapshot `json:"state"`
}

func (a *App) SaveTheme(req SaveThemeRequest) (SaveThemeResult, error) {
	snap := a.editor.snapshot()
	colorsPath := strings.TrimSpace(req.Path)
	if colorsPath == "" {
		colorsPath = snap.ColorsPath
	} else {
		if info, err := os.Stat(colorsPath); err == nil && info.IsDir() {
			colorsPath = filepath.Join(colorsPath, "colors.toml")
		}
	}
	if colorsPath == "" {
		return SaveThemeResult{}, fmt.Errorf("no theme is open; pass a colors.toml path or open a theme first")
	}

	mode := req.Mode
	if mode == "" {
		mode = snap.Mode
	}
	colors := req.Colors
	if len(colors) == 0 {
		colors = snap.Colors
	}
	native := req.NativeColors
	if native == nil {
		native = snap.NativeColors
	}

	a.editor.mu.RLock()
	diskColors := cloneStringMap(a.editor.diskColors)
	a.editor.mu.RUnlock()

	include := make(map[string]bool, len(snap.ExplicitKeys))
	for _, k := range snap.ExplicitKeys {
		include[k] = true
	}
	for k, v := range colors {
		if strings.ToLower(strings.TrimSpace(v)) != strings.ToLower(strings.TrimSpace(diskColors[k])) {
			include[k] = true
		}
	}

	overrides := req.AppOverrides
	if overrides == nil {
		a.editor.mu.RLock()
		overrides = cloneOverrides(a.editor.appOverrides)
		a.editor.mu.RUnlock()
	}
	overrides, err := omarchy.CleanAppOverrides(overrides)
	if err != nil {
		return SaveThemeResult{}, err
	}
	themeDir := filepath.Dir(colorsPath)
	for app := range overrides {
		for _, hand := range omarchy.HandWrittenApps(themeDir) {
			if app == hand {
				return SaveThemeResult{}, fmt.Errorf("%s ships a hand-written %s file; remove its overrides or the file first", filepath.Base(themeDir), app)
			}
		}
	}

	backupPath, err := omarchy.SaveColorsToml(colorsPath, mode, colors, native, include, req.ArchiveBackup)
	if err != nil {
		return SaveThemeResult{}, err
	}
	if err := omarchy.SaveAppOverrides(themeDir, mode, colors, native, overrides); err != nil {
		return SaveThemeResult{SavedPath: colorsPath, BackupPath: backupPath}, err
	}

	a.editor.mu.Lock()
	a.editor.mode = mode
	a.editor.baseColors = cloneStringMap(colors)
	a.editor.colors = cloneStringMap(colors)
	a.editor.shifts = map[string]color.GroupShift{}
	a.editor.nativeColors = cloneStringMap(native)
	a.editor.colorsPath = colorsPath
	a.editor.appOverrides = cloneOverrides(overrides)
	a.editor.diskOverrides = cloneOverrides(overrides)
	a.editor.handWrittenApps = omarchy.HandWrittenApps(themeDir)
	a.editor.mu.Unlock()
	updated := a.editor.markSaved()

	applied := false
	if req.Apply {
		if updated.IsOmarchyTheme && updated.ThemeName != "" {
			if err := omarchy.ApplyThemeSkipBackground(updated.ThemeName); err != nil {
				return SaveThemeResult{SavedPath: colorsPath, BackupPath: backupPath, State: updated}, err
			}
			applied = true
		} else {
			if err := omarchy.ApplyLivePreview(mode, colors, native); err != nil {
				return SaveThemeResult{SavedPath: colorsPath, BackupPath: backupPath, State: updated}, err
			}
			applied = true
		}
	}

	return SaveThemeResult{
		SavedPath:  colorsPath,
		BackupPath: backupPath,
		Applied:    applied,
		State:      updated,
	}, nil
}

// ListOverrideApps returns the apps that take per-theme color overrides.
func (a *App) ListOverrideApps() []omarchy.OverrideApp {
	return omarchy.ListOverrideApps()
}

func (a *App) ApplyPreview(mode string, colors map[string]string, nativeColors map[string]string) error {
	if len(colors) == 0 {
		snap := a.editor.snapshot()
		colors = snap.Colors
		mode = snap.Mode
		nativeColors = snap.NativeColors
	}
	return omarchy.ApplyLivePreview(mode, colors, nativeColors)
}

func (a *App) RevertPreview() error {
	return omarchy.RevertTheme()
}

func (a *App) PickWallpaperDialog() (string, error) {
	return a.openFileDialog(wailsrt.OpenDialogOptions{
		Title: "Select Preview Wallpaper",
		Filters: []wailsrt.FileFilter{
			{DisplayName: "Images", Pattern: "*.jpg;*.jpeg;*.png;*.gif;*.webp;*.bmp"},
		},
	})
}

func (a *App) ReadImageAsDataURL(path string) (string, error) {
	if !theme.IsImageFile(path) {
		return "", fmt.Errorf("unsupported image file: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	mime := "image/jpeg"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		mime = "image/png"
	case ".gif":
		mime = "image/gif"
	case ".webp":
		mime = "image/webp"
	case ".bmp":
		mime = "image/bmp"
	}
	return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)), nil
}

func (a *App) emitEditorState(snap EditorSnapshot) {
	if a.ctx == nil {
		return
	}
	wailsrt.EventsEmit(a.ctx, "editor-state-changed", snap)
}

func okJSON(v interface{}) ipc.Response {
	data, err := json.Marshal(v)
	if err != nil {
		return ipc.Response{OK: false, Error: err.Error()}
	}
	return ipc.Response{OK: true, Data: data}
}

func (a *App) HandleIPC(req ipc.Request) ipc.Response {
	switch strings.ToLower(strings.TrimSpace(req.Cmd)) {
	case "get_state", "status":
		return okJSON(a.editor.snapshot())

	case "list_themes":
		themes, err := a.ListThemes()
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return okJSON(themes)

	case "open_theme":
		var p struct {
			Theme string `json:"theme"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap, err := a.OpenTheme(p.Theme)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "set_colors":
		var p struct {
			Colors       map[string]string `json:"colors"`
			Mode         string            `json:"mode"`
			NativeColors map[string]string `json:"native_colors"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap, err := a.editor.setColors(p.Colors, p.Mode, p.NativeColors)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "shift_colors":
		var p struct {
			Group           string   `json:"group"`
			Keys            []string `json:"keys"`
			Lightness       float64  `json:"lightness"`
			ChromaScale     float64  `json:"chroma_scale"`
			ChromaShift     float64  `json:"chroma_shift"`
			ShiftA          float64  `json:"shift_a"`
			ShiftB          float64  `json:"shift_b"`
			HueShift        float64  `json:"hue_shift"`
			TowardHex       string   `json:"toward_hex"`
			TowardAmount    float64  `json:"toward_amount"`
			SurfaceSpread   float64  `json:"surface_spread"`
			Bake            bool     `json:"bake"`
			EnforceContrast bool     `json:"enforce_contrast"`
			MinFgContrast   float64  `json:"min_fg_contrast"`
			MinAnsiContrast float64  `json:"min_ansi_contrast"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		shift := color.GroupShift{
			Lightness:     p.Lightness,
			ChromaScale:   p.ChromaScale,
			ChromaShift:   p.ChromaShift,
			ShiftA:        p.ShiftA,
			ShiftB:        p.ShiftB,
			HueShift:      p.HueShift,
			TowardHex:     p.TowardHex,
			TowardAmount:  p.TowardAmount,
			SurfaceSpread: p.SurfaceSpread,
		}
		opts := color.AuditOptions{
			MinFgContrast:   p.MinFgContrast,
			MinAnsiContrast: p.MinAnsiContrast,
		}
		snap, err := a.editor.shift(p.Group, p.Keys, shift, p.Bake, p.EnforceContrast, opts)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "reset_shifts":
		var p struct {
			Group          string `json:"group"`
			ReloadFromDisk bool   `json:"reload_from_disk"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
		}
		if p.ReloadFromDisk {
			cur := a.editor.snapshot()
			target := cur.ColorsPath
			if target == "" {
				target = cur.ThemeName
			}
			if target == "" {
				return ipc.Response{OK: false, Error: "no open theme to reload"}
			}
			snap, err := a.OpenTheme(target)
			if err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
			a.emitEditorState(snap)
			return okJSON(snap)
		}
		snap := a.editor.resetShifts(p.Group)
		a.emitEditorState(snap)
		return okJSON(snap)

	case "push_variants":
		var p struct {
			Variants []Variant `json:"variants"`
			Select   string    `json:"select"`
			Replace  bool      `json:"replace"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap, err := a.editor.pushVariants(p.Variants, p.Select, p.Replace)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "select_variant":
		var p struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap, err := a.editor.selectVariant(p.Name)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "set_locked":
		var p struct {
			Locks map[string]bool `json:"locks"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap := a.editor.setLocked(p.Locks)
		a.emitEditorState(snap)
		return okJSON(snap)

	case "set_wallpaper":
		var p struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap := a.editor.setWallpaper(p.Path)
		a.emitEditorState(snap)
		return okJSON(snap)

	case "set_app_overrides":
		var p struct {
			App    string            `json:"app"`
			Colors map[string]string `json:"colors"`
			Clear  bool              `json:"clear"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		snap, err := a.editor.setAppOverrides(p.App, p.Colors, p.Clear)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "extract_from_wallpaper":
		var p struct {
			Path  string `json:"path"`
			Mode  string `json:"mode"`
			Light *bool  `json:"light"`
			Name  string `json:"name"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
		}
		cur := a.editor.snapshot()
		if p.Path == "" {
			p.Path = cur.ActiveWallpaper
		}
		if p.Path == "" {
			return ipc.Response{OK: false, Error: "no wallpaper: pass path or set one with set_wallpaper"}
		}
		if p.Mode == "" {
			p.Mode = "normal"
		}
		light := cur.Mode == "light"
		if p.Light != nil {
			light = *p.Light
		}
		colors, err := a.ExtractPalette(p.Path, p.Mode, light)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		if p.Name == "" {
			p.Name = "Wall · " + p.Mode
		}
		mode := "dark"
		if light {
			mode = "light"
		}
		snap, err := a.editor.pushVariants([]Variant{{Name: p.Name, Description: "Extracted from " + filepath.Base(p.Path), Mode: mode, Colors: colors}}, p.Name, false)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(snap)
		return okJSON(snap)

	case "audit_palette":
		var p struct {
			MinDE           float64 `json:"min_de"`
			MinFgContrast   float64 `json:"min_fg_contrast"`
			MinAnsiContrast float64 `json:"min_ansi_contrast"`
			Fix             bool    `json:"fix"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
		}
		opts := color.AuditOptions{
			MinDE:           p.MinDE,
			MinFgContrast:   p.MinFgContrast,
			MinAnsiContrast: p.MinAnsiContrast,
		}
		if p.Fix {
			snap, changed := a.editor.fixContrast(opts)
			a.emitEditorState(snap)
			return okJSON(map[string]interface{}{
				"changed": changed,
				"audit":   color.AuditPalette(snap.Colors, opts),
				"colors":  snap.Colors,
			})
		}
		snap := a.editor.snapshot()
		return okJSON(color.AuditPalette(snap.Colors, opts))

	case "save_theme":
		var p struct {
			Path          string `json:"path"`
			ArchiveBackup bool   `json:"archive_backup"`
			Apply         bool   `json:"apply"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
		}
		res, err := a.SaveTheme(SaveThemeRequest{
			Path:          p.Path,
			ArchiveBackup: p.ArchiveBackup,
			Apply:         p.Apply,
		})
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorState(res.State)
		return okJSON(res)

	case "apply_preview":
		var p struct {
			Revert bool `json:"revert"`
		}
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
		}
		if p.Revert {
			if err := a.RevertPreview(); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
			return okJSON(map[string]interface{}{"reverted": true})
		}
		if err := a.ApplyPreview("", nil, nil); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return okJSON(map[string]interface{}{"applied": true})

	default:
		return ipc.Response{OK: false, Error: fmt.Sprintf("unknown command: %s", req.Cmd)}
	}
}
