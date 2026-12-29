package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"aether/cli"
	"aether/internal/base16"
	"aether/internal/batch"
	"aether/internal/blueprint"
	"aether/internal/color"
	"aether/internal/events"
	"aether/internal/extraction"
	"aether/internal/favexport"
	"aether/internal/favorites"
	"aether/internal/githubsource"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
	"aether/internal/theme"
	"aether/internal/update"
	"aether/internal/wallhaven"
	"aether/internal/wallpaper"
	"aether/ipc"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// App is the Wails service that backs the frontend.
// All exported methods are bound as frontend API, except the Service* hooks.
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
	themeWatcher *theme.ThemeWatcher
	ipcServer    *ipc.Server
	pending      pendingImportState
	focusTab     string
	support      omarchy.Support

	// openImage is the image from the command line that the frontend has not
	// taken yet. openImageMu guards it.
	openImageMu sync.Mutex
	openImage   string

	// window is nil until the frontend runtime is ready. A show before that
	// time can make a second native window.
	window atomic.Pointer[application.WebviewWindow]
}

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

// InitialState is the theme state as the frontend pulls it on mount.
type InitialState struct {
	theme.StateSnapshot
	ThemeFileFields
}

// GetInitialState returns the current theme state snapshot. Frontend
// pulls this on mount so stores pick up backend-seeded defaults.
func (a *App) GetInitialState() InitialState {
	return InitialState{a.state.Snapshot(), stateFields(a.state)}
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
// The blocked window calls only GetSupportStatus.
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
		themeWatcher: theme.NewThemeWatcher(),
		support:      support,
	}
}

// newSeededState builds a ThemeState with the unmodified DefaultPalette
// and no wallpaper, so first launch (and ResetState) lands on the empty
// editor that walks new users through extracting and applying a theme.
func newSeededState() *theme.ThemeState {
	return theme.NewThemeState()
}

// ServiceStartup is called by Wails when the application starts. The context
// is cancelled right before shutdown.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.startup(ctx)
	return nil
}

// ServiceShutdown is called by Wails when the application quits.
func (a *App) ServiceShutdown() error {
	a.CloseIPC()
	return nil
}

// startup prepares the user's folders and starts the watchers and the IPC server.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// A blocked system gets the message window and nothing else. No folder,
	// handler, watcher or socket starts.
	if !a.support.Supported() {
		return
	}
	_ = platform.EnsureAllDirs()
	theme.RecoverThemes()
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
	go a.watchLanguage(ctx)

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

// TakeOpenImage returns the image that the user opened from outside the window,
// or "". The frontend calls it at start and on each "open-image" event, so an
// image that arrives during the load stays here until the frontend is ready.
func (a *App) TakeOpenImage() string {
	a.openImageMu.Lock()
	defer a.openImageMu.Unlock()
	path := a.openImage
	a.openImage = ""
	return path
}

func (a *App) queueOpenImage(path string) {
	a.openImageMu.Lock()
	a.openImage = path
	a.openImageMu.Unlock()
	events.Emit("open-image", nil)
}

// focusWindow shows the window and gives it the focus. A failure is not an
// error for the caller.
func (a *App) focusWindow() {
	// The frontend shows a window that is not ready yet.
	if window := a.window.Load(); window != nil {
		window.UnMinimise()
		window.Show()
	}
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return
	}
	// Hyprland gives no focus to a window that asks for it, so use hyprctl. The
	// Lua form comes first and the classic form second, as in
	// omarchy-launch-or-focus.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	window := fmt.Sprintf("pid:%d", os.Getpid())
	out, err := exec.CommandContext(ctx, "hyprctl", "dispatch", fmt.Sprintf("hl.dsp.focus({ window = %q })", window)).Output()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		if err := exec.CommandContext(ctx, "hyprctl", "dispatch", "focuswindow", window).Run(); err != nil {
			log.Printf("focus window: %v", err)
		}
	}
}

