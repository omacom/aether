package theme

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
)

// templateAppNameMap maps template file names to standardised app names,
// used for per-app override lookups.
var templateAppNameMap = map[string]string{
	"alacritty.toml":    "alacritty",
	"aether.zed.json":   "zed",
	"btop.theme":        "btop",
	"chromium.theme":    "chromium",
	"foot.ini":          "foot",
	"ghostty.conf":      "ghostty",
	"hyprland.conf":     "hyprland",
	"hyprlock.conf":     "hyprlock",
	"kitty.conf":        "kitty",
	"mako.ini":          "mako",
	"neovim.lua":        "neovim",
	"swayosd.css":       "swayosd",
	"walker.css":        "walker",
	"waybar.css":        "waybar",
	"wofi.css":          "wofi",
	"vencord.theme.css": "vencord",
	"warp.yaml":         "warp",
	"colors.toml":       "colors",
}

// omarchyThemeFiles are files the current Omarchy theme loader consumes
// directly. Omarchy generates the other application files.
var omarchyThemeFiles = map[string]bool{
	"alacritty.toml": true,
	"btop.theme":     true,
	"chromium.theme": true,
	"foot.ini":       true,
	"ghostty.conf":   true,
	"kitty.conf":     true,
	"neovim.lua":     true,
	"vscode.json":    true,
}

// SupportsOmarchyOverride reports whether Omarchy consumes Aether's per-theme
// file for an application.
func SupportsOmarchyOverride(app string) bool {
	return omarchy.SupportsThemeOverride(app)
}

// getAppNameFromFileName returns the app name for a given template file name.
func getAppNameFromFileName(fileName string) string {
	if name, ok := templateAppNameMap[fileName]; ok {
		return name
	}
	parts := strings.SplitN(fileName, ".", 2)
	return parts[0]
}

// GetAppNameFromFileName is the exported variant of getAppNameFromFileName.
func GetAppNameFromFileName(fileName string) string {
	return getAppNameFromFileName(fileName)
}

// Settings holds the toggles that control which optional templates are
// processed and applied.
type Settings struct {
	IncludeZed           bool            `json:"includeZed"`
	IncludeVscode        bool            `json:"includeVscode"`
	IncludeNeovim        bool            `json:"includeNeovim"`
	SelectedNeovimConfig string          `json:"selectedNeovimConfig"`
	IncludedApps         map[string]bool `json:"includedApps,omitempty"`
	ExcludedApps         map[string]bool `json:"excludedApps,omitempty"`
}

// includesApp supports explicit opt-in targets while preserving callers that
// still use the legacy special flags and exclusion map.
func (s Settings) includesApp(app string) bool {
	if s.IncludedApps != nil {
		return s.IncludedApps[app]
	}
	if s.ExcludedApps[app] {
		return false
	}

	switch app {
	case "zed":
		return s.IncludeZed
	case "vscode":
		return s.IncludeVscode
	case "neovim":
		return s.IncludeNeovim
	default:
		return !s.ExcludedApps[app]
	}
}

// DefaultApplySettings returns the same defaults `aether --generate` uses.
// Use this anywhere the user is applying a theme without picking per-app
// toggles explicitly so a bare `Settings{}` does not silently drop editor
// integrations from the output.
func DefaultApplySettings() Settings {
	return Settings{
		IncludeZed:    true,
		IncludeVscode: true,
		IncludeNeovim: true,
	}
}

// ApplyResult is returned by ApplyTheme with the outcome of theme application.
type ApplyResult struct {
	Success   bool   `json:"success"`
	IsOmarchy bool   `json:"isOmarchy"`
	ThemePath string `json:"themePath"`
	// Source is the theme as it was written, when it has a theme.toml. The
	// editor's next write starts from it.
	Source *ThemeSource `json:"source,omitempty"`
	// Reason is ReasonCheckFailed when Omarchy did not read the new theme.toml
	// as written, and the theme got colors.toml alone.
	Reason string `json:"reason,omitempty"`
	// Unusable are the additional images that the write left out, because they
	// are no picture or video.
	Unusable []string `json:"unusable,omitempty"`
}

// Writer processes templates from an embed.FS and generates theme files.
type Writer struct {
	templatesFS  embed.FS
	templatesDir string // root directory name inside the embed.FS (e.g. "templates")
}

