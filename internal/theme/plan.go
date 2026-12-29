package theme

// PlanThemeOutput is the one decision on what a write makes, and on every
// notice that comes with it. It is called often, so it only reads.

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
)

// chromiumBrowserTemplate is templates/chromium.theme, which a custom template
// replaces.
const chromiumBrowserTemplate = "{accent.rgb}"

// loadedSource is the theme.toml theme that a write starts from.
type loadedSource struct {
	sourceFolders
	src     *ThemeSource
	file    *omarchy.ThemeFile
	files   map[string]copyFileEntry
	leftOut []string
	links   []string
	colors  string // its colors.toml
}

// writePlan is an OutputPlan with what the writer needs to carry it out.
type writePlan struct {
	OutputPlan
	source    *loadedSource // nil for a theme without a theme.toml
	supported bool
	shown     string  // the mode on screen
	twoModes  bool    // the theme.toml has both
	themeOnly bool    // only a theme.toml holds everything the theme has
	browser   string  // [browser] color of the Chromium pick
	neovim    *string // [neovim] to set; "" removes it
	target    string  // the folder a save writes, "" for an export
}

func modeName(light bool) string {
	if light {
		return omarchy.ModeLight
	}
	return omarchy.ModeDark
}

// PlanThemeOutput picks the format of a write to the theme folder name, or of
// an export. It writes nothing.
func PlanThemeOutput(state *ThemeState, settings Settings, name string, export bool) (OutputPlan, error) {
	target := ""
	if !export && validLayerName(name) {
		target = filepath.Join(omarchy.UserThemesDir(), name)
	}
	plan, err := planWrite(state, settings, target, export)
	if err != nil {
		return OutputPlan{}, err
	}
	// What the load already took out of an untrusted theme is not in the text
	// the plan reads. The write does not carry it into the next source.
	if state.Source != nil && state.Source.Toml != "" {
		for _, part := range state.Source.LeftOut {
			if !slices.Contains(plan.LeftOut, part) {
				plan.LeftOut = append(plan.LeftOut, part)
			}
		}
	}
	if target := plan.target; target != "" {
		kept := func(rel string) bool { return plan.keptInPlace(state, target, rel) }
		plan.LeftOut = slices.DeleteFunc(plan.LeftOut, kept)
		plan.LinksLeftOut = slices.DeleteFunc(plan.LinksLeftOut, kept)
		plan.Unusable = plan.dropKept(state, target, plan.Unusable)
	}
	return plan.OutputPlan, nil
}

// keptInPlace reports whether a save to target leaves rel there: the target is
// the theme's own folder, and what Aether did not write stays in it. The
// "aether" folder keeps nothing.
func (p *writePlan) keptInPlace(state *ThemeState, target, rel string) bool {
	// Aether writes its own colors.toml, over a link too.
	if filepath.Clean(target) == filepath.Clean(platform.OmarchyThemeDir()) || strings.HasPrefix(rel, "[") || rel == "colors.toml" {
		return false
	}
	file := filepath.Join(target, filepath.FromSlash(rel))
	own := p.source != nil && slices.ContainsFunc(p.source.layers, func(l themeLayer) bool { return l.dir == target })
	if !own && !slices.Contains(append([]string{state.WallpaperPath, state.OriginalWallpaperPath}, state.AdditionalImages...), file) {
		return false
	}
	info, err := os.Lstat(file)
	if err != nil {
		return false
	}
	previous, err := openPreviousTheme(target)
	return err == nil && previous != nil &&
		(info.Mode()&os.ModeSymlink != 0 || previous.claimOf(rel, file, info) == claimForeign)
}

// dropKept removes the files that a save to target leaves where they are.
func (p *writePlan) dropKept(state *ThemeState, target string, files []string) []string {
	return slices.DeleteFunc(files, func(file string) bool {
		rel, err := filepath.Rel(target, file)
		return err == nil && filepath.IsLocal(rel) && p.keptInPlace(state, target, filepath.ToSlash(rel))
	})
}