// CloseIPC shuts down the IPC server. Called on app exit.
func (a *App) CloseIPC() {
	if a.ipcServer != nil {
		a.ipcServer.Close()
		a.ipcServer = nil
	}
}

// ---------------------------------------------------------------------------
// Color Extraction
// ---------------------------------------------------------------------------

// A fresh palette replaces the previous theme's pins and adjustments. Imports
// use SetPalette directly to keep their explicit colors.
func (a *App) replacePalette(palette [16]string) {
	a.state.ExtendedColors = map[string]string{}
	a.state.NativeColors = map[string]string{}
	a.state.Adjustments = color.DefaultAdjustments()
	a.state.SetPalette(palette)
}

// ExtractColors extracts a 16-color ANSI palette from an image.
func (a *App) ExtractColors(path string, lightMode bool, mode string) ([16]string, error) {
	if !theme.IsImageFile(path) {
		return [16]string{}, fmt.Errorf("unsupported image file: %s", path)
	}
	palette, err := extraction.ExtractColors(path, lightMode, mode)
	if err != nil {
		return palette, err
	}
	a.replacePalette(palette)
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
	if !strings.HasPrefix(source, "data:") {
		if !theme.IsImageFile(source) {
			return nil, fmt.Errorf("unsupported image file: %s", source)
		}
		// The palette extraction of the same file shares this sample.
		pixels, err := extraction.LoadAndSamplePixels(source)
		if err != nil {
			return nil, err
		}
		return extraction.DominantColorWeights(pixels, 6)
	}
	data, err := wallpaper.DecodeDataURL(source, wallpaper.MaxDataURLBytes)
	if err != nil {
		return nil, err
	}
	img, release, err := wallpaper.DecodeImage(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}
	defer release()
	return extraction.DominantColorWeights(extraction.SamplePixels(img), 6)
}

// PreviewExtractColorsFromData returns a palette for an image data URL. It
// writes no file, keeps no cache and changes no app state.
func (a *App) PreviewExtractColorsFromData(dataURL string, lightMode bool, mode string) ([16]string, error) {
	data, err := wallpaper.DecodeDataURL(dataURL, wallpaper.MaxDataURLBytes)
	if err != nil {
		return [16]string{}, err
	}
	img, release, err := wallpaper.DecodeImage(bytes.NewReader(data))
	if err != nil {
		return [16]string{}, fmt.Errorf("failed to decode image: %w", err)
	}
	defer release()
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
	a.replacePalette(palette)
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
	ThemeFileFields
}