// NewWriter creates a Writer that reads templates from the given embed.FS.
// dir is the root directory name inside the FS (typically "templates").
func NewWriter(fsys embed.FS, dir string) *Writer {
	return &Writer{
		templatesFS:  fsys,
		templatesDir: dir,
	}
}

// prepareThemeDir stages all media before replacing the backgrounds subdir.
// Returns the wallpaper destination path.
// If no wallpaper or additional images are provided, existing backgrounds are preserved.
func prepareThemeDir(targetDir string, state *ThemeState) (string, error) {
	bgDir := filepath.Join(targetDir, "backgrounds")
	if err := platform.EnsureDir(bgDir); err != nil {
		return "", fmt.Errorf("create theme backgrounds directory: %w", err)
	}
	// Remove Aether-owned output left by versions that supported GTK styling.
	if err := removeLegacyGTKStylesheet(filepath.Join(targetDir, "gtk.css")); err != nil {
		return "", err
	}

	if state.WallpaperPath == "" && state.OriginalWallpaperPath == "" && len(state.AdditionalImages) == 0 {
		return "", nil
	}

	mediaDir, err := os.MkdirTemp(targetDir, ".backgrounds-")
	if err != nil {
		return "", fmt.Errorf("stage theme backgrounds: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			if err := os.RemoveAll(mediaDir); err != nil {
				log.Printf("Warning: could not remove background staging directory %s: %v", mediaDir, err)
			}
		}
	}()
	staging := filepath.Join(mediaDir, "backgrounds")
	if err := platform.EnsureDir(staging); err != nil {
		return "", fmt.Errorf("stage theme backgrounds: %w", err)
	}

	// Sources may be inside the live backgrounds directory, including symlinks.
	sources := append([]string{state.WallpaperPath}, state.AdditionalImages...)
	if original := state.OriginalWallpaperPath; original != "" && original != state.WallpaperPath {
		found := false
		for _, source := range sources {
			if source == original {
				found = true
				break
			}
		}
		if !found {
			sources = append(sources, original)
		}
	}
	seen := make(map[string]string, len(sources))
	for i, src := range sources {
		if i == 0 && src == "" {
			continue
		}
		name := filepath.Base(src)
		if previous, ok := seen[name]; ok {
			// A repeated path is the same file, so stage it once.
			if previous == src {
				continue
			}
			return "", fmt.Errorf("background basename collision %q: %q and %q", name, previous, src)
		}
		seen[name] = src
		if err := copyWallpaper(src, filepath.Join(staging, name)); err != nil {
			if i == 0 {
				return "", fmt.Errorf("copy wallpaper %q: %w", src, err)
			}
			return "", fmt.Errorf("copy additional image %d %q: %w", i, src, err)
		}
	}
	if err := preserveThemeMedia(targetDir, mediaDir, false, false); err != nil {
		return "", err
	}

	// The user's backgrounds folder is a link: it stays one. Done before the
	// swap, while a relative link still leads to the same place.
	if isSymlink(bgDir) {
		if _, err := keepLink(bgDir, staging, ""); err != nil {
			return "", fmt.Errorf("keep the backgrounds link: %w", err)
		}
	}

	backup := filepath.Join(mediaDir, "previous")
	if err := os.Rename(bgDir, backup); err != nil {
		return "", fmt.Errorf("backup theme backgrounds: %w", err)
	}
	if err := os.Rename(staging, bgDir); err != nil {
		if restoreErr := os.Rename(backup, bgDir); restoreErr != nil {
			cleanup = false // Keep the only remaining copy available for recovery.
			return "", fmt.Errorf("install theme backgrounds: %w; restore backgrounds from %s: %v", err, backup, restoreErr)
		}
		return "", fmt.Errorf("install theme backgrounds: %w", err)
	}
	wallpaperDest := ""
	if state.WallpaperPath != "" {
		wallpaperDest = filepath.Join(bgDir, filepath.Base(state.WallpaperPath))
	}
	return wallpaperDest, nil
}