func planWrite(state *ThemeState, settings Settings, target string, export bool) (*writePlan, error) {
	plan := &writePlan{
		OutputPlan: OutputPlan{
			Format: FormatColorsToml, IgnoredPicks: []string{}, LookLeftOut: []string{},
			LeftOut: []string{}, LinksLeftOut: []string{}, Missing: []string{}, Unusable: []string{}, Folder: FolderNew,
		},
		supported: omarchy.ReadsThemeToml(),
		shown:     modeName(state.LightMode),
	}
	if state.Source != nil && state.Source.Toml != "" {
		source, err := loadSource(state.Source)
		if err != nil {
			return nil, err
		}
		plan.source = source
		plan.LeftOut = append(plan.LeftOut, source.leftOut...)
		plan.LinksLeftOut = append(plan.LinksLeftOut, source.links...)
		for _, file := range state.Source.Files {
			if _, ok := source.files[file]; !ok && !slices.Contains(source.leftOut, file) && !slices.Contains(source.links, file) && !isWallpaperPath(file) {
				plan.Missing = append(plan.Missing, file)
			}
		}
	}
	plan.Missing = append(plan.Missing, missingWallpapers(state)...)
	_, refused, linked, unusable := screenWallpapers(state)
	plan.Unusable = append(plan.Unusable, unusable...)
	for _, rel := range refused {
		if !slices.Contains(plan.LeftOut, rel) {
			plan.LeftOut = append(plan.LeftOut, rel)
		}
	}
	for _, rel := range linked {
		if !slices.Contains(plan.LinksLeftOut, rel) {
			plan.LinksLeftOut = append(plan.LinksLeftOut, rel)
		}
	}

	look := state.Look
	if look == nil && plan.source != nil {
		look = &plan.source.file.Look
	}
	lookKeys := setLookKeys(look, plan.source != nil)
	plan.twoModes = state.OtherMode != nil || plan.source != nil && len(plan.source.file.Modes) > 1

	unfit, onlyNeovim, err := plan.picks(state, settings, export)
	if err != nil {
		return nil, err
	}
	switch {
	case plan.source != nil:
		// A theme from a theme.toml keeps the format on every Omarchy (C16).
		plan.themeOnly = plan.twoModes || len(lookKeys) > 0 || !plan.source.generated(plan, settings)
	default:
		plan.themeOnly = plan.twoModes || len(lookKeys) > 0
	}

	switch {
	case !plan.supported && plan.source != nil:
		plan.Format, plan.NeedsNewer = FormatThemeToml, true
	case !plan.supported:
		plan.Reason = ReasonUnsupported
		plan.LookLeftOut = append(plan.LookLeftOut, lookKeys...)
		if state.OtherMode != nil {
			plan.DroppedPalette = modeName(state.OtherMode.LightMode)
		}
		plan.twoModes = false
	default:
		foreign := plan.foreignAppFiles(target)
		unfit = append(unfit, foreign...)
		slices.Sort(unfit)
		unfit = slices.Compact(unfit)
		if len(unfit) == 0 {
			plan.Format = FormatThemeToml
			break
		}
		plan.Reason = ReasonAppPicks
		if onlyNeovim && len(foreign) == 0 {
			plan.Reason = ReasonNeovim
		}
		// colors.toml holds every pick. Only a theme.toml loses them.
		if plan.themeOnly {
			plan.Format, plan.IgnoredPicks = FormatThemeToml, unfit
			plan.LookOnly = len(lookKeys) > 0 && !plan.twoModes &&
				(plan.source == nil || plan.source.generated(plan, settings))
		}
	}
	if !export && target != "" {
		plan.target = filepath.Clean(target)
		plan.Folder = plan.folderState(state, target)
	}
	return plan, nil
}

