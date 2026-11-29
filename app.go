package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"aether/internal/base16"
	"aether/internal/batch"
	"aether/internal/blueprint"
	"aether/internal/color"
	"aether/internal/extraction"
	"aether/internal/favexport"
	"aether/internal/favorites"
	"aether/internal/githubsource"
	"aether/internal/icontheme"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
	"aether/internal/theme"
	"aether/internal/update"
	"aether/internal/wallhaven"
	"aether/internal/wallpaper"
	"aether/ipc"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the main Wails application struct.
// All exported methods are automatically bound as frontend API.
type App struct {
	ctx          context.Context
	state        *theme.ThemeState
	history      *theme.HistoryManager
	writer       *theme.Writer
	blueprints   *blueprint.Service
	favorites    *favorites.Service
	favExport    *favexport.Exporter
	wallhaven    *wallhaven.Client
	githubSource *githubsource.Client
	batch        *batch.Processor
	iconThemes   *icontheme.Catalog
	themeWatcher *theme.ThemeWatcher
	ipcServer    *ipc.Server
	pending      pendingImportState
	focusTab     string
	support      omarchy.Support
}

// IsMacOS returns true when running on macOS.
func (a *App) IsMacOS() bool { return runtime.GOOS == "darwin" }

// GetSupportStatus returns the result of the Omarchy version check that the
// process made at start. The frontend shows the blocking message from it.
func (a *App) GetSupportStatus() omarchy.Support { return a.support }

// GetFocusTab returns the tab to focus on startup (empty = default editor).
func (a *App) GetFocusTab() string { return a.focusTab }

// GetThemeColors returns the current parsed colors.toml map. Frontend
// pulls this on mount; the event-emit race means push alone isn't safe.
func (a *App) GetThemeColors() map[string]string {
	return a.themeWatcher.CurrentColors()
}

// GetInitialState returns the current theme state snapshot. Frontend
// pulls this on mount so stores pick up backend-seeded defaults.
func (a *App) GetInitialState() theme.StateSnapshot {
	return a.state.Snapshot()
}

// GetReleaseStatus checks whether currentVersion has a newer GitHub release.
func (a *App) GetReleaseStatus(currentVersion string) (map[string]interface{}, error) {
	release, err := update.Check(context.Background(), currentVersion)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"currentVersion":  release.CurrentVersion,
		"latestVersion":   release.LatestVersion,
		"releaseURL":      release.ReleaseURL,
		"updateAvailable": release.UpdateAvailable,
		"updateCommand":   release.UpdateCommand,
	}, nil
}

// StartUpgrade opens a terminal running this executable's upgrade command.
func (a *App) StartUpgrade() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	return update.OpenUpgradeTerminal(executable)
}

// NewApp creates a new App instance.
func NewApp() *App {
	a := newBlockedApp(omarchy.Support{State: omarchy.SupportSupported})
	a.blueprints = blueprint.NewService()
	return a
}

// newBlockedApp builds the App for a window that shows the blocking message.
// It sets no blueprint service, because blueprint.NewService creates a folder.
// The blocked window calls no bound method.
func newBlockedApp(support omarchy.Support) *App {
	wh := wallhaven.NewClient()
	return &App{
		state:        newSeededState(),
		history:      theme.NewHistoryManager(),
		writer:       theme.NewWriter(EmbeddedTemplates, "templates"),
		favorites:    favorites.NewService(),
		favExport:    favexport.New(wh),
		wallhaven:    wh,
		githubSource: githubsource.NewClient(),
		batch:        batch.NewProcessor(),
		iconThemes:   icontheme.NewCatalog(),
		themeWatcher: theme.NewThemeWatcher(),
		support:      support,
	}
}

// ListInstalledIconThemes returns the cached installed desktop icon themes.
func (a *App) ListInstalledIconThemes() ([]icontheme.ThemeSummary, error) {
	return a.iconThemes.List(context.Background())
}

// RefreshInstalledIconThemes rescans approved icon roots.
func (a *App) RefreshInstalledIconThemes() ([]icontheme.ThemeSummary, error) {
	return a.iconThemes.Refresh(context.Background())
}

// GetIconThemePreview returns safe backend-rasterized samples for a theme ID.
func (a *App) GetIconThemePreview(themeID string) (icontheme.ThemePreview, error) {
	return a.iconThemes.Preview(context.Background(), themeID)
}

// newSeededState builds a ThemeState with the unmodified DefaultPalette
// and no wallpaper, so first launch (and ResetState) lands on the empty
// editor that walks new users through extracting and applying a theme.
func newSeededState() *theme.ThemeState {
	return theme.NewThemeState()
}

// startup is called by Wails when the application starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// A blocked system gets the message window and nothing else. No folder,
	// handler, watcher or socket starts.
	if !a.support.Supported() {
		return
	}
	_ = platform.EnsureAllDirs()
	if err := theme.RetireLegacyGTKStylesheets(); err != nil {
		log.Printf("retire legacy GTK stylesheets: %v", err)
	}
	if err := installDefaultWallpapers(); err != nil {
		log.Printf("install default wallpapers: %v", err)
	}
	if err := platform.EnsureURLHandler(ctx); err != nil {
		log.Printf("register aether:// handler: %v", err)
	}
	a.themeWatcher.Start(ctx)

	// Start IPC server for remote control
	srv, err := ipc.NewServer(ipc.DefaultSocketPath(), a)
	if err != nil {
		log.Printf("ipc: %v", err)
	} else {
		a.ipcServer = srv
	}

	// Pick up a one-click import that was staged before the GUI started
	// (e.g. browser clicked aether:// while Aether was closed).
	a.loadPendingImport()
}

// CloseIPC shuts down the IPC server. Called on app exit.
func (a *App) CloseIPC() {
	if a.ipcServer != nil {
		a.ipcServer.Close()
	}
}

// ---------------------------------------------------------------------------
// Color Extraction
// ---------------------------------------------------------------------------

// ExtractColors extracts a 16-color ANSI palette from an image.
func (a *App) ExtractColors(path string, lightMode bool, mode string) ([16]string, error) {
	if !theme.IsImageFile(path) {
		return [16]string{}, fmt.Errorf("unsupported image file: %s", path)
	}
	palette, err := extraction.ExtractColors(path, lightMode, mode)
	if err != nil {
		return palette, err
	}
	a.state.SetPalette(palette)
	a.state.NativeColors = map[string]string{}
	if a.state.WallpaperPath != path {
		a.state.WallpaperBlur = false
	}
	a.state.WallpaperPath = path
	a.state.LightMode = lightMode
	a.state.ExtractionMode = mode
	return palette, nil
}

// PreviewExtractColors returns a palette for the given mode without mutating
// app state. Used by the UI to render thumbnail strips for each extraction
// mode. extraction.ExtractColors is content-hashed and cached, so repeated
// calls for the same (path, lightMode, mode) tuple are cheap.
func (a *App) PreviewExtractColors(path string, lightMode bool, mode string) ([16]string, error) {
	if !theme.IsImageFile(path) {
		return [16]string{}, fmt.Errorf("unsupported image file: %s", path)
	}
	return extraction.ExtractColors(path, lightMode, mode)
}