// processOmarchyV4Templates renders the files Omarchy v4 reads directly from
// a theme directory. Other application configs are generated by Omarchy.
func (w *Writer) processOmarchyV4Templates(
	themeDir string,
	variables map[string]string,
	settings Settings,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	if err := w.processTemplate(
		"colors.v4.toml",
		filepath.Join(themeDir, "colors.toml"),
		variables,
		appOverrides,
		globalOverrides,
	); err != nil {
		return err
	}

	names, err := template.ListTemplates(w.templatesFS, w.templatesDir)
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}
	for _, fileName := range names {
		if fileName == "copy.json" || fileName == "colors.toml" || fileName == "colors.v4.toml" {
			continue
		}

		if !omarchyThemeFiles[fileName] {
			continue
		}

		appName := getAppNameFromFileName(fileName)
		include := len(appOverrides[appName]) > 0
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" {
			include = true
		}
		if !include {
			continue
		}

		outputPath := filepath.Join(themeDir, fileName)
		if fileName == "vscode.json" {
			if err := w.processOmarchyV4VSCodeTheme(themeDir, variables, appOverrides, globalOverrides); err != nil {
				return err
			}
			continue
		}
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" && len(appOverrides[appName]) == 0 {
			if err := platform.WriteText(outputPath, settings.SelectedNeovimConfig); err != nil {
				return fmt.Errorf("write custom neovim.lua: %w", err)
			}
			continue
		}
		if err := w.processTemplate(fileName, outputPath, variables, appOverrides, globalOverrides); err != nil {
			return err
		}
	}
	return nil
}

// GenerateOmarchyV4Only atomically writes an Aether-managed native Omarchy
// theme. Existing foreign themes are never overwritten.
func (w *Writer) GenerateOmarchyV4Only(state *ThemeState, settings Settings, outputPath string) error {
	_, err := w.ExportOmarchyTheme(state, settings, outputPath)
	return err
}

// ExportOmarchyTheme is GenerateOmarchyV4Only with the result of the write, so
// that the caller can say what Reason says.
func (w *Writer) ExportOmarchyTheme(state *ThemeState, settings Settings, outputPath string) (*ApplyResult, error) {
	res, err := w.generateOmarchyTheme(state, settings, outputPath, "", true)
	if err != nil {
		return nil, err
	}
	return &ApplyResult{Success: true, IsOmarchy: true, ThemePath: outputPath, Source: res.source, Reason: res.reason, Unusable: res.unusable}, nil
}

// omarchyGenResult is the result of generateOmarchyTheme.
type omarchyGenResult struct {
	customApps []template.CustomApp // custom apps that rendered, set only when activateName is set
	customErr  error                // joined render errors of the other custom apps
	source     *ThemeSource         // the theme.toml theme as written
	reason     string
	unusable   []string
}

// activateNativeTheme writes the bundle, renders the custom apps, activates the
// theme and, only after a successful activation, starts the post-apply.sh scripts.
func (w *Writer) activateNativeTheme(state *ThemeState, settings Settings, outputPath, name string) (*ApplyResult, error) {
	res, err := w.generateOmarchyTheme(state, settings, outputPath, name, false)
	if err != nil {
		return nil, err
	}
	result := &ApplyResult{Success: true, IsOmarchy: true, ThemePath: outputPath, Source: res.source, Reason: res.reason, Unusable: res.unusable}
	hookErr := template.StartPostApplyHooks(res.customApps)
	if errs := errors.Join(res.customErr, hookErr); errs != nil {
		result.Success = false
		return result, fmt.Errorf("process custom apps: %w", errs)
	}
	return result, nil
}

// generateOmarchyTheme writes the theme. When activateName is not empty, it
// renders the custom apps just before the bundle replaces the old one and then
// activates the theme. It starts no post-apply.sh script.
func (w *Writer) generateOmarchyTheme(state *ThemeState, settings Settings, outputPath, activateName string, export bool) (omarchyGenResult, error) {
	var res omarchyGenResult
	err := w.writeOmarchyTheme(state, settings, outputPath, activateName, export, &res)
	return res, err
}