// loadSource reads the theme that a theme.toml source stands for.
func loadSource(src *ThemeSource) (*loadedSource, error) {
	folders, err := resolveSource(src)
	if err != nil {
		return nil, err
	}
	file, err := omarchy.ParseThemeFile(folders.toml, omarchy.ChosenThemeMode())
	if err != nil {
		return nil, err
	}
	files, leftOut, links, err := folders.sourceFiles()
	if err != nil {
		return nil, fmt.Errorf("list the files of the source theme: %w", err)
	}
	return &loadedSource{
		sourceFolders: folders, src: src, file: file, files: files, leftOut: leftOut, links: links,
		colors: readWinning(folders.layers, "colors.toml"),
	}, nil
}

// generated reports whether the source is exactly what Aether writes for its
// own colors.toml, so that writing colors.toml alone loses nothing (C20).
func (s *loadedSource) generated(plan *writePlan, settings Settings) bool {
	if len(s.file.Modes) != 1 || s.colors == "" {
		return false
	}
	mode := s.file.Modes[0]
	colors, _, _ := strings.Cut(s.colors, borderMarker)
	palette := s.file.Palettes[mode]
	colors = withAnchors(colors, palette.Colors[0], palette.Colors[7])
	browsers := []string{""}
	if plan.browser != "" {
		browsers = append(browsers, plan.browser)
	}
	presets := []string{""}
	if settings.SelectedNeovimConfig != "" && omarchy.NeovimPresetFits(settings.SelectedNeovimConfig) {
		presets = append(presets, settings.SelectedNeovimConfig)
	}
	for _, browser := range browsers {
		for _, preset := range presets {
			text, err := omarchy.NewThemeFile(omarchy.NewTheme{
				Mode: mode, Colors: map[string]string{mode: colors}, Look: &s.file.Look,
				BrowserColor: browser, Neovim: preset,
			})
			if err == nil && text == s.toml {
				return true
			}
		}
	}
	return false
}