// SyncState is called (debounced) by the frontend whenever the editor state
// changes. Uses SetAdjustedPalette so BasePalette from the last extraction
// is preserved as the "pristine" reference.
func (a *App) SyncState(req SyncStateRequest) error {
	if req.ExtendedColors != nil {
		a.state.ExtendedColors = req.ExtendedColors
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
	if req.NativeColors != nil {
		a.state.NativeColors = req.NativeColors
	}
	if req.AppOverrides != nil {
		a.state.AppOverrides = req.AppOverrides
	}
	if req.AdditionalImages != nil {
		a.state.AdditionalImages = req.AdditionalImages
	}
	// The request is the whole editor, so an absent field means that it has
	// none.
	a.state.Source, a.state.OtherMode, a.state.Look = req.Source, req.OtherMode, req.Look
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
	ThemeFileFields
}

// ApplyTheme processes all templates and applies the theme to the system.
func (a *App) ApplyTheme(req ApplyThemeRequest) (*theme.ApplyResult, error) {
	state := requestState(req)
	if err := checkWallpapers(state); err != nil {
		return nil, err
	}
	result, err := a.writer.ApplyTheme(state, req.Settings)
	nameSource(result, req.Source)
	return result, err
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
	ThemeFileFields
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

	state := requestState(ApplyThemeRequest{
		Palette:          req.Palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		AdditionalImages: req.AdditionalImages,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AppOverrides:     req.AppOverrides,
		ThemeFileFields:  req.ThemeFileFields,
	})
	if err := checkWallpapers(state); err != nil {
		return nil, err
	}

	targetDir := filepath.Join(omarchy.UserThemesDir(), name)
	if !req.UpdateExisting && omarchy.ThemeExists(name) {
		return nil, fmt.Errorf("Omarchy theme %q already exists", name)
	}
	if _, err := os.Stat(targetDir); err == nil {
		if !req.UpdateExisting {
			return nil, fmt.Errorf("theme folder %q already exists", name)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("check theme folder: %w", err)
	}
	result, err := a.writer.SaveAndApplyOmarchyTheme(state, req.Settings, name)
	nameSource(result, req.Source)
	return result, err
}

// ThemeFolderExists checks the Omarchy themes folder for a saved theme.
func (a *App) ThemeFolderExists(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if !theme.ValidOmarchyThemeName(name) {
		return false
	}
	info, err := os.Stat(filepath.Join(omarchy.UserThemesDir(), name))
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
		result[i] = map[string]interface{}{
			"name":      bp.Name,
			"filename":  bp.Filename,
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
		}
		addThemeFields(result[i], &bps[i])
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
	ThemeFileFields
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
		Source:       req.Source,
		OtherMode:    req.OtherMode,
		Look:         req.Look,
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
	_, err := a.loadBlueprint(name)
	return err
}

// loadBlueprint also returns what to say about the blueprint. The editor gets
// none of the pictures that are gone.
func (a *App) loadBlueprint(name string) (ThemeNotices, error) {
	bp, err := a.blueprints.FindByName(name)
	if err != nil {
		return ThemeNotices{}, err
	}
	if bp == nil {
		return ThemeNotices{}, fmt.Errorf("blueprint %q not found", name)
	}

	a.history.Push(*a.state)
	a.loadBlueprintState(bp)
	cli.DropGoneImages(a.state)
	return blueprintNotices(bp), nil
}

// loadBlueprintState replaces the current theme with the blueprint's.
func (a *App) loadBlueprintState(bp *blueprint.Blueprint) {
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
	a.state.Source, a.state.OtherMode, a.state.Look = bp.Source, bp.OtherMode, bp.Look
}

// ApplyBlueprint loads a blueprint by name and applies it as the active theme.
func (a *App) ApplyBlueprint(name string) (*theme.ApplyResult, error) {
	result, _, err := a.applyBlueprint(name)
	return result, err
}

// applyBlueprint also returns what the person who ran it has to know.
func (a *App) applyBlueprint(name string) (*theme.ApplyResult, []string, error) {
	bp, err := a.blueprints.FindByName(name)
	if err != nil {
		return nil, nil, err
	}
	if bp == nil {
		return nil, nil, fmt.Errorf("blueprint %q not found", name)
	}
	a.loadBlueprintState(bp)

	state := *a.state
	// A wallpaper that was downloaded again is not gone.
	gone := slices.DeleteFunc(bp.MissingFiles(), func(path string) bool {
		return path == bp.Palette.Wallpaper && state.WallpaperPath != ""
	})
	if bp.Source != nil || bp.OtherMode != nil {
		cli.DropGoneImages(&state)
	}
	if err := checkWallpapers(&state); err != nil {
		return nil, nil, err
	}
	settings := cli.ApplySettings(state.Source)
	notices := append(cli.BlueprintNotices(bp), cli.PlanNotices(&state, settings, "aether", false, gone...)...)
	result, err := a.writer.ApplyTheme(&state, settings)
	nameSource(result, bp.Source)
	return result, append(notices, cli.ResultNotices(result)...), err
}

// BlueprintExists checks whether a save under this name replaces a blueprint.
// A failed check returns false, and the save then reports the failure.
func (a *App) BlueprintExists(name string) bool {
	replaces, err := a.blueprints.Replaces(name)
	return err == nil && replaces
}

// DeleteBlueprint removes the blueprint in this file of the blueprints folder.
// The display name can be the same on 2 cards, so the app sends the filename.
func (a *App) DeleteBlueprint(filename string) error {
	return a.blueprints.DeleteFile(filename)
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
func (a *App) GetFavorites() ([]favorites.Favorite, error) {
	return a.favorites.List()
}

// SetFavorite adds or removes a favorite. The app sends the state that the user
// asked for, so a change from the command line can't reverse a click.
func (a *App) SetFavorite(path, favType string, data map[string]interface{}, favorite bool) error {
	return a.favorites.Set(path, favType, data, favorite)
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

	dir, err := a.openDirectoryDialog(application.OpenFileDialogOptions{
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

// OpenContainingFolder shows the folder of a file in the file manager. The
// Wails runtime cannot do this, because Browser.OpenURL refuses file:// links.
func (a *App) OpenContainingFolder(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("path must be absolute: %q", path)
	}
	dir := filepath.Dir(path)
	if info, err := os.Stat(dir); err != nil {
		return fmt.Errorf("open folder: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("not a folder: %s", dir)
	}
	return platform.RunAsync("xdg-open", dir)
}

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

const wallpaperFolderSetting = wallpaper.FolderSetting

// GetSettings reads saved app settings from ~/.config/aether/settings.json.
func (a *App) GetSettings() map[string]interface{} {
	config := readConfigJSON("settings.json")
	if config == nil {
		config = make(map[string]interface{})
	}
	config[wallpaperFolderSetting] = wallpaper.ResolveDir(config)
	return config
}

// SaveSettings writes app settings to ~/.config/aether/settings.json.
func (a *App) SaveSettings(config map[string]interface{}) error {
	return writeConfigJSON("settings.json", config)
}

// ChooseWallpaperFolder opens a native directory picker and saves the selected
// path as the local wallpaper library.
func (a *App) ChooseWallpaperFolder() (string, error) {
	defaultDir := wallpaper.ConfiguredDir()
	if info, err := os.Stat(defaultDir); err != nil || !info.IsDir() {
		defaultDir = platform.WallpaperDir()
		if err := platform.EnsureDir(defaultDir); err != nil {
			return "", fmt.Errorf("prepare default wallpaper directory: %w", err)
		}
	}

	dir, err := a.openDirectoryDialog(application.OpenFileDialogOptions{
		Title:                "Choose Wallpaper Folder",
		Directory:            defaultDir,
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

// SearchWallhaven searches wallhaven.cc for wallpapers. Each GUI page holds
// two API pages.
func (a *App) SearchWallhaven(params wallhaven.SearchParams) (*wallhaven.SearchResult, error) {
	return a.wallhaven.SearchBatch(params, 2)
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
	return wallpaper.ScanConfiguredDir()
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

	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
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

	// Encode the file into one buffer of the final size. A large photo then
	// is in memory once, not as file bytes, base64 and the joined string.
	prefix := "data:" + mime + ";base64,"
	var b strings.Builder
	b.Grow(len(prefix) + base64.StdEncoding.EncodedLen(int(info.Size())))
	b.WriteString(prefix)
	enc := base64.NewEncoder(base64.StdEncoding, &b)
	if _, err := io.Copy(enc, f); err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	if err := enc.Close(); err != nil {
		return "", fmt.Errorf("encode file: %w", err)
	}
	return b.String(), nil
}

// editSuffix is what SaveDataURLToFile adds to a wallpaper's name.
var editSuffix = regexp.MustCompile(`_filtered-[0-9a-f]{8}$`)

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

	// Save to cache dir with a name of its own for each edit. Blueprints and the
	// other mode's palette keep the path, so a later edit of the same wallpaper
	// must not replace the file.
	cacheDir := filepath.Join(platform.CacheDir(), "filtered")
	_ = platform.EnsureDir(cacheDir)

	baseName := strings.TrimSuffix(filepath.Base(originalPath), filepath.Ext(originalPath))
	baseName = editSuffix.ReplaceAllString(baseName, "") // an edit of an edit
	for len(baseName) > 200 {                            // a file name holds 255 bytes
		_, size := utf8.DecodeLastRuneInString(baseName)
		baseName = baseName[:len(baseName)-size]
	}
	sum := sha256.Sum256(decoded)
	outPath := filepath.Join(cacheDir, fmt.Sprintf("%s_filtered-%x%s", baseName, sum[:4], ext))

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
	path, err := a.saveFileDialog(application.SaveFileDialogOptions{
		Title:     "Save a copy",
		Directory: filepath.Dir(originalPath),
		Filename:  imageCopyName(dataURL, originalPath),
		Filters: []application.FileFilter{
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

// imageCopyName gives the default file name of a copy.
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
	path, err := a.openFileDialog(application.OpenFileDialogOptions{
		Title: "Select Wallpaper",
		Filters: []application.FileFilter{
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
// Takes the first file from the dropped list that opens as an image.
// Returns the file path if valid, error otherwise.
func (a *App) HandleDroppedFiles(paths []string) (string, error) {
	for _, path := range paths {
		if checkImage(path) == nil {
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
	Palette          []string                     `json:"palette"`
	WallpaperPath    string                       `json:"wallpaperPath"`
	WallpaperBlur    bool                         `json:"wallpaperBlur"`
	LightMode        bool                         `json:"lightMode"`
	AdditionalImages []string                     `json:"additionalImages"`
	ExtendedColors   map[string]string            `json:"extendedColors"`
	NativeColors     map[string]string            `json:"nativeColors"`
	InstallToOmarchy bool                         `json:"installToOmarchy"`
	AppOverrides     map[string]map[string]string `json:"appOverrides"`
	ThemeFileFields
}

// ExportTheme exports the current theme to a user-chosen directory.
func (a *App) ExportTheme(req ExportThemeRequest) (*theme.ApplyResult, error) {
	// Sanitize the user-typed name. Omarchy's menu chokes on spaces and
	// punctuation when selecting an entry, so the directory and symlink
	// names need to be a slug regardless of installToOmarchy — the
	// resulting export folder is also more portable that way.
	slug := omarchy.SlugifyThemeName(req.Name)
	if slug == "" {
		return nil, fmt.Errorf("theme name must contain letters or digits")
	}

	dir, err := a.openDirectoryDialog(application.OpenFileDialogOptions{
		Title: "Choose Export Directory",
	})
	if err != nil || dir == "" {
		return nil, fmt.Errorf("export cancelled")
	}
	return a.exportThemeTo(req, dir)
}

// exportThemeTo writes the export to dir. It runs no custom app and starts no
// post-apply.sh script.
func (a *App) exportThemeTo(req ExportThemeRequest, dir string) (*theme.ApplyResult, error) {
	slug := omarchy.SlugifyThemeName(req.Name)
	if slug == "" {
		return nil, fmt.Errorf("theme name must contain letters or digits")
	}
	linkPath := ""
	if req.InstallToOmarchy {
		if omarchy.ThemeExists(slug) {
			return nil, fmt.Errorf("Omarchy theme %q already exists", slug)
		}
		linkPath = filepath.Join(platform.OmarchyThemesDir(), slug)
		if _, err := os.Lstat(linkPath); err == nil {
			return nil, fmt.Errorf("Omarchy theme %q already exists", slug)
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("inspect Omarchy theme %q: %w", slug, err)
		}
	}

	// Build theme state from the frontend's current palette
	state := requestState(ApplyThemeRequest{
		Palette:          req.Palette,
		WallpaperPath:    req.WallpaperPath,
		WallpaperBlur:    req.WallpaperBlur,
		LightMode:        req.LightMode,
		AdditionalImages: req.AdditionalImages,
		ExtendedColors:   req.ExtendedColors,
		NativeColors:     req.NativeColors,
		AppOverrides:     req.AppOverrides,
		ThemeFileFields:  req.ThemeFileFields,
	})
	if err := checkWallpapers(state); err != nil {
		return nil, err
	}

	// An export holds every app that the bundle can carry.
	settings := theme.DefaultApplySettings()

	exportDir := filepath.Join(dir, "omarchy-"+slug+"-theme")
	result, err := a.writer.ExportOmarchyTheme(state, settings, exportDir)
	if err != nil {
		return nil, fmt.Errorf("export failed: %w", err)
	}

	if req.InstallToOmarchy {
		if err := platform.EnsureDir(filepath.Dir(linkPath)); err != nil {
			return nil, fmt.Errorf("create Omarchy themes directory: %w", err)
		}
		if err := os.Symlink(exportDir, linkPath); err != nil {
			return nil, fmt.Errorf("install Omarchy theme: %w", err)
		}
		log.Printf("Installed as Omarchy theme: %s -> %s", linkPath, exportDir)
	}

	return result, nil
}

// ImportResult is returned by ImportFileDialog with the imported colors.
type ImportResult struct {
	Colors           []string          `json:"colors"`
	ExtendedColors   map[string]string `json:"extendedColors"`
	NativeColors     map[string]string `json:"nativeColors"`
	Name             string            `json:"name"`
	Path             string            `json:"path"`
	WallpaperPath    string            `json:"wallpaperPath"`
	WallpaperBlur    bool              `json:"wallpaperBlur"`
	LightMode        bool              `json:"lightMode"`
	AdditionalImages []string          `json:"additionalImages,omitempty"`
	// A blueprint replaces these. A color import leaves them out, as the open
	// theme keeps its own.
	ThemeFileFields
	ThemeNotices
}

// ImportFileDialog opens a file dialog for importing a theme file.
// fileType: "base16", "toml", or "blueprint"
// Returns the imported colors so the frontend can update its store.
func (a *App) ImportFileDialog(fileType string) (*ImportResult, error) {
	var filters []application.FileFilter
	var title string

	switch fileType {
	case "base16":
		title = "Import Base16 Scheme"
		filters = []application.FileFilter{
			{DisplayName: "YAML Files", Pattern: "*.yaml"},
			{DisplayName: "YML Files", Pattern: "*.yml"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	case "toml":
		title = "Import Colors TOML"
		filters = []application.FileFilter{
			{DisplayName: "TOML Files", Pattern: "*.toml"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	case "blueprint":
		title = "Import Blueprint"
		filters = []application.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
			{DisplayName: "All Files", Pattern: "*"},
		}
	default:
		return nil, fmt.Errorf("unknown file type: %s", fileType)
	}

	path, err := a.openFileDialog(application.OpenFileDialogOptions{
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
		bp, err = blueprint.ImportColorsTomlMode(path, modeName(a.state.LightMode))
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

	fromThemeToml, replaces := bp.FromThemeToml, fileType == "blueprint"
	if replaces {
		// The Library copy is read as any later load reads it.
		if bp, err = a.blueprints.LoadFile(savedPath); err != nil {
			return nil, fmt.Errorf("load the imported blueprint: %w", err)
		}
	}

	var palette [16]string
	for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
		palette[i] = bp.Palette.Colors[i]
	}
	a.history.Push(*a.state)
	a.state.ExtendedColors = bp.Palette.ExtendedColors
	a.state.NativeColors = bp.Palette.NativeColors
	a.state.SetPalette(palette)
	wallpaperPath := a.resolveWallpaper(bp.Palette)
	if replaces || wallpaperPath != "" {
		a.state.WallpaperPath = wallpaperPath
		a.state.WallpaperBlur = bp.Palette.WallpaperBlur
	}
	var files ThemeFileFields
	var notices ThemeNotices
	var additional []string
	if replaces {
		notices = blueprintNotices(bp)
		a.state.Source, a.state.OtherMode, a.state.Look = bp.Source, bp.OtherMode, bp.Look
		files = stateFields(a.state)
		if bp.Source != nil || bp.OtherMode != nil {
			additional = bp.Palette.AdditionalImages
			a.state.AdditionalImages = additional
		}
	}
	// With two palettes the mode is the palette's place, which a color import
	// does not move.
	if replaces || a.state.OtherMode == nil {
		a.state.LightMode = bp.Palette.LightMode
	}

	notices.FromThemeToml = fromThemeToml
	log.Printf("[import] success: %s (%d colors)", bp.Name, len(bp.Palette.Colors))
	return &ImportResult{
		Colors:         palette[:],
		ExtendedColors: bp.Palette.ExtendedColors,
		NativeColors:   bp.Palette.NativeColors,
		Name:           bp.Name,
		Path:           savedPath,
		WallpaperPath:  wallpaperPath,
		WallpaperBlur:  bp.Palette.WallpaperBlur,
		LightMode:      a.state.LightMode,

		AdditionalImages: additional,
		ThemeFileFields:  files,
		ThemeNotices:     notices,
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
		if !theme.SupportsOmarchyOverride(appName) {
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
			sort.Strings(colors)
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
		if mode == "" || mode == "auto" {
			mode = "normal"
		}
		lightMode := a.state.LightMode
		if req.LightMode != nil {
			lightMode = *req.LightMode
		}
		// With two palettes, the other mode is the other palette.
		if other := a.state.OtherMode; other != nil && other.LightMode == lightMode && a.state.LightMode != lightMode {
			a.showOtherPalette(a.state)
		}
		if _, err := a.ExtractColors(req.Path, lightMode, mode); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitEditorChange("extract")
		return a.ipcStatus()

	case "set-color":
		if len(req.Value) != 7 || !color.IsHexColor(req.Value) {
			return ipc.Response{OK: false, Error: "set-color requires a six-digit hex color"}
		}
		if req.Index < 0 || req.Index > 15 {
			return ipc.Response{OK: false, Error: "index must be 0-15"}
		}
		// Keep an automatic selection pair attached to the palette anchors.
		ext := a.state.ExtendedColors
		if ext["selection_foreground"] == a.state.Palette[idxBlack] && ext["selection_background"] == a.state.Palette[idxWhite] {
			switch req.Index {
			case idxBlack:
				ext["selection_foreground"] = req.Value
			case idxWhite:
				ext["selection_background"] = req.Value
			}
		}
		a.state.SetColor(req.Index, req.Value)
		a.state.BasePalette[req.Index] = req.Value
		a.emitEditorChange("set-color")
		return a.ipcStatus()

	case "set-palette":
		if len(req.Palette) != 16 {
			return ipc.Response{OK: false, Error: "palette requires 16 colors"}
		}
		for i, hex := range req.Palette {
			if len(hex) != 7 || !color.IsHexColor(hex) {
				return ipc.Response{OK: false, Error: fmt.Sprintf("color %d must be a six-digit hex color", i)}
			}
		}
		var p [16]string
		copy(p[:], req.Palette)
		a.replacePalette(p)
		a.emitIPCStateChanged()
		return a.ipcStatus()

	case "adjust":
		adj := a.buildAdjustments(req)
		adjusted := a.AdjustPaletteColors(a.state.BasePalette[:], adj)
		var p [16]string
		copy(p[:], adjusted)
		a.state.SetAdjustedPalette(p)
		a.state.Adjustments = adj
		a.emitEditorChange("adjust")
		return a.ipcStatus()

	case "set-mode":
		if req.Mode == "" {
			return ipc.Response{OK: false, Error: "set-mode requires a mode"}
		}
		a.SetExtractionMode(req.Mode)
		a.emitIPCStateChanged()
		return ipc.Response{OK: true, Mode: req.Mode}

	case "apply":
		request := ApplyThemeRequest{
			Palette:          a.state.Palette[:],
			WallpaperPath:    a.state.WallpaperPath,
			WallpaperBlur:    a.state.WallpaperBlur,
			LightMode:        a.state.LightMode,
			AdditionalImages: a.state.AdditionalImages,
			ExtendedColors:   a.state.ExtendedColors,
			NativeColors:     a.state.NativeColors,
			Settings:         cli.ApplySettings(a.state.Source),
			AppOverrides:     a.state.AppOverrides,
			ThemeFileFields:  stateFields(a.state),
		}
		notices := cli.PlanNotices(requestState(request), request.Settings, "aether", false)
		result, err := a.ApplyTheme(request)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error(), Notices: notices}
		}
		return ipc.Response{OK: result.Success, Notices: append(notices, cli.ResultNotices(result)...)}

	case "toggle-light-mode":
		// A theme with two palettes shows the other one. It swaps no colors.
		if other := a.state.OtherMode; other != nil && other.LightMode != a.state.LightMode {
			a.showOtherPalette(a.state)
		} else {
			a.state.LightMode = !a.state.LightMode
		}
		a.emitIPCStateChanged()
		lm := a.state.LightMode
		return ipc.Response{OK: true, LightMode: &lm}

	case "load-blueprint":
		if req.Name == "" {
			return ipc.Response{OK: false, Error: "load-blueprint requires a name"}
		}
		notices, err := a.loadBlueprint(req.Name)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		a.emitThemeReplaced(notices)
		response := a.ipcStatus()
		if len(notices.LookLeftOut) > 0 || notices.SourceDamaged {
			response.Notices = cli.BlueprintNotices(&blueprint.Blueprint{LookLeftOut: notices.LookLeftOut, SourceDamaged: notices.SourceDamaged})
		}
		if len(notices.Missing) > 0 {
			response.Notices = append(response.Notices, cli.GoneNotice(notices.Missing))
		}
		return response

	case "apply-blueprint":
		if req.Name == "" {
			return ipc.Response{OK: false, Error: "apply-blueprint requires a name"}
		}
		result, notices, err := a.applyBlueprint(req.Name)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error(), Notices: notices}
		}
		return ipc.Response{OK: result.Success, Notices: notices}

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

	case "open-image":
		if !filepath.IsAbs(req.Path) {
			return ipc.Response{OK: false, Error: "open-image requires an absolute path"}
		}
		if err := checkImage(req.Path); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		// The frontend opens the image, the same way as a file drop.
		a.queueOpenImage(req.Path)
		a.focusWindow()
		return ipc.Response{OK: true}

	case "focus":
		a.focusWindow()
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
	a.emitEditorChange("")
}

// emitThemeReplaced tells the frontend that another theme took over, with its
// source, other palette and settings. The frontend drops the ones it holds when
// an event has any of the three.
func (a *App) emitThemeReplaced(notices ThemeNotices) {
	if a.state.Source != nil {
		details := (&blueprint.Blueprint{Source: a.state.Source}).ThemeDetails()
		notices.KeptSections, notices.TerminalBlur, notices.HasFrame = details.KeptSections, details.TerminalBlur, details.HasFrame
	}
	fields := stateFields(a.state)
	// An empty set of settings says "replaced" for a theme with none of them.
	// With a source it would clear the source's settings.
	if fields.Source == nil && fields.Look == nil {
		fields.Look = &omarchy.LookSettings{
			Both: map[string]omarchy.LookValue{}, Light: map[string]omarchy.LookValue{}, Dark: map[string]omarchy.LookValue{},
		}
	}
	a.emitState("", fields, notices.fields())
}

func (a *App) emitEditorChange(origin string) {
	a.emitState(origin, ThemeFileFields{}, nil)
}

func (a *App) emitState(origin string, files ThemeFileFields, notices map[string]interface{}) {
	if a.ctx == nil {
		return
	}
	payload := map[string]interface{}{
		"origin":           origin,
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
	}
	if files.Source != nil {
		payload["source"] = files.Source
	}
	if files.OtherMode != nil {
		payload["otherMode"] = files.OtherMode
	}
	if files.Look != nil {
		payload["look"] = files.Look
	}
	maps.Copy(payload, notices)
	events.Emit("ipc-state-changed", payload)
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