// writeOmarchyTheme writes the theme. A theme.toml is added to what colors.toml
// output makes, when PlanThemeOutput says so.
func (w *Writer) writeOmarchyTheme(state *ThemeState, settings Settings, outputPath, activateName string, export bool, res *omarchyGenResult) error {
	if filepath.Dir(outputPath) == platform.OmarchyThemesDir() {
		recoverThemesDir(platform.OmarchyThemesDir())
	}
	original := state
	state, leftOut, linksOut, unusable := screenWallpapers(state)
	state, err := materializeWallpaper(state)
	if err != nil {
		return err
	}
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		return err
	}
	if err := omarchy.ValidateNativeColors(state.NativeColors); err != nil {
		return err
	}
	for app, overrides := range state.AppOverrides {
		if len(overrides) > 0 && !omarchy.SupportsThemeOverride(app) {
			return fmt.Errorf("%s overrides are not supported by native Omarchy themes", app)
		}
	}

	requested := state
	plan, err := planWrite(state, settings, outputPath, export)
	if err != nil {
		return err
	}
	// The plan reads the screened state, which no longer has these.
	for _, rel := range leftOut {
		if !slices.Contains(plan.LeftOut, rel) {
			plan.LeftOut = append(plan.LeftOut, rel)
		}
	}
	for _, rel := range linksOut {
		if !slices.Contains(plan.LinksLeftOut, rel) {
			plan.LinksLeftOut = append(plan.LinksLeftOut, rel)
		}
	}

	// Asked before the write replaces the folder.
	if !export {
		unusable = plan.dropKept(original, filepath.Clean(outputPath), unusable)
	}
	res.unusable = unusable

	parent := filepath.Dir(outputPath)
	if err := platform.EnsureDir(parent); err != nil {
		return fmt.Errorf("create Omarchy themes directory: %w", err)
	}
	if err := ensureReplaceableTheme(outputPath); err != nil {
		return err
	}

	staging, err := os.MkdirTemp(parent, leftoverDirPattern(outputPath, "aether"))
	if err != nil {
		return fmt.Errorf("create Omarchy theme staging directory: %w", err)
	}
	defer os.RemoveAll(staging)

	isAether := filepath.Clean(outputPath) == filepath.Clean(platform.OmarchyThemeDir())
	previous, err := openPreviousTheme(outputPath)
	if err != nil {
		return err
	}
	perMode := plan.Format == FormatThemeToml && plan.twoModes
	shownState := state
	if perMode {
		bare := *state
		bare.WallpaperPath, bare.OriginalWallpaperPath, bare.AdditionalImages = "", "", nil
		shownState = &bare
	}
	wallpaperPath, err := prepareThemeDir(staging, shownState)
	if err != nil {
		return err
	}
	noWallpapers := state.WallpaperPath == "" && len(state.AdditionalImages) == 0 &&
		(state.OtherMode == nil || state.OtherMode.WallpaperPath == "" && len(state.OtherMode.AdditionalImages) == 0)
	if err := preserveThemeMedia(outputPath, staging, noWallpapers, isAether); err != nil {
		return err
	}
	if plan.Format == FormatThemeToml {
		if err := removeModeImages(staging); err != nil {
			return err
		}
	}
	// placed are the wallpapers that went into staging from somewhere else than
	// their own place.
	var placed []string
	if perMode {
		inPlace := ""
		if !isAether {
			inPlace = outputPath
		}
		main, sources, err := plan.stageModeWallpapers(state, staging, inPlace)
		if err != nil {
			return err
		}
		placed = sources
		if main != "" {
			wallpaperPath = filepath.Join(staging, filepath.FromSlash(main))
		}
	}
	err = w.processOmarchyV4Templates(staging, variables, settings, state.AppOverrides, state.ExtendedColors)
	if err != nil {
		return err
	}
	if err := appendNativeColors(filepath.Join(staging, "colors.toml"), state.NativeColors); err != nil {
		return err
	}
	if wallpaperPath != "" {
		if err := writeThemePreview(staging, wallpaperPath); err != nil {
			return err
		}
	}
	edited := false
	if plan.source != nil && !plan.supported {
		text, err := plan.editSource(state)
		if err != nil {
			return err
		}
		edited = text != plan.source.toml
	}
	added, err := w.addSourceFiles(plan, staging, previous, edited)
	if err != nil {
		return err
	}
	text := ""
	if plan.Format == FormatThemeToml {
		if text, err = w.writeThemeToml(plan, state, settings, staging); err != nil {
			return err
		}
	}
	// The record must be taken before the foreign files join staging.
	record, err := previous.recordOf(staging, added)
	if err != nil {
		return err
	}
	// Omarchy would read a theme.toml of the user's instead of the colors.toml.
	dropThemeToml := plan.supported && plan.Format != FormatThemeToml
	if err := previous.carryOver(staging, isAether, dropThemeToml, placed); err != nil {
		return err
	}
	// Reads the folders on disk, so it runs once staging is in place.
	saved := func() {
		if text != "" {
			res.source = writtenSource(requested, outputPath, text, added, plan.LeftOut, plan.LinksLeftOut)
		}
		saveThemeRecord(outputPath, record)
	}
	res.reason = ""
	if plan.Reason == ReasonCheckFailed {
		res.reason = plan.Reason
	}
	if err := omarchy.MarkManagedTheme(staging); err != nil {
		return fmt.Errorf("mark Omarchy theme as Aether-managed: %w", err)
	}
	if activateName == "" {
		if err := replaceThemeDir(staging, outputPath, nil); err != nil {
			return err
		}
		saved()
		return nil
	}

	wallpaperDest := ""
	if wallpaperPath != "" {
		relative, err := filepath.Rel(staging, wallpaperPath)
		if err != nil {
			return err
		}
		wallpaperDest = filepath.Join(outputPath, relative)
	}
	var options omarchy.ActivateOptions
	// The light/dark choice is shown to the user only by a theme with both.
	if plan.supported && text != "" && plan.twoModes {
		options.Mode = plan.shown
	}
	activationFailed := false
	err = omarchy.ActivateThemeWithOptions(activateName, wallpaperDest, options, func(activate func() error) error {
		res.customApps, res.customErr = template.RenderCustomApps(platform.ThemeDir(), variables)
		return replaceThemeDir(staging, outputPath, func() error {
			err := activate()
			activationFailed = err != nil
			return err
		})
	})
	if err == nil {
		saved()
		return nil
	}
	if text != "" && activationFailed {
		return fmt.Errorf("%w: %w", &omarchy.ThemeFileError{Code: omarchy.ErrActivation}, err)
	}
	return err
}