// GetDominantColors returns up to 6 dominant colors of an image with their share
// of the sampled pixels. The source is a local image path or a base64 image data
// URL. It writes no file, keeps no cache and changes no app state.
func (a *App) GetDominantColors(source string) ([]extraction.WeightedColor, error) {
	var img image.Image
	if strings.HasPrefix(source, "data:") {
		data, err := wallpaper.DecodeDataURL(source, wallpaper.MaxDataURLBytes)
		if err != nil {
			return nil, err
		}
		img, err = wallpaper.DecodeImage(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("failed to decode image: %w", err)
		}
	} else {
		if !theme.IsImageFile(source) {
			return nil, fmt.Errorf("unsupported image file: %s", source)
		}
		f, err := os.Open(source)
		if err != nil {
			return nil, fmt.Errorf("failed to open image: %w", err)
		}
		defer f.Close()
		img, err = wallpaper.DecodeImage(f)
		if err != nil {
			return nil, fmt.Errorf("failed to decode image: %w", err)
		}
	}
	return extraction.DominantColorWeights(extraction.SamplePixels(img), 6)
}

// PreviewExtractColorsFromData returns a palette for an image data URL. It
// writes no file, keeps no cache and changes no app state.
func (a *App) PreviewExtractColorsFromData(dataURL string, lightMode bool, mode string) ([16]string, error) {
	data, err := wallpaper.DecodeDataURL(dataURL, wallpaper.MaxDataURLBytes)
	if err != nil {
		return [16]string{}, err
	}
	img, err := wallpaper.DecodeImage(bytes.NewReader(data))
	if err != nil {
		return [16]string{}, fmt.Errorf("failed to decode image: %w", err)
	}
	return extraction.PaletteFromPixels(extraction.SamplePixels(img), lightMode, mode)
}

// ExtractFromImagesResult is the Wails-friendly return value for ExtractColorsFromImages.
type ExtractFromImagesResult struct {
	Palette [16]string `json:"palette"`
	Skipped int        `json:"skipped"`
}

// ExtractColorsFromImages extracts a blended 16-color palette by sampling pixels
// from multiple images (typically the main wallpaper plus additional images).
// Unreadable or unsupported files are skipped and counted in the result.
func (a *App) ExtractColorsFromImages(paths []string, lightMode bool, mode string) (ExtractFromImagesResult, error) {
	palette, skipped, err := extraction.ExtractColorsFromImages(paths, lightMode, mode)
	if err != nil {
		return ExtractFromImagesResult{}, err
	}
	a.state.SetPalette(palette)
	a.state.NativeColors = map[string]string{}
	a.state.LightMode = lightMode
	a.state.ExtractionMode = mode
	return ExtractFromImagesResult{
		Palette: palette,
		Skipped: skipped,
	}, nil
}