// setLookKeys lists the look settings that are set in any layer. A new file
// holds only the values Omarchy takes.
func setLookKeys(look *omarchy.LookSettings, anyState bool) []string {
	if look == nil {
		return nil
	}
	set := map[string]bool{}
	for _, layer := range []map[string]omarchy.LookValue{look.Both, look.Light, look.Dark} {
		for key, value := range layer {
			if anyState || value.State == omarchy.LookOK {
				set[key] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(set))
}

// picks sorts the app picks into those theme.toml says the same as today and
// those Omarchy would ignore beside one.
func (p *writePlan) picks(state *ThemeState, settings Settings, export bool) (unfit []string, onlyNeovim bool, err error) {
	vars := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	for app, overrides := range state.AppOverrides {
		if len(overrides) == 0 {
			continue
		}
		if app == "chromium" {
			content, custom := template.ReadCustomOverride("chromium.theme")
			if !custom {
				content = chromiumBrowserTemplate
			}
			rendered := template.ProcessTemplate(content, mergeTemplateVariables(vars, overrides, state.ExtendedColors))
			if hex, ok := hexFromRGB(rendered); ok {
				p.browser = hex
				continue
			}
		}
		unfit = append(unfit, app)
	}

	// A theme's own [neovim] stays until the colorscheme is changed while the
	// theme is open (C21). Exports never take the choice along.
	changed := p.source == nil || p.source.src.NeovimChanged
	if preset := settings.SelectedNeovimConfig; len(state.AppOverrides["neovim"]) == 0 && changed && !export {
		switch {
		case preset == "":
			if p.source != nil {
				p.neovim = &preset
			}
		case omarchy.NeovimPresetFits(preset):
			p.neovim = &preset
		default:
			unfit = append(unfit, "neovim")
			onlyNeovim = len(unfit) == 1
		}
	}

	unfit = append(unfit, unheldColors(state, vars)...)
	return unfit, onlyNeovim, nil
}

// unheldColors are the extra colors that a theme.toml would change, such as one
// with alpha. Those of a theme.toml source are in it already.
func unheldColors(state *ThemeState, vars map[string]string) []string {
	natives := map[string]string{}
	if content, custom := template.ReadCustomOverride("colors.v4.toml"); custom {
		maps.Copy(natives, omarchy.ParseNativeColors(template.ProcessTemplate(content, vars)))
	}
	if state.Source == nil || state.Source.Toml == "" {
		maps.Copy(natives, state.NativeColors)
		if state.OtherMode != nil {
			maps.Copy(natives, state.OtherMode.NativeColors)
		}
	}
	var unheld []string
	for key, value := range natives {
		probe := "background = \"#000000\"\nforeground = \"#ffffff\"\n" + key + " = " + strconv.Quote(value) + "\n"
		if !omarchy.ThemeTomlHolds(probe) {
			unheld = append(unheld, key)
		}
	}
	return unheld
}

func hexFromRGB(value string) (string, bool) {
	parts := strings.Split(strings.TrimSpace(value), ",")
	if len(parts) != 3 {
		return "", false
	}
	hex := "#"
	for _, part := range parts {
		n, err := strconv.ParseUint(strings.TrimSpace(part), 10, 8)
		if err != nil {
			return "", false
		}
		hex += fmt.Sprintf("%02x", n)
	}
	return hex, true
}

// omarchyGenerated are the files Omarchy makes from a theme.toml, in place of
// any the theme ships.
var omarchyGenerated = []string{
	"alacritty.toml", "btop.theme", "chromium.theme", "claude.json", "fcitx5-theme.conf", "foot.ini",
	"ghostty.conf", "helix.toml", "herdr-app.json", "hermes.yaml", "hyprland.lua",
	"hyprland-preview-share-picker.css", "keyboard.rgb", "kitty.conf", "neovim.lua", "obsidian.css",
	"pi.json", "qtengine.colors", "shell.toml", "t3code.css", "t3code.json", "vscode-theme.json", "vscode.json",
}

// foreignAppFiles are apps with a file of the user's in the target folder,
// which Omarchy would replace once the folder has a theme.toml.
func (p *writePlan) foreignAppFiles(target string) []string {
	if target == "" || filepath.Clean(target) == filepath.Clean(platform.OmarchyThemeDir()) {
		return nil
	}
	// A folder that already is a theme.toml theme ignores them today.
	if _, err := os.Lstat(filepath.Join(target, themeTomlName)); err == nil {
		return nil
	}
	previous, err := openPreviousTheme(target)
	if err != nil || previous == nil {
		return nil
	}
	var apps []string
	for _, name := range omarchyGenerated {
		file := filepath.Join(previous.root, name)
		if info, err := os.Lstat(file); err == nil && previous.claimOf(name, file, info) == claimForeign {
			apps = append(apps, getAppNameFromFileName(name))
		}
	}
	return apps
}

// folderState says what the write does to the folder at target.
func (p *writePlan) folderState(state *ThemeState, target string) string {
	if err := ensureReplaceableTheme(target); err != nil {
		return FolderUnmanaged
	}
	if _, err := os.Lstat(target); errors.Is(err, fs.ErrNotExist) {
		return FolderNew
	}
	file := filepath.Join(target, themeTomlName)
	info, err := os.Lstat(file)
	if err != nil || !p.supported && p.Format != FormatThemeToml {
		return FolderSameSource
	}
	if data, err := os.ReadFile(file); err == nil && state.Source != nil && string(data) == state.Source.Toml {
		return FolderSameSource
	}
	// Whatever was applied last leaves the "aether" folder without asking.
	if filepath.Clean(target) == filepath.Clean(platform.OmarchyThemeDir()) {
		if previous, err := openPreviousTheme(target); err == nil && previous.claimOf(themeTomlName, file, info) == claimOwned {
			return FolderSameSource
		}
	}
	return FolderReplacesSettings
}

func missingWallpapers(state *ThemeState) []string {
	paths := append([]string{state.WallpaperPath}, state.AdditionalImages...)
	if other := state.OtherMode; other != nil {
		paths = append(append(paths, other.WallpaperPath), other.AdditionalImages...)
	}
	var missing []string
	for _, file := range paths {
		if file == "" || slices.Contains(missing, file) {
			continue
		}
		if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, file)
		}
	}
	return missing
}