// ApplyTheme writes the native Omarchy theme bundle and activates it through
// the Omarchy CLI.
func (w *Writer) ApplyTheme(state *ThemeState, settings Settings) (*ApplyResult, error) {
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	themeDir := platform.OmarchyThemeDir()
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		return &ApplyResult{Success: false, IsOmarchy: true, ThemePath: themeDir}, err
	}
	if err := RetireLegacyGTKStylesheets(); err != nil {
		log.Printf("Warning: legacy GTK stylesheet cleanup failed: %v", err)
	}

	result, err := w.activateNativeTheme(state, settings, themeDir, "aether")
	if result == nil {
		result = &ApplyResult{Success: false, IsOmarchy: true, ThemePath: themeDir}
	}
	return result, err
}

// GenerateOnly generates theme files to the specified output path without
// applying them (no symlinks, no service restarts, no omarchy activation).
func (w *Writer) GenerateOnly(state *ThemeState, settings Settings, outputPath string) error {
	state, _, _, _ = screenWallpapers(state)
	state, err := materializeWallpaper(state)
	if err != nil {
		return err
	}
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, state.AppOverrides); err != nil {
		return err
	}
	targetDir := outputPath
	if targetDir == "" {
		targetDir = platform.ThemeDir()
	}
	if err := platform.EnsureDir(targetDir); err != nil {
		return fmt.Errorf("create theme output directory: %w", err)
	}
	if err := w.removeThemeLinks(targetDir); err != nil {
		return fmt.Errorf("remove links that leave the theme: %w", err)
	}

	if _, err := prepareThemeDir(targetDir, state); err != nil {
		return err
	}

	if err := w.processTemplates(variables, targetDir, settings, state.AppOverrides, state.ExtendedColors); err != nil {
		return err
	}

	// Generate VSCode extension into the export directory
	vscodeDir := filepath.Join(targetDir, "vscode-extension")
	if settings.includesApp("vscode") || len(state.AppOverrides["vscode"]) > 0 {
		if err := processVSCodeExtension(w.templatesFS, w.templatesDir, vscodeDir, variables); err != nil {
			return fmt.Errorf("export VSCode extension: %w", err)
		}
	} else if err := os.RemoveAll(vscodeDir); err != nil {
		return fmt.Errorf("remove stale VSCode extension: %w", err)
	}

	if err := HandleLightModeMarker(targetDir, state.LightMode); err != nil {
		return fmt.Errorf("update light mode marker: %w", err)
	}

	log.Printf("Theme files generated to: %s", targetDir)
	return nil
}