// AdjustPaletteColors applies the adjustment pipeline to all palette colors.
// Uses []string (slice) instead of [16]string for Wails JSON compatibility.
func (a *App) AdjustPaletteColors(palette []string, adj color.Adjustments) []string {
	result := make([]string, len(palette))
	for i, hex := range palette {
		if hex != "" {
			result[i] = color.AdjustColor(hex, adj)
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// Theme State
// ---------------------------------------------------------------------------

// SetExtractionMode sets the palette extraction mode.
func (a *App) SetExtractionMode(mode string) {
	a.state.ExtractionMode = mode
}

// SyncStateRequest mirrors the frontend editor state into Go so IPC readers
// (`aether status`, etc.) reflect live edits without requiring Apply.
type SyncStateRequest struct {
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	AdditionalImages []string                     `json:"additionalImages"`
	IconTheme        icontheme.Selection          `json:"iconTheme"`
}

// SyncState is called (debounced) by the frontend whenever the editor state
// changes. Uses SetAdjustedPalette so BasePalette from the last extraction
// is preserved as the "pristine" reference.
func (a *App) SyncState(req SyncStateRequest) error {
	iconTheme, err := icontheme.NormalizeSelection(req.IconTheme)
	if err != nil {
		return fmt.Errorf("iconTheme: %w", err)
	}
	if len(req.Palette) >= 16 {
		var p [16]string
		for i := 0; i < 16; i++ {
			p[i] = req.Palette[i]
		}
		a.state.SetAdjustedPalette(p)
	}
	a.state.WallpaperPath = req.WallpaperPath
	a.state.WallpaperBlur = req.WallpaperBlur
	a.state.LightMode = req.LightMode
	if req.ExtendedColors != nil {
		a.state.ExtendedColors = req.ExtendedColors
	}
	if req.NativeColors != nil {
		a.state.NativeColors = req.NativeColors
	}
	if req.AppOverrides != nil {
		a.state.AppOverrides = req.AppOverrides
	}
	if req.AdditionalImages != nil {
		a.state.AdditionalImages = req.AdditionalImages
	}
	a.state.IconTheme = iconTheme
	return nil
}

// ANSI 16-color palette positions. Names follow xterm convention; the role
// defaults below tie e.g. accent=blue and foreground=white as our chosen mapping.
const (
	idxBlack       = 0
	idxRed         = 1
	idxGreen       = 2
	idxYellow      = 3
	idxBlue        = 4
	idxMagenta     = 5
	idxCyan        = 6
	idxWhite       = 7
	idxBrightBlack = 8
)

// buildColorRoles converts a palette slice into a fixed [16]string array plus
// a populated template.ColorRoles, applying any user overrides from
// extendedColors. Centralizes the palette → roles mapping shared by
// ComputeVariables, ApplyTheme, and ExportTheme.
func buildColorRoles(paletteSlice []string, extendedColors map[string]string) ([16]string, template.ColorRoles) {
	var palette [16]string
	for i := 0; i < 16 && i < len(paletteSlice); i++ {
		palette[i] = paletteSlice[i]
	}

	accent := palette[idxBlue]
	cursor := palette[idxWhite]
	selFg := palette[idxBlack]
	selBg := palette[idxWhite]
	if v := extendedColors["accent"]; v != "" {
		accent = v
	}
	if v := extendedColors["cursor"]; v != "" {
		cursor = v
	}
	if v := extendedColors["selection_foreground"]; v != "" {
		selFg = v
	}
	if v := extendedColors["selection_background"]; v != "" {
		selBg = v
	}

	roles := template.ColorRoles{
		Background: palette[idxBlack], Foreground: palette[idxWhite],
		Black: palette[idxBlack], Red: palette[idxRed], Green: palette[idxGreen], Yellow: palette[idxYellow],
		Blue: palette[idxBlue], Magenta: palette[idxMagenta], Cyan: palette[idxCyan], White: palette[idxWhite],
		BrightBlack: palette[idxBrightBlack], BrightRed: palette[idxBrightBlack+1], BrightGreen: palette[idxBrightBlack+2],
		BrightYellow: palette[idxBrightBlack+3], BrightBlue: palette[idxBrightBlack+4], BrightMagenta: palette[idxBrightBlack+5],
		BrightCyan: palette[idxBrightBlack+6], BrightWhite: palette[idxBrightBlack+7],
		Accent: accent, Cursor: cursor,
		SelectionForeground: selFg, SelectionBackground: selBg,
	}
	return palette, roles
}

// ComputeVariables builds the full template variable map from the given
// palette and extended colors. Returns all base + derived color values.
func (a *App) ComputeVariables(paletteSlice []string, extendedColors map[string]string, lightMode bool) map[string]string {
	_, roles := buildColorRoles(paletteSlice, extendedColors)
	return template.BuildVariables(roles, lightMode, extendedColors)
}

// ---------------------------------------------------------------------------
// Theme Application
// ---------------------------------------------------------------------------

// ApplyThemeRequest is the payload from the frontend containing all current state.
type ApplyThemeRequest struct {
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	AdditionalImages []string                     `json:"additionalImages"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	Settings         theme.Settings               `json:"settings"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	IconTheme        icontheme.Selection          `json:"iconTheme"`
}

// ApplyTheme processes all templates and applies the theme to the system.
func (a *App) ApplyTheme(req ApplyThemeRequest) (*theme.ApplyResult, error) {
	palette, roles := buildColorRoles(req.Palette, req.ExtendedColors)

	appOverrides := req.AppOverrides
	if appOverrides == nil {
		appOverrides = make(map[string]map[string]string)
	}

	state := &theme.ThemeState{
		Palette:          palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		ColorRoles:       roles,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AdditionalImages: req.AdditionalImages,
		AppOverrides:     appOverrides,
		IconTheme:        req.IconTheme,
	}

	return a.writer.ApplyTheme(state, req.Settings)
}

// SaveAndApplyThemeRequest is the payload for saving the current state as a
// named theme folder before activating it.
type SaveAndApplyThemeRequest struct {
	Name             string                       `json:"name"`
	UpdateExisting   bool                         `json:"updateExisting"`
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	AdditionalImages []string                     `json:"additionalImages"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	Settings         theme.Settings               `json:"settings"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	IconTheme        icontheme.Selection          `json:"iconTheme"`
}

// SaveAndApplyTheme writes a reusable named theme folder before applying it.
func (a *App) SaveAndApplyTheme(req SaveAndApplyThemeRequest) (*theme.ApplyResult, error) {
	name := req.Name
	if name == "" || name[0] == '-' {
		return nil, fmt.Errorf("theme name must start with a lowercase letter or digit")
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return nil, fmt.Errorf("theme name must use lowercase letters, digits, and hyphens")
		}
	}

	palette, roles := buildColorRoles(req.Palette, req.ExtendedColors)
	state := &theme.ThemeState{
		Palette:          palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		ColorRoles:       roles,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AdditionalImages: req.AdditionalImages,
		AppOverrides:     req.AppOverrides,
		IconTheme:        req.IconTheme,
	}
	if state.AppOverrides == nil {
		state.AppOverrides = make(map[string]map[string]string)
	}

	isOmarchy := theme.IsOmarchyInstalled()
	targetDir := filepath.Join(platform.SavedThemesDir(), name)
	if isOmarchy {
		targetDir = filepath.Join(omarchy.UserThemesDir(), name)
		if !req.UpdateExisting && omarchy.ThemeExists(name) {
			return nil, fmt.Errorf("Omarchy theme %q already exists", name)
		}
	}
	if _, err := os.Stat(targetDir); err == nil {
		if !req.UpdateExisting {
			return nil, fmt.Errorf("theme folder %q already exists", name)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("check theme folder: %w", err)
	}
	if isOmarchy {
		return a.writer.SaveAndApplyOmarchyTheme(state, req.Settings, name)
	}
	if err := a.writer.GenerateOnly(state, req.Settings, targetDir); err != nil {
		return nil, fmt.Errorf("save theme: %w", err)
	}
	return a.writer.ApplyTheme(state, req.Settings)
}

// ThemeFolderExists checks the output adapter's destination for a saved theme.
func (a *App) ThemeFolderExists(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if !theme.ValidOmarchyThemeName(name) {
		return false
	}
	root := platform.SavedThemesDir()
	if omarchy.IsInstalled() {
		root = omarchy.UserThemesDir()
	}
	info, err := os.Stat(filepath.Join(root, name))
	return err == nil && info.IsDir()
}

// ListGitHubImages lists a public repository directory.
func (a *App) ListGitHubImages(rawURL string) (*githubsource.ListContentsResult, error) {
	return a.githubSource.ListImages(rawURL)
}

// GetGitHubThumbnail returns a bounded, cached preview for a remote wallpaper.
func (a *App) GetGitHubThumbnail(rawURL string) (*githubsource.ThumbnailResult, error) {
	return githubsource.DownloadThumbnail(rawURL)
}

// BlurWallpaper prepares a cached preview of the derived wallpaper.
func (a *App) BlurWallpaper(path string) (string, error) {
	return wallpaper.CreateBlurredVariant(path, platform.BlurDir())
}

// ApplyWallpaperOnly preserves the active theme and changes its background.
func (a *App) ApplyWallpaperOnly(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("wallpaper must be a readable regular file")
	}
	if err := wallpaper.ValidateImageFile(path); err != nil {
		return err
	}
	return omarchy.SetBackground(path)
}

// ClearTheme removes the Aether theme and reverts to the default.
func (a *App) ClearTheme() error {
	return theme.ClearTheme()
}

// ---------------------------------------------------------------------------
// Blueprints
// ---------------------------------------------------------------------------

// ListBlueprints returns all saved blueprints.
func (a *App) ListBlueprints() ([]map[string]interface{}, error) {
	bps, err := a.blueprints.LoadAll()
	if err != nil {
		return nil, err
	}
	// Convert to raw maps to avoid Wails model conversion issues
	result := make([]map[string]interface{}, len(bps))
	for i, bp := range bps {
		iconTheme, err := bp.IconThemeSelection()
		if err != nil {
			return nil, fmt.Errorf("blueprint %q icon theme: %w", bp.Name, err)
		}
		result[i] = map[string]interface{}{
			"name":      bp.Name,
			"timestamp": bp.Timestamp,
			"palette": map[string]interface{}{
				"colors":           bp.Palette.Colors,
				"wallpaper":        bp.Palette.Wallpaper,
				"wallpaperBlur":    bp.Palette.WallpaperBlur,
				"lightMode":        bp.Palette.LightMode,
				"mode":             bp.Palette.Mode,
				"lockedColors":     bp.Palette.LockedColors,
				"extendedColors":   bp.Palette.ExtendedColors,
				"nativeColors":     bp.Palette.NativeColors,
				"additionalImages": bp.Palette.AdditionalImages,
			},
			"adjustments":  bp.Adjustments,
			"appOverrides": bp.AppOverrides,
			"iconTheme":    iconTheme,
		}
	}
	return result, nil
}

// SaveBlueprint saves the current state as a named blueprint.
// SaveBlueprintRequest contains all state needed to save a blueprint.
type SaveBlueprintRequest struct {
	Name             string                       `json:"name"`
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	AdditionalImages []string                     `json:"additionalImages"`
	LockedColors     []int                        `json:"lockedColors"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	Adjustments      map[string]float64           `json:"adjustments"`
	IconTheme        icontheme.Selection          `json:"iconTheme"`
}

func (a *App) SaveBlueprint(req SaveBlueprintRequest) error {
	bp := blueprint.Blueprint{
		Palette: blueprint.PaletteData{
			Colors:           req.Palette,
			Wallpaper:        req.WallpaperPath,
			WallpaperBlur:    req.WallpaperBlur,
			LightMode:        req.LightMode,
			AdditionalImages: req.AdditionalImages,
			LockedColors:     req.LockedColors,
			ExtendedColors:   req.ExtendedColors,
			NativeColors:     req.NativeColors,
		},
		Adjustments:  req.Adjustments,
		AppOverrides: req.AppOverrides,
	}
	if err := bp.SetIconThemeSelection(req.IconTheme); err != nil {
		return fmt.Errorf("iconTheme: %w", err)
	}
	return a.blueprints.Save(req.Name, bp)
}

// resolveWallpaper returns a local wallpaper path from a blueprint. If the local
// path exists it is returned directly. Otherwise, if a URL is available, the
// wallpaper is downloaded first.
func (a *App) resolveWallpaper(palette blueprint.PaletteData) string {
	// Use local path if it exists.
	if palette.Wallpaper != "" && platform.FileExists(palette.Wallpaper) {
		return palette.Wallpaper
	}

	// Try downloading from URL.
	if palette.WallpaperURL != "" {
		localPath, err := a.wallhaven.DownloadFromURL(palette.WallpaperURL)
		if err != nil {
			log.Printf("Warning: could not download wallpaper from %s: %v", palette.WallpaperURL, err)
			return ""
		}
		log.Printf("Downloaded wallpaper: %s", localPath)
		return localPath
	}

	return ""
}

// LoadBlueprint loads a blueprint by name into the current state.
func (a *App) LoadBlueprint(name string) error {
	bp, err := a.blueprints.FindByName(name)
	if err != nil {
		return err
	}
	if bp == nil {
		return fmt.Errorf("blueprint %q not found", name)
	}

	a.history.Push(*a.state)

	var palette [16]string
	for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
		palette[i] = bp.Palette.Colors[i]
	}

	if bp.Palette.ExtendedColors != nil {
		a.state.ExtendedColors = bp.Palette.ExtendedColors
	} else {
		a.state.ExtendedColors = map[string]string{}
	}
	if bp.Palette.NativeColors != nil {
		a.state.NativeColors = bp.Palette.NativeColors
	} else {
		a.state.NativeColors = map[string]string{}
	}

	a.state.SetPalette(palette)
	a.state.WallpaperPath = a.resolveWallpaper(bp.Palette)
	a.state.WallpaperBlur = bp.Palette.WallpaperBlur
	a.state.LightMode = bp.Palette.LightMode
	if bp.Palette.AdditionalImages != nil {
		a.state.AdditionalImages = bp.Palette.AdditionalImages
	} else {
		a.state.AdditionalImages = []string{}
	}
	a.state.Adjustments = a.adjustmentsFromBlueprint(bp)
	a.state.AppOverrides = a.appOverridesFromBlueprint(bp)
	iconTheme, err := bp.IconThemeSelection()
	if err != nil {
		return fmt.Errorf("blueprint iconTheme: %w", err)
	}
	a.state.IconTheme = iconTheme
	return nil
}

// ApplyBlueprint loads a blueprint by name and applies it as the active theme.
func (a *App) ApplyBlueprint(name string) (*theme.ApplyResult, error) {
	bp, err := a.blueprints.FindByName(name)
	if err != nil {
		return nil, err
	}
	if bp == nil {
		return nil, fmt.Errorf("blueprint %q not found", name)
	}

	var palette [16]string
	for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
		palette[i] = bp.Palette.Colors[i]
	}

	if bp.Palette.ExtendedColors != nil {
		a.state.ExtendedColors = bp.Palette.ExtendedColors
	} else {
		a.state.ExtendedColors = map[string]string{}
	}
	if bp.Palette.NativeColors != nil {
		a.state.NativeColors = bp.Palette.NativeColors
	} else {
		a.state.NativeColors = map[string]string{}
	}

	a.state.SetPalette(palette)
	a.state.WallpaperPath = a.resolveWallpaper(bp.Palette)
	a.state.WallpaperBlur = bp.Palette.WallpaperBlur
	a.state.LightMode = bp.Palette.LightMode
	if bp.Palette.AdditionalImages != nil {
		a.state.AdditionalImages = bp.Palette.AdditionalImages
	} else {
		a.state.AdditionalImages = []string{}
	}
	a.state.Adjustments = a.adjustmentsFromBlueprint(bp)
	a.state.AppOverrides = a.appOverridesFromBlueprint(bp)
	iconTheme, err := bp.IconThemeSelection()
	if err != nil {
		return nil, fmt.Errorf("blueprint iconTheme: %w", err)
	}
	a.state.IconTheme = iconTheme

	return a.writer.ApplyTheme(a.state, theme.DefaultApplySettings())
}

// BlueprintExists checks whether a blueprint with the given name already exists.
func (a *App) BlueprintExists(name string) bool {
	bp, _ := a.blueprints.FindByName(name)
	return bp != nil
}

// DeleteBlueprint removes a blueprint by name.
func (a *App) DeleteBlueprint(name string) error {
	return a.blueprints.Delete(name)
}

// adjustmentsFromBlueprint converts a blueprint's stored adjustments map to a
// typed Adjustments struct, falling back to defaults when the blueprint has none
// or when the round-trip fails (preserving defaults rather than half-applied state).
func (a *App) adjustmentsFromBlueprint(bp *blueprint.Blueprint) color.Adjustments {
	defaults := color.DefaultAdjustments()
	if len(bp.Adjustments) == 0 {
		return defaults
	}
	data, err := json.Marshal(bp.Adjustments)
	if err != nil {
		return defaults
	}
	adj := defaults
	if err := json.Unmarshal(data, &adj); err != nil {
		return defaults
	}
	return adj
}

// appOverridesFromBlueprint returns a deep copy of the blueprint's app overrides
// or an empty map. A copy is needed to avoid aliasing the blueprint's data.
func (a *App) appOverridesFromBlueprint(bp *blueprint.Blueprint) map[string]map[string]string {
	result := make(map[string]map[string]string, len(bp.AppOverrides))
	for app, roles := range bp.AppOverrides {
		m := make(map[string]string, len(roles))
		for k, v := range roles {
			m[k] = v
		}
		result[app] = m
	}
	return result
}

// ---------------------------------------------------------------------------
// Favorites
// ---------------------------------------------------------------------------

// GetFavorites returns all favorited wallpapers.
func (a *App) GetFavorites() []favorites.Favorite {
	return a.favorites.GetAll()
}

// ToggleFavorite adds or removes a favorite. Returns true if now favorited.
func (a *App) ToggleFavorite(path, favType string, data map[string]interface{}) bool {
	return a.favorites.Toggle(path, favType, data)
}

// IsFavorite checks if a path is favorited.
func (a *App) IsFavorite(path string) bool {
	return a.favorites.IsFavorite(path)
}

// ExportFavoritesRequest is the payload from the frontend for zipping favorites.
type ExportFavoritesRequest struct {
	Paths []string `json:"paths"` // favorite paths, in display order
}

// ExportFavorites archives the given favorites into a .zip in a user-chosen
// directory. Wallhaven favorites are remote URLs, so anything not already
// downloaded is fetched first — which makes this slow enough that the work runs
// in the background and reports through favorites-export-* events. Returns the
// path the archive is being written to.
func (a *App) ExportFavorites(req ExportFavoritesRequest) (string, error) {
	if a.favExport.IsRunning() {
		return "", fmt.Errorf("an export is already running")
	}
	items := a.favoriteItems(req.Paths)
	if len(items) == 0 {
		return "", fmt.Errorf("no favorites to export")
	}

	dir, err := a.openDirectoryDialog(wailsrt.OpenDialogOptions{
		Title:                "Choose Export Directory",
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", fmt.Errorf("choose export directory: %w", err)
	}
	if dir == "" {
		return "", fmt.Errorf("export cancelled")
	}

	return a.favExport.Start(a.ctx, items, dir)
}

// CancelFavoritesExport stops a running favorites export.
func (a *App) CancelFavoritesExport() { a.favExport.Cancel() }

// IsFavoritesExportRunning reports whether an export is in flight. The frontend
// uses this to recover its progress state after a reload.
func (a *App) IsFavoritesExportRunning() bool { return a.favExport.IsRunning() }

// favoriteItems resolves frontend-supplied paths against the favorites store.
// Only the path crosses the boundary — names and metadata are read back from
// the service so the archive cannot be steered by the caller.
func (a *App) favoriteItems(paths []string) []favexport.Item {
	known := make(map[string]favorites.Favorite)
	for _, fav := range a.favorites.GetAll() {
		known[fav.Path] = fav
	}

	items := make([]favexport.Item, 0, len(paths))
	seen := make(map[string]bool, len(paths))
	for _, path := range paths {
		fav, ok := known[path]
		if !ok || seen[path] {
			continue
		}
		seen[path] = true

		item := favexport.Item{Path: fav.Path, Meta: map[string]interface{}{}}
		if fav.Type != "" {
			item.Meta["type"] = fav.Type
		}
		for k, v := range fav.Data {
			if v == nil {
				continue
			}
			item.Meta[k] = v
		}
		// The tile label is the local name, falling back to the wallhaven id.
		if name, ok := fav.Data["name"].(string); ok {
			item.Name = name
		} else if id, ok := fav.Data["id"].(string); ok {
			item.Name = id
		}
		items = append(items, item)
	}
	return items
}

// ---------------------------------------------------------------------------
// App Settings (template toggles, neovim config)
// ---------------------------------------------------------------------------

const wallpaperFolderSetting = "wallpaperFolder"

// GetSettings reads saved app settings from ~/.config/aether/settings.json.
func (a *App) GetSettings() map[string]interface{} {
	config := readConfigJSON("settings.json")
	if config == nil {
		config = make(map[string]interface{})
	}
	config[wallpaperFolderSetting] = wallpaperFolderFromConfig(config)
	return config
}

// SaveSettings writes app settings to ~/.config/aether/settings.json.
func (a *App) SaveSettings(config map[string]interface{}) error {
	return writeConfigJSON("settings.json", config)
}

// ChooseWallpaperFolder opens a native directory picker and saves the selected
// path as the local wallpaper library.
func (a *App) ChooseWallpaperFolder() (string, error) {
	defaultDir := wallpaperFolderFromConfig(readConfigJSON("settings.json"))
	if info, err := os.Stat(defaultDir); err != nil || !info.IsDir() {
		defaultDir = platform.WallpaperDir()
		if err := platform.EnsureDir(defaultDir); err != nil {
			return "", fmt.Errorf("prepare default wallpaper directory: %w", err)
		}
	}

	dir, err := a.openDirectoryDialog(wailsrt.OpenDialogOptions{
		Title:                "Choose Wallpaper Folder",
		DefaultDirectory:     defaultDir,
		CanCreateDirectories: true,
	})
	if err != nil || dir == "" {
		return dir, err
	}

	config := readConfigJSON("settings.json")
	if config == nil {
		config = make(map[string]interface{})
	}
	config[wallpaperFolderSetting] = dir
	if err := writeConfigJSON("settings.json", config); err != nil {
		return "", fmt.Errorf("save wallpaper folder: %w", err)
	}
	return dir, nil
}

// ---------------------------------------------------------------------------
// Wallpaper Tags
// ---------------------------------------------------------------------------

// GetWallpaperTags reads wallpaper tags from ~/.config/aether/tags.json.
func (a *App) GetWallpaperTags() map[string]interface{} {
	return readConfigJSON("tags.json")
}

// SaveWallpaperTags writes wallpaper tags to ~/.config/aether/tags.json.
func (a *App) SaveWallpaperTags(tags map[string]interface{}) error {
	return writeConfigJSON("tags.json", tags)
}

// ---------------------------------------------------------------------------
// Color Utilities
// ---------------------------------------------------------------------------

// GenerateGradient generates a 16-step gradient between two colors.
func (a *App) GenerateGradient(start, end string) [16]string {
	return color.GenerateGradient(start, end)
}

// GeneratePaletteFromColor generates a full palette from a single color.
func (a *App) GeneratePaletteFromColor(baseColor string) [16]string {
	return color.GeneratePaletteFromColor(baseColor)
}

// ContrastRatio calculates the WCAG contrast ratio between two colors.
func (a *App) ContrastRatio(hex1, hex2 string) float64 {
	return color.ContrastRatio(hex1, hex2)
}

// ---------------------------------------------------------------------------
// Wallhaven
// ---------------------------------------------------------------------------

var nativeMonitorResolution = platform.NativeMonitorResolutionString

// SetWallhavenAPIKey sets the wallhaven API key for authenticated requests.
func (a *App) SetWallhavenAPIKey(key string) {
	a.wallhaven.SetAPIKey(key)
}

// GetWallhavenConfig reads the saved wallhaven settings from ~/.config/aether/wallhaven.json
// and attaches the detected native display resolution when available.
func (a *App) GetWallhavenConfig() map[string]interface{} {
	config := readConfigJSON("wallhaven.json")
	if config == nil {
		config = make(map[string]interface{})
	}
	if res := nativeMonitorResolution(); res != "" {
		config["detectedResolution"] = res
	}
	return config
}

// SaveWallhavenConfig writes wallhaven settings to ~/.config/aether/wallhaven.json.
func (a *App) SaveWallhavenConfig(config map[string]interface{}) error {
	return writeConfigJSON("wallhaven.json", config)
}

// CacheWallhavenThumbnail downloads a wallhaven thumbnail into the cache folder
// and returns the local path. It accepts https URLs on th.wallhaven.cc only.
func (a *App) CacheWallhavenThumbnail(thumbURL string) (string, error) {
	return a.wallhaven.CacheThumbnail(thumbURL)
}

// ListBase16Presets returns the bundled Base16 schemes, sorted by name. The
// Library `Edit` and `Apply` buttons use the colors and write no file.
func (a *App) ListBase16Presets() ([]base16.Preset, error) {
	return base16.List()
}

// GetWallhavenTags returns the tag names of a wallhaven wallpaper by its ID.
func (a *App) GetWallhavenTags(id string) ([]string, error) {
	return a.wallhaven.Tags(id)
}

// SearchWallhaven searches wallhaven.cc for wallpapers.
func (a *App) SearchWallhaven(params wallhaven.SearchParams) (*wallhaven.SearchResult, error) {
	return a.wallhaven.SearchMultiPage(params, 2)
}

// DownloadWallpaper downloads a wallpaper from a URL. Returns local path.
func (a *App) DownloadWallpaper(imageURL string) (string, error) {
	return a.wallhaven.Download(imageURL)
}

// ---------------------------------------------------------------------------
// Local Wallpapers
// ---------------------------------------------------------------------------

// ScanLocalWallpapers scans the configured local wallpaper directory.
func (a *App) ScanLocalWallpapers() ([]wallpaper.WallpaperInfo, error) {
	dir := wallpaperFolderFromConfig(readConfigJSON("settings.json"))
	if dir == platform.WallpaperDir() {
		return wallpaper.ScanDefaultDirs()
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("access wallpaper folder: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("wallpaper folder is not a directory: %s", dir)
	}
	return wallpaper.ScanDirectory(dir)
}

// GetThumbnail returns a thumbnail path for an image.
func (a *App) GetThumbnail(path string) (string, error) {
	return wallpaper.GetThumbnail(path)
}

// GetPreview returns an 800px preview path for the slider widget.
func (a *App) GetPreview(path string) (string, error) {
	return wallpaper.GetPreview(path)
}

// IsPreviewCached returns true if an 800px preview already exists and is fresh.
func (a *App) IsPreviewCached(path string) bool {
	return wallpaper.IsPreviewCached(path)
}

// ---------------------------------------------------------------------------
// Omarchy Themes
// ---------------------------------------------------------------------------

// LoadOmarchyThemes discovers all installed Omarchy themes.
func (a *App) LoadOmarchyThemes() ([]omarchy.Theme, error) {
	return omarchy.LoadAllThemes()
}

// ApplyOmarchyThemeByName activates an existing theme through Omarchy without
// processing it through Aether templates.
func (a *App) ApplyOmarchyThemeByName(name string) error {
	if !omarchy.ThemeExists(name) {
		return fmt.Errorf("Omarchy theme %q is available for editing only", name)
	}
	return omarchy.ActivateTheme(name, "")
}

// IsOmarchyInstalled returns true if the current system has Omarchy.
func (a *App) IsOmarchyInstalled() bool {
	return omarchy.IsInstalled()
}

// GetOmarchyCapabilities returns native Omarchy availability and state.
func (a *App) GetOmarchyCapabilities() omarchy.Capabilities {
	return omarchy.DetectCapabilities()
}

// ---------------------------------------------------------------------------
// Batch Processing
// ---------------------------------------------------------------------------

// StartBatchProcessing begins batch color extraction.
func (a *App) StartBatchProcessing(paths []string, lightMode bool) {
	a.batch.Start(a.ctx, paths, lightMode)
}

// CancelBatchProcessing stops the current batch.
func (a *App) CancelBatchProcessing() {
	a.batch.Cancel()
}

// ---------------------------------------------------------------------------
// File / Image Utilities
// ---------------------------------------------------------------------------

// ReadImageAsDataURL reads a local image file and returns it as a base64 data URL.
// This is needed because webkit2gtk cannot load file:// paths directly.
func (a *App) ReadImageAsDataURL(path string) (string, error) {
	if !theme.IsImageFile(path) {
		return "", fmt.Errorf("unsupported image file: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	// Detect MIME type from extension
	ext := strings.ToLower(filepath.Ext(path))
	mime := "image/jpeg"
	switch ext {
	case ".png":
		mime = "image/png"
	case ".gif":
		mime = "image/gif"
	case ".webp":
		mime = "image/webp"
	case ".bmp":
		mime = "image/bmp"
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	return fmt.Sprintf("data:%s;base64,%s", mime, encoded), nil
}

// SaveDataURLToFile saves a base64 data URL as a file.
// Returns the saved file path.
func (a *App) SaveDataURLToFile(dataURL string, originalPath string) (string, error) {
	// Parse data URL: "data:image/jpeg;base64,/9j/4AAQ..."
	parts := strings.SplitN(dataURL, ",", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid data URL")
	}

	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("base64 decode failed: %w", err)
	}

	// Determine extension from the data URL mime type
	ext := ".jpg"
	if strings.Contains(parts[0], "image/png") {
		ext = ".png"
	}

	// Save to cache dir with a unique name based on original
	cacheDir := filepath.Join(platform.CacheDir(), "filtered")
	_ = platform.EnsureDir(cacheDir)

	baseName := strings.TrimSuffix(filepath.Base(originalPath), filepath.Ext(originalPath))
	outPath := filepath.Join(cacheDir, baseName+"_filtered"+ext)

	if err := os.WriteFile(outPath, decoded, 0644); err != nil {
		return "", fmt.Errorf("write file failed: %w", err)
	}

	log.Printf("[canvas-export] Saved filtered image: %s (%d bytes)", outPath, len(decoded))
	return outPath, nil
}

// SaveImageCopy asks the user for a path in a native save dialog and writes
// the edited image there. It returns the saved path, or an empty path when the
// user cancels. It writes only to the path that the dialog returns, and it
// changes no app state.
func (a *App) SaveImageCopy(dataURL string, originalPath string) (string, error) {
	// Check the data first, so a bad payload does not open a dialog. A full-size
	// edit can pass 16 MiB, so the limit is the one of an imported image.
	if _, err := wallpaper.DecodeDataURL(dataURL, wallpaper.MaxImageBytes); err != nil {
		return "", err
	}
	path, err := a.saveFileDialog(wailsrt.SaveDialogOptions{
		Title:            "Save a copy",
		DefaultDirectory: filepath.Dir(originalPath),
		DefaultFilename:  imageCopyName(dataURL, originalPath),
		Filters: []wailsrt.FileFilter{
			{DisplayName: "Images", Pattern: "*.jpg;*.jpeg;*.png"},
		},
	})
	if err != nil {
		return "", err
	}
	return a.writeImageCopy(dataURL, path)
}

// writeImageCopy writes the data URL to the path that the user chose. An empty
// path is a cancel and writes nothing.
func (a *App) writeImageCopy(dataURL, path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if err := wallpaper.WriteDataURLFile(dataURL, path, wallpaper.MaxImageBytes); err != nil {
		return "", fmt.Errorf("could not save the copy: %w", err)
	}
	return path, nil
}

// imageCopyName gives the default file name, as SaveDataURLToFile names it.
func imageCopyName(dataURL, originalPath string) string {
	ext := ".jpg"
	if strings.HasPrefix(dataURL, "data:image/png") {
		ext = ".png"
	}
	base := strings.TrimSuffix(filepath.Base(originalPath), filepath.Ext(originalPath))
	return base + "_filtered" + ext
}

// OpenFileDialog opens a native file dialog for selecting an image.
// Returns the selected file path or empty string if cancelled.
func (a *App) OpenFileDialog() (string, error) {
	path, err := a.openFileDialog(wailsrt.OpenDialogOptions{
		Title: "Select Wallpaper",
		Filters: []wailsrt.FileFilter{
			{
				DisplayName: "Images",
				Pattern:     "*.jpg;*.jpeg;*.png;*.gif;*.webp;*.bmp",
			},
		},
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// HandleDroppedFiles processes file paths from drag-and-drop.
// Takes the first image file from the dropped list.
// Returns the file path if valid, error otherwise.
func (a *App) HandleDroppedFiles(paths []string) (string, error) {
	for _, path := range paths {
		if theme.IsImageFile(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("no valid image files in drop")
}

// ---------------------------------------------------------------------------
// Export / Import via GUI dialogs
// ---------------------------------------------------------------------------

// ExportThemeRequest is the payload from the frontend for exporting a theme.
type ExportThemeRequest struct {
	Name             string                       `json:"name"`
	IncludedApps     []string                     `json:"includedApps"`
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	AdditionalImages []string                     `json:"additionalImages"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	InstallToOmarchy bool                         `json:"installToOmarchy"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	IconTheme        icontheme.Selection          `json:"iconTheme"`
}

// allExportableApps is the full set of app names that can be exported.
var allExportableApps = map[string]bool{
	"alacritty": true, "btop": true, "chromium": true, "colors": true,
	"foot": true, "ghostty": true, "hyprland": true, "hyprlock": true,
	"icons": true, "kitty": true, "mako": true, "neovim": true,
	"swayosd": true, "vencord": true, "vscode": true, "walker": true,
	"warp": true, "waybar": true, "wofi": true, "zed": true,
}

// ExportTheme exports the current theme to a user-chosen directory.
func (a *App) ExportTheme(req ExportThemeRequest) (string, error) {
	// Sanitize the user-typed name. Omarchy's menu chokes on spaces and
	// punctuation when selecting an entry, so the directory and symlink
	// names need to be a slug regardless of installToOmarchy — the
	// resulting export folder is also more portable that way.
	slug := omarchy.SlugifyThemeName(req.Name)
	if slug == "" {
		return "", fmt.Errorf("theme name must contain letters or digits")
	}

	dir, err := a.openDirectoryDialog(wailsrt.OpenDialogOptions{
		Title: "Choose Export Directory",
	})
	if err != nil || dir == "" {
		return "", fmt.Errorf("export cancelled")
	}
	isOmarchy := theme.IsOmarchyInstalled()
	linkPath := ""
	if req.InstallToOmarchy && isOmarchy {
		if omarchy.ThemeExists(slug) {
			return "", fmt.Errorf("Omarchy theme %q already exists", slug)
		}
		linkPath = filepath.Join(platform.OmarchyThemesDir(), slug)
		if _, err := os.Lstat(linkPath); err == nil {
			return "", fmt.Errorf("Omarchy theme %q already exists", slug)
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("inspect Omarchy theme %q: %w", slug, err)
		}
	}

	// Build theme state from the frontend's current palette
	palette, roles := buildColorRoles(req.Palette, req.ExtendedColors)

	exportOverrides := req.AppOverrides
	if exportOverrides == nil {
		exportOverrides = make(map[string]map[string]string)
	}

	state := &theme.ThemeState{
		Palette:          palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		ColorRoles:       roles,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AdditionalImages: req.AdditionalImages,
		AppOverrides:     exportOverrides,
		IconTheme:        req.IconTheme,
	}

	// Build included set from the request
	included := make(map[string]bool, len(req.IncludedApps))
	for _, app := range req.IncludedApps {
		included[app] = true
	}

	// Derive excluded apps: everything in allExportableApps that is NOT included
	excluded := make(map[string]bool)
	for app := range allExportableApps {
		if !included[app] {
			excluded[app] = true
		}
	}

	settings := theme.Settings{
		IncludeZed:    included["zed"],
		IncludeVscode: included["vscode"],
		IncludeNeovim: included["neovim"],
		ExcludedApps:  excluded,
	}

	exportDir := filepath.Join(dir, "omarchy-"+slug+"-theme")
	var exportErr error
	if isOmarchy {
		exportErr = a.writer.GenerateOmarchyV4Only(state, settings, exportDir)
	} else {
		exportErr = a.writer.GenerateOnly(state, settings, exportDir)
	}
	if exportErr != nil {
		return "", fmt.Errorf("export failed: %w", exportErr)
	}

	if req.InstallToOmarchy && isOmarchy {
		if err := platform.EnsureDir(filepath.Dir(linkPath)); err != nil {
			return "", fmt.Errorf("create Omarchy themes directory: %w", err)
		}
		if err := os.Symlink(exportDir, linkPath); err != nil {
			return "", fmt.Errorf("install Omarchy theme: %w", err)
		}
		log.Printf("Installed as Omarchy theme: %s -> %s", linkPath, exportDir)
	}

	return exportDir, nil
}

// ImportResult is returned by ImportFileDialog with the imported colors.
type ImportResult struct {
	Colors         []string            `json:"colors"`
	ExtendedColors map[string]string   `json:"extendedColors"`
	NativeColors   map[string]string   `json:"nativeColors"`
	Name           string              `json:"name"`
	Path           string              `json:"path"`
	WallpaperPath  string              `json:"wallpaperPath"`
	WallpaperBlur  bool                `json:"wallpaperBlur"`
	LightMode      bool                `json:"lightMode"`
	IconTheme      icontheme.Selection `json:"iconTheme"`
}

// ImportFileDialog opens a file dialog for importing a theme file.
// fileType: "base16", "toml", or "blueprint"
// Returns the imported colors so the frontend can update its store.
func (a *App) ImportFileDialog(fileType string) (*ImportResult, error) {
	var filters []wailsrt.FileFilter
	var title string

	switch fileType {
	case "base16":
		title = "Import Base16 Scheme"
		filters = []wailsrt.FileFilter{
			{DisplayName: "YAML Files", Pattern: "*.yaml"},
			{DisplayName: "YML Files", Pattern: "*.yml"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	case "toml":
		title = "Import Colors TOML"
		filters = []wailsrt.FileFilter{
			{DisplayName: "TOML Files", Pattern: "*.toml"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	case "blueprint":
		title = "Import Blueprint"
		filters = []wailsrt.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	default:
		return nil, fmt.Errorf("unknown file type: %s", fileType)
	}

	path, err := a.openFileDialog(wailsrt.OpenDialogOptions{
		Title:   title,
		Filters: filters,
	})
	if err != nil {
		log.Printf("[import] dialog error: %v", err)
		return nil, fmt.Errorf("dialog error: %w", err)
	}
	if path == "" {
		return nil, fmt.Errorf("cancelled")
	}

	log.Printf("[import] selected file: %s (type=%s)", path, fileType)
	return a.importFile(path, fileType)
}

func (a *App) importFile(path, fileType string) (*ImportResult, error) {
	var bp *blueprint.Blueprint
	var err error

	switch fileType {
	case "base16":
		bp, err = blueprint.ImportBase16(path)
	case "toml":
		bp, err = blueprint.ImportColorsToml(path)
	case "blueprint":
		bp, err = blueprint.ImportJSON(path)
	default:
		return nil, fmt.Errorf("unknown type: %s", fileType)
	}

	if err != nil {
		log.Printf("[import] parse error: %v", err)
		return nil, fmt.Errorf("parse error: %w", err)
	}

	savedPath, err := blueprint.SaveImported(bp)
	if err != nil {
		log.Printf("[import] save error: %v", err)
		return nil, fmt.Errorf("save error: %w", err)
	}

	var palette [16]string
	for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
		palette[i] = bp.Palette.Colors[i]
	}
	a.history.Push(*a.state)
	a.state.ExtendedColors = bp.Palette.ExtendedColors
	a.state.NativeColors = bp.Palette.NativeColors
	a.state.SetPalette(palette)
	a.state.WallpaperPath = a.resolveWallpaper(bp.Palette)
	a.state.WallpaperBlur = bp.Palette.WallpaperBlur
	a.state.LightMode = bp.Palette.LightMode
	iconTheme, err := bp.IconThemeSelection()
	if err != nil {
		return nil, fmt.Errorf("iconTheme: %w", err)
	}
	a.state.IconTheme = iconTheme

	log.Printf("[import] success: %s (%d colors)", bp.Name, len(bp.Palette.Colors))
	return &ImportResult{
		Colors:         palette[:],
		ExtendedColors: bp.Palette.ExtendedColors,
		NativeColors:   bp.Palette.NativeColors,
		Name:           bp.Name,
		Path:           savedPath,
		WallpaperPath:  a.state.WallpaperPath,
		WallpaperBlur:  a.state.WallpaperBlur,
		LightMode:      a.state.LightMode,
		IconTheme:      a.state.IconTheme,
	}, nil
}

// GetTemplateColors returns the color variable names used in each app template.
// The result maps app name -> list of color variable names (only overridable color roles).
func (a *App) GetTemplateColors() map[string][]string {
	// The set of color variable names that are overridable.
	// Includes base roles, aliases (bg/fg), and derived shades.
	colorVars := map[string]bool{
		"background": true, "foreground": true,
		"bg": true, "fg": true,
		"black": true, "red": true, "green": true, "yellow": true,
		"blue": true, "magenta": true, "cyan": true, "white": true,
		"bright_black": true, "bright_red": true, "bright_green": true, "bright_yellow": true,
		"bright_blue": true, "bright_magenta": true, "bright_cyan": true, "bright_white": true,
		"accent": true, "cursor": true, "selection_foreground": true, "selection_background": true,
		"dark_bg": true, "darker_bg": true, "lighter_bg": true,
		"dark_fg": true, "light_fg": true, "bright_fg": true,
		"muted": true, "orange": true, "brown": true,
		"selection": true,
	}

	// Collect unique color vars per app (multiple files may map to the same app)
	appColorSets := make(map[string]map[string]bool)
	files, err := template.ListTemplates(EmbeddedTemplates, "templates")
	if err != nil {
		return make(map[string][]string)
	}

	for _, f := range files {
		appName := theme.GetAppNameFromFileName(f)
		if omarchy.IsInstalled() && !theme.SupportsOmarchyOverride(appName) {
			continue
		}
		content, err := template.ReadTemplate(EmbeddedTemplates, "templates", f)
		if err != nil {
			continue
		}
		vars := template.ExtractVariableNames(content)
		if appColorSets[appName] == nil {
			appColorSets[appName] = make(map[string]bool)
		}
		for _, v := range vars {
			if colorVars[v] {
				appColorSets[appName][v] = true
			}
		}
	}

	// Aether's own templates are internal and should not be user-overridable
	delete(appColorSets, "aether")

	result := make(map[string][]string, len(appColorSets))
	for app, colorSet := range appColorSets {
		colors := make([]string, 0, len(colorSet))
		for v := range colorSet {
			colors = append(colors, v)
		}
		if len(colors) > 0 {
			result[app] = colors
		}
	}
	return result
}

// ResetState resets the theme state to defaults.
func (a *App) ResetState() {
	a.history.Push(*a.state)
	*a.state = *newSeededState()
}

// ---------------------------------------------------------------------------
// IPC Remote Control
// ---------------------------------------------------------------------------

// HandleIPC dispatches an IPC command from the Unix socket to the appropriate
// App method. This implements the ipc.Dispatcher interface.
func (a *App) HandleIPC(req ipc.Request) ipc.Response {
	switch strings.ToLower(req.Cmd) {
	case "status":
		return a.ipcStatus()

	case "extract":
		if req.Path == "" {
			return ipc.Response{OK: false, Error: "extract requires a path"}
		}
		// Fall back to current state when request omits mode / light-mode, so a
		// preceding `set-mode fire` or `toggle-light-mode` is honored on extract.
		mode := req.Mode
		if mode == "" {
			mode = a.state.ExtractionMode
		}
		if mode == "" {
			mode = "normal"
		}
		lightMode := a.state.LightMode
		if req.LightMode != nil {
			lightMode = *req.LightMode
		}
		if _, err := a.ExtractColors(req.Path, lightMode, mode); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "set-color":
		if req.Value == "" {
			return ipc.Response{OK: false, Error: "set-color requires a value"}
		}
		if req.Index < 0 || req.Index > 15 {
			return ipc.Response{OK: false, Error: "index must be 0-15"}
		}
		a.state.SetColor(req.Index, req.Value)
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "set-palette":
		if len(req.Palette) < 16 {
			return ipc.Response{OK: false, Error: "palette requires 16 colors"}
		}
		var p [16]string
		copy(p[:], req.Palette[:16])
		a.state.SetPalette(p)
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "adjust":
		adj := a.buildAdjustments(req)
		adjusted := a.AdjustPaletteColors(a.state.BasePalette[:], adj)
		var p [16]string
		copy(p[:], adjusted)
		a.state.SetAdjustedPalette(p)
		a.state.Adjustments = adj
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "set-mode":
		if req.Mode == "" {
			return ipc.Response{OK: false, Error: "set-mode requires a mode"}
		}
		a.SetExtractionMode(req.Mode)
		a.emitIPCStateChanged()
		return ipc.Response{OK: true, Mode: req.Mode}

	case "apply":
		result, err := a.ApplyTheme(ApplyThemeRequest{
			Palette:          a.state.Palette[:],
			WallpaperPath:    a.state.WallpaperPath,
			WallpaperBlur:    a.state.WallpaperBlur,
			LightMode:        a.state.LightMode,
			AdditionalImages: a.state.AdditionalImages,
			ExtendedColors:   a.state.ExtendedColors,
			NativeColors:     a.state.NativeColors,
			Settings:         theme.DefaultApplySettings(),
			AppOverrides:     a.state.AppOverrides,
			IconTheme:        a.state.IconTheme,
		})
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return ipc.Response{OK: result.Success}

	case "toggle-light-mode":
		a.state.LightMode = !a.state.LightMode
		a.emitIPCStateChanged()
		lm := a.state.LightMode
		return ipc.Response{OK: true, LightMode: &lm}

	case "load-blueprint":
		if req.Name == "" {
			return ipc.Response{OK: false, Error: "load-blueprint requires a name"}
		}
		if err := a.LoadBlueprint(req.Name); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "apply-blueprint":
		if req.Name == "" {
			return ipc.Response{OK: false, Error: "apply-blueprint requires a name"}
		}
		result, err := a.ApplyBlueprint(req.Name)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return ipc.Response{OK: result.Success}

	case "list-blueprints":
		bps, err := a.ListBlueprints()
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		data, err := json.Marshal(bps)
		if err != nil {
			return ipc.Response{OK: false, Error: fmt.Sprintf("marshal blueprints: %v", err)}
		}
		return ipc.Response{OK: true, Data: data}

	case "set-wallpaper":
		if req.Path == "" {
			return ipc.Response{OK: false, Error: "set-wallpaper requires a path"}
		}
		a.state.WallpaperPath = req.Path
		a.state.WallpaperBlur = false
		a.emitIPCStateChanged()
		return ipc.Response{OK: true, Wallpaper: req.Path}

	case "get-variables":
		vars := a.ComputeVariables(a.state.Palette[:], a.state.ExtendedColors, a.state.LightMode)
		data, err := json.Marshal(vars)
		if err != nil {
			return ipc.Response{OK: false, Error: fmt.Sprintf("marshal variables: %v", err)}
		}
		return ipc.Response{OK: true, Data: data}

	case "pending-import":
		a.loadPendingImport()
		return ipc.Response{OK: true}

	default:
		return ipc.Response{OK: false, Error: fmt.Sprintf("unknown command: %s", req.Cmd)}
	}
}

func (a *App) ipcStatus() ipc.Response {
	palette := a.state.Palette[:]
	lm := a.state.LightMode
	return ipc.Response{
		OK:        true,
		Palette:   palette,
		LightMode: &lm,
		Mode:      a.state.ExtractionMode,
		Wallpaper: a.state.WallpaperPath,
	}
}

func (a *App) emitIPCStateChanged() {
	if a.ctx == nil {
		return
	}
	wailsrt.EventsEmit(a.ctx, "ipc-state-changed", map[string]interface{}{
		"palette":          a.state.Palette[:],
		"extendedColors":   a.state.ExtendedColors,
		"nativeColors":     a.state.NativeColors,
		"lightMode":        a.state.LightMode,
		"mode":             a.state.ExtractionMode,
		"wallpaper":        a.state.WallpaperPath,
		"wallpaperBlur":    a.state.WallpaperBlur,
		"appOverrides":     a.state.AppOverrides,
		"additionalImages": a.state.AdditionalImages,
		"adjustments":      a.state.Adjustments,
		"iconTheme":        a.state.IconTheme,
	})
}

func (a *App) buildAdjustments(req ipc.Request) color.Adjustments {
	adj := a.state.Adjustments
	if req.Vibrance != nil {
		adj.Vibrance = *req.Vibrance
	}
	if req.Saturation != nil {
		adj.Saturation = *req.Saturation
	}
	if req.Contrast != nil {
		adj.Contrast = *req.Contrast
	}
	if req.Brightness != nil {
		adj.Brightness = *req.Brightness
	}
	if req.Shadows != nil {
		adj.Shadows = *req.Shadows
	}
	if req.Highlights != nil {
		adj.Highlights = *req.Highlights
	}
	if req.HueShift != nil {
		adj.HueShift = *req.HueShift
	}
	if req.Temperature != nil {
		adj.Temperature = *req.Temperature
	}
	if req.Tint != nil {
		adj.Tint = *req.Tint
	}
	if req.Gamma != nil {
		adj.Gamma = *req.Gamma
	}
	if req.BlackPoint != nil {
		adj.BlackPoint = *req.BlackPoint
	}
	if req.WhitePoint != nil {
		adj.WhitePoint = *req.WhitePoint
	}
	return adj
}

// --- Config JSON helpers ---

func readConfigJSON(filename string) map[string]interface{} {
	v, err := platform.ReadJSON[map[string]interface{}](filepath.Join(platform.ConfigDir(), filename))
	if err != nil {
		return nil
	}
	return v
}

func writeConfigJSON(filename string, v interface{}) error {
	return platform.WriteJSON(filepath.Join(platform.ConfigDir(), filename), v)
}

func wallpaperFolderFromConfig(config map[string]interface{}) string {
	if folder, ok := config[wallpaperFolderSetting].(string); ok && strings.TrimSpace(folder) != "" {
		return folder
	}
	return platform.WallpaperDir()
}