// removeThemeLinks clears the way for output that is written into a theme
// folder: a link there that leads out of the theme would be written through.
// Links of other output folders are the user's way to redirect a file.
func (w *Writer) removeThemeLinks(dir string) error {
	if _, _, ok := themeFileOf(filepath.Join(dir, "colors.toml")); !ok {
		return nil
	}
	names, err := template.ListTemplates(w.templatesFS, w.templatesDir)
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}
	for _, name := range append(names, "light.mode", "vscode-extension") {
		err := filepath.WalkDir(filepath.Join(dir, name), func(file string, entry fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil || entry.Type()&fs.ModeSymlink == 0 {
				return err
			}
			if _, out := wallpaperLink(file); out {
				return os.Remove(file)
			}
			// A link to nothing would make its target.
			if _, err := os.Stat(file); os.IsNotExist(err) {
				return os.Remove(file)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func validateTemplateInputs(variables map[string]string, appOverrides map[string]map[string]string) error {
	for key, value := range variables {
		switch key {
		case "mode", "theme_type":
			if value != "light" && value != "dark" {
				return fmt.Errorf("template variable %q has an invalid mode", key)
			}
		default:
			if !color.IsHexColor(value) {
				return fmt.Errorf("template variable %q is not a hex color", key)
			}
		}
	}
	for app, overrides := range appOverrides {
		for key, value := range overrides {
			if key == "mode" || key == "theme_type" || !color.IsHexColor(value) {
				return fmt.Errorf("%s override %q is not a hex color", app, key)
			}
		}
	}
	return nil
}

func ensureReplaceableTheme(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect Omarchy theme: %w", err)
	}
	if !info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("Omarchy theme path is not a directory: %s", path)
	}
	if omarchy.IsManagedThemeDir(path) {
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to replace unmanaged Omarchy theme %q", filepath.Base(path))
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("inspect Omarchy theme contents: %w", err)
	}
	if len(entries) == 0 {
		return nil
	}
	return fmt.Errorf("refusing to replace unmanaged Omarchy theme %q", filepath.Base(path))
}

// Subdirectories are user content, not flat generated backgrounds. Preserve
// them even when replacing media, without changing the old tree during staging.
// The "aether" theme leaves out the ones that belong to an earlier theme.
func preserveThemeMedia(existing, staging string, preserveFiles, isAether bool) error {
	if _, err := os.Stat(existing); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect existing theme: %w", err)
	}

	sourceBackgrounds := filepath.Join(existing, "backgrounds")
	// A hard link into a symlinked folder would tie the theme to files that
	// someone else can write.
	link := !isSymlink(existing)
	movedRoot := ""
	if !link {
		root, err := filepath.EvalSymlinks(existing)
		if err != nil {
			return fmt.Errorf("resolve existing theme: %w", err)
		}
		movedRoot = root
	}
	// A linked backgrounds folder stays where it is: its files are not read,
	// and the link itself is kept after this.
	var entries []os.DirEntry
	var err error
	if !isSymlink(sourceBackgrounds) {
		entries, err = os.ReadDir(sourceBackgrounds)
	} else {
		err = fs.ErrNotExist
	}
	if err == nil {
		targetBackgrounds := filepath.Join(staging, "backgrounds")
		if err := platform.EnsureDir(targetBackgrounds); err != nil {
			return err
		}
		for _, entry := range entries {
			source := filepath.Join(sourceBackgrounds, entry.Name())
			target := filepath.Join(targetBackgrounds, entry.Name())
			if entry.IsDir() {
				if isAether && stagedOnlyDirs[entry.Name()] {
					continue
				}
				if err := copyBackgroundDir(source, target, link); err != nil {
					return fmt.Errorf("preserve background directory %q: %w", entry.Name(), err)
				}
				continue
			}
			if !preserveFiles {
				continue
			}
			if err := preserveFile(source, target, link, movedRoot); err != nil {
				return fmt.Errorf("preserve Omarchy background %q: %w", entry.Name(), err)
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read existing backgrounds: %w", err)
	}
	if !preserveFiles {
		return nil
	}

	for _, name := range []string{"preview.png", "preview.jpg", "preview.jpeg", "preview.webp", "preview.gif", "preview.bmp"} {
		source := filepath.Join(existing, name)
		if _, err := os.Stat(source); err != nil {
			continue
		}
		if err := preserveFile(source, filepath.Join(staging, name), link, movedRoot); err != nil {
			return fmt.Errorf("preserve Omarchy preview: %w", err)
		}
		break
	}
	return nil
}

// preserveFile hard links a regular file where it can. A symlink stays a
// symlink: what it points to is never copied.
func preserveFile(source, target string, link bool, movedRoot string) error {
	if isSymlink(source) {
		if err := removeLink(target); err != nil {
			return err
		}
		return copyLink(source, target, movedRoot)
	}
	if link && os.Link(source, target) == nil {
		return nil
	}
	if err := removeLink(target); err != nil {
		return err
	}
	return platform.CopyFile(source, target)
}

func isSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func copyBackgroundDir(source, target string, link bool) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("background directory changed during staging: %s", source)
	}
	if err := os.Mkdir(target, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		src, dst := filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name())
		switch {
		case entry.IsDir():
			err = copyBackgroundDir(src, dst, link)
		default:
			err = linkOrCopy(src, dst, link)
		}
		if err != nil {
			return err
		}
	}
	return os.Chmod(target, info.Mode())
}

func appendNativeColors(colorsPath string, native map[string]string) error {
	if len(native) == 0 {
		return nil
	}
	data, err := os.ReadFile(colorsPath)
	if err != nil {
		return fmt.Errorf("read generated Omarchy colors: %w", err)
	}
	keys := make([]string, 0, len(native))
	for key := range native {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var content strings.Builder
	content.Grow(len(data) + len(keys)*32)
	content.Write(data)
	if len(data) > 0 && data[len(data)-1] != '\n' {
		content.WriteByte('\n')
	}
	content.WriteByte('\n')
	content.WriteString("# Preserved native Omarchy values.\n")
	for _, key := range keys {
		fmt.Fprintf(&content, "%s = %q\n", key, native[key])
	}
	if err := platform.WriteText(colorsPath, content.String()); err != nil {
		return fmt.Errorf("write native Omarchy colors: %w", err)
	}
	return nil
}

func writeThemePreview(themeDir, wallpaper string) error {
	ext := strings.ToLower(filepath.Ext(wallpaper))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp":
	default:
		ext = ".png"
	}
	preview := filepath.Join(themeDir, "preview"+ext)
	if err := removeLink(preview); err != nil {
		return err
	}
	if err := platform.CopyFile(wallpaper, preview); err != nil {
		return fmt.Errorf("write Omarchy theme preview: %w", err)
	}
	return nil
}

// replaceThemeDir keeps the backup until activation succeeds. On failure the
// bundle is restored before the caller restores Omarchy's background selection.
func replaceThemeDir(staging, target string, activate func() error) error {
	backup := ""
	restore := func(cause error) error {
		if backup != "" {
			if err := os.Rename(backup, target); err != nil {
				return fmt.Errorf("%w; restore backup from %s: %v", cause, backup, err)
			}
		}
		return cause
	}
	if _, err := os.Lstat(target); err == nil {
		backup, err = os.MkdirTemp(filepath.Dir(target), leftoverDirPattern(target, "backup"))
		if err != nil {
			return fmt.Errorf("reserve Omarchy theme backup: %w", err)
		}
		if err := os.Remove(backup); err != nil {
			return fmt.Errorf("prepare Omarchy theme backup: %w", err)
		}
		if err := os.Rename(target, backup); err != nil {
			return fmt.Errorf("backup Omarchy theme: %w", err)
		}
		if err := ensureReplaceableTheme(backup); err != nil {
			return restore(fmt.Errorf("Omarchy theme changed during generation: %w", err))
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect Omarchy theme target: %w", err)
	}
	if err := os.Rename(staging, target); err != nil {
		return restore(fmt.Errorf("install Omarchy theme: %w", err))
	}
	if activate != nil {
		if err := activate(); err != nil {
			if rollbackErr := os.Rename(target, staging); rollbackErr != nil {
				return fmt.Errorf("%w; move failed Omarchy theme aside (backup at %s): %v", err, backup, rollbackErr)
			}
			return restore(err)
		}
	}
	if backup != "" {
		if err := os.RemoveAll(backup); err != nil {
			log.Printf("Warning: could not remove Omarchy theme backup %s: %v", backup, err)
		}
	}
	return nil
}

// processTemplates reads each template from the embedded FS, applies variable
// substitution, and writes the result to outputDir. Certain templates are
// skipped based on settings.
func (w *Writer) processTemplates(
	variables map[string]string,
	outputDir string,
	settings Settings,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	names, err := template.ListTemplates(w.templatesFS, w.templatesDir)
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}

	for _, fileName := range names {
		// Skip copy.json (config file) and the Omarchy v4-only colors template.
		if fileName == "copy.json" || fileName == "colors.v4.toml" {
			continue
		}

		outputPath := filepath.Join(outputDir, fileName)
		appName := getAppNameFromFileName(fileName)
		if appName != "colors" && !settings.includesApp(appName) && len(appOverrides[appName]) == 0 {
			if err := os.Remove(outputPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("remove stale template %s: %w", fileName, err)
			}
			continue
		}

		// Handle neovim.lua with custom config selection
		if fileName == "neovim.lua" && settings.SelectedNeovimConfig != "" && len(appOverrides[appName]) == 0 {
			if err := platform.WriteText(outputPath, settings.SelectedNeovimConfig); err != nil {
				return fmt.Errorf("write custom neovim.lua: %w", err)
			} else {
				log.Printf("Applied selected Neovim theme to %s", outputPath)
			}
			continue
		}

		if err := w.processTemplate(fileName, outputPath, variables, appOverrides, globalOverrides); err != nil {
			return err
		}
	}
	return nil
}

// processTemplate reads a single template, applies variable substitution
// (including per-app overrides), and writes the result.
func (w *Writer) processTemplate(
	fileName string,
	outputPath string,
	variables map[string]string,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	// Check for custom override in ~/.config/aether/custom/ first
	content, isCustom := template.ReadCustomOverride(fileName)
	if !isCustom {
		var err error
		content, err = template.ReadTemplate(w.templatesFS, w.templatesDir, fileName)
		if err != nil {
			return fmt.Errorf("read template %s: %w", fileName, err)
		}
	}

	// Check for app-specific overrides
	appName := getAppNameFromFileName(fileName)
	overrides := appOverrides[appName]
	mergedVars := mergeTemplateVariables(variables, overrides, globalOverrides)
	if len(overrides) > 0 {
		log.Printf("Applied %d override(s) to %s", len(overrides), fileName)
	}

	processed := template.ProcessTemplate(content, mergedVars)

	if err := platform.WriteText(outputPath, processed); err != nil {
		return fmt.Errorf("write processed template %s: %w", fileName, err)
	}
	return nil
}

func (w *Writer) processOmarchyV4VSCodeTheme(
	themeDir string,
	variables map[string]string,
	appOverrides map[string]map[string]string,
	globalOverrides map[string]string,
) error {
	templatePath := path.Join(w.templatesDir, "vscode-extension/themes/aether-color-theme.json")
	content, err := fs.ReadFile(w.templatesFS, templatePath)
	if err != nil {
		return fmt.Errorf("read VSCode theme template: %w", err)
	}

	mergedVars := mergeTemplateVariables(variables, appOverrides["vscode"], globalOverrides)
	processed := template.ProcessTemplate(string(content), mergedVars)
	if err := platform.WriteText(filepath.Join(themeDir, "vscode-theme.json"), processed); err != nil {
		return fmt.Errorf("write processed VSCode theme: %w", err)
	}
	return nil
}

func mergeTemplateVariables(
	variables map[string]string,
	overrides map[string]string,
	globalOverrides map[string]string,
) map[string]string {
	if len(overrides) == 0 {
		return variables
	}

	merged := make(map[string]string, len(variables)+len(overrides))
	for k, v := range variables {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}

	// Recompute aliases and derived colors while preserving explicit pins.
	explicit := make(map[string]string, len(overrides)+len(globalOverrides))
	for k, v := range globalOverrides {
		explicit[k] = v
	}
	for k, v := range overrides {
		explicit[k] = v
	}
	template.RecomputeDerived(merged, explicit)
	template.MatchSelection(merged, overrides, explicit["selection"] != "")
	return merged
}

// processVSCodeExtension recursively reads all files from the embedded
// vscode-extension directory, applies variable substitution, and writes
// them to destDir.
func processVSCodeExtension(fsys embed.FS, templatesDir string, destDir string, variables map[string]string) error {
	root := path.Join(templatesDir, "vscode-extension")

	return fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compute the relative path from the vscode-extension root.
		// Use path (not filepath) because embed.FS always uses forward slashes.
		rel := strings.TrimPrefix(strings.TrimPrefix(p, root), "/")
		if rel == "" {
			rel = "."
		}
		destPath := filepath.Join(destDir, filepath.FromSlash(rel))

		if d.IsDir() {
			return platform.EnsureDir(destPath)
		}

		// Read file from embedded FS
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}

		// Apply variable substitution (only {key} format for VSCode extension)
		content := string(data)
		for key, value := range variables {
			content = strings.ReplaceAll(content, "{"+key+"}", value)
		}

		return platform.WriteText(destPath, content)
	})
}
