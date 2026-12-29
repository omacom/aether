package theme

// The theme.toml side of a write: the edited or new file, the colors.toml beside
// it, the source theme's other files and the wallpapers of each mode.

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"aether/internal/color"
	"aether/internal/omarchy"
	"aether/internal/platform"
	"aether/internal/template"
	media "aether/internal/wallpaper"

	toml "github.com/pelletier/go-toml/v2"
)

const borderMarker = "\n# Borders of theme.toml, for an older Omarchy.\n"

// slotNames are the Omarchy keys of the 16 palette slots, and extendedNames
// those of the other colors Aether edits.
var slotNames = [16]string{
	"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
	"muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
}

var extendedNames = [][2]string{
	{"accent", "accent"}, {"cursor", "cursor"}, {"selection", "selection"},
	{"selection_foreground", "selection_foreground"}, {"selection_background", "selection_background"},
	{"muted", "muted"}, {"dark_bg", "dark_background"}, {"darker_bg", "darker_background"},
	{"lighter_bg", "lighter_background"}, {"dark_fg", "dark_foreground"}, {"light_fg", "light_foreground"},
	{"bright_fg", "bright_foreground"}, {"orange", "orange"}, {"brown", "brown"},
}

func sourcePaletteOf(p omarchy.ThemePalette) SourcePalette {
	return SourcePalette{Colors: slices.Clone(p.Colors[:]), Extended: maps.Clone(p.Extended), Native: maps.Clone(p.Native)}
}

// editorPalettes are the colors the request holds, by mode.
func editorPalettes(state *ThemeState) map[string]SourcePalette {
	palettes := map[string]SourcePalette{
		modeName(state.LightMode): {
			Colors:   slices.Clone(state.Palette[:]),
			Extended: maps.Clone(state.ExtendedColors),
			Native:   maps.Clone(state.NativeColors),
		},
	}
	if other := state.OtherMode; other != nil && other.LightMode != state.LightMode {
		palettes[modeName(other.LightMode)] = SourcePalette{
			Colors:   slices.Clone(other.Palette),
			Extended: maps.Clone(other.ExtendedColors),
			Native:   maps.Clone(other.NativeColors),
		}
	}
	return palettes
}

func colorAt(colors []string, i int) string {
	if i < len(colors) {
		return colors[i]
	}
	return ""
}

// followsAnchors are the colors that Omarchy works out from others. Where the
// file leaves one to Omarchy and the user did not touch it, it stays left out,
// so it follows the colors that did change.
var followsAnchors = map[string]bool{
	"selection": true, "selection_foreground": true, "selection_background": true,
	"dark_bg": true, "darker_bg": true, "lighter_bg": true,
	"dark_fg": true, "light_fg": true, "orange": true, "brown": true,
}

// spelledColors are the [colors] keys a theme.toml sets for a mode itself.
func spelledColors(text, mode string) map[string]bool {
	var values map[string]any
	spelled := map[string]bool{}
	if err := toml.Unmarshal([]byte(text), &values); err != nil {
		return spelled
	}
	variant, _ := values[mode].(map[string]any)
	for _, table := range []any{values["colors"], variant["colors"]} {
		colors, _ := table.(map[string]any)
		for key := range colors {
			spelled[key] = true
		}
	}
	return spelled
}

// mergePalette is what a mode of the file is to have: the request where the
// user changed something, else what the file says. base is what the editor was
// given, spelled the keys the file sets itself. base and file are nil for a mode
// the file does not have.
func mergePalette(req SourcePalette, base *SourcePalette, file *omarchy.ThemePalette, spelled map[string]bool, light bool) omarchy.ThemePalette {
	added := file == nil
	if base == nil {
		base = &SourcePalette{}
	}
	if file == nil {
		file = &omarchy.ThemePalette{}
	}
	changed := func(value, before string) bool { return value != "" && !strings.EqualFold(value, before) }
	moved := func(slot int) bool { return changed(colorAt(req.Colors, slot), colorAt(base.Colors, slot)) }

	extended := maps.Clone(req.Extended)
	if extended == nil {
		extended = map[string]string{}
	}
	// Aether's stored pair of background on foreground stands for "automatic".
	fg, bg := extended["selection_foreground"], extended["selection_background"]
	if fg != "" && fg == colorAt(req.Colors, 0) && bg == colorAt(req.Colors, 7) &&
		(changed(fg, base.Extended["selection_foreground"]) || changed(bg, base.Extended["selection_background"])) {
		delete(extended, "selection_foreground")
		delete(extended, "selection_background")
	}
	var roles template.ColorRoles
	{
		state := &ThemeState{ExtendedColors: extended}
		copy(state.Palette[:], req.Colors)
		roles = state.buildColorRoles()
	}
	derived := template.BuildVariables(roles, light, extended)

	merged := omarchy.ThemePalette{Extended: map[string]string{}, Native: map[string]string{}}
	for i := range merged.Colors {
		merged.Colors[i] = file.Colors[i]
		if moved(i) {
			merged.Colors[i] = req.Colors[i]
		}
	}
	// The anchor whose change carries a shade that the request leaves out.
	anchors := map[string][]int{
		"accent": {4}, "selection": {0, 7}, "selection_foreground": {0, 7}, "selection_background": {0, 7},
		"dark_bg": {0}, "darker_bg": {0}, "lighter_bg": {0},
		"dark_fg": {7}, "light_fg": {7}, "bright_fg": {7}, "orange": {1}, "brown": {1},
	}
	for _, pair := range extendedNames {
		key := pair[0]
		value := extended[key]
		// The file also takes Aether's short names, such as dark_bg.
		inFile := spelled[pair[1]] || spelled[key]
		switch {
		case changed(value, base.Extended[key]):
		case followsAnchors[key] && !inFile && !added:
			value = ""
		case value == "" && inFile && slices.ContainsFunc(anchors[key], moved):
			value = derived[key]
		case value == "" && added:
			value = derived[key]
		default:
			value = file.Extended[key]
		}
		if value != "" {
			merged.Extended[key] = value
		}
	}
	// muted and bright_foreground are a slot and an extended color, and the file
	// has one key for both.
	for slot, key := range map[int]string{8: "muted", 15: "bright_fg"} {
		value := merged.Extended[key]
		if moved(slot) && !changed(extended[key], base.Extended[key]) {
			value = req.Colors[slot]
		}
		if value == "" {
			value = merged.Colors[slot]
		}
		if value != "" {
			merged.Colors[slot], merged.Extended[key] = value, value
		}
	}
	for key, value := range req.Native {
		if changed(value, base.Native[key]) {
			merged.Native[key] = value
		} else if have, ok := file.Native[key]; ok {
			merged.Native[key] = have
		}
	}
	return merged
}

func unchangedPalette(req, base SourcePalette) bool {
	same := func(a, b map[string]string) bool {
		for key, value := range a {
			if value != "" && !strings.EqualFold(value, b[key]) {
				return false
			}
		}
		return true
	}
	return slices.EqualFunc(req.Colors, base.Colors, strings.EqualFold) &&
		same(req.Extended, base.Extended) && same(req.Native, base.Native)
}

// editSource returns the source's theme.toml with what the request changed.
func (p *writePlan) editSource(state *ThemeState) (string, error) {
	file := p.source.file
	requests := editorPalettes(state)
	edits := omarchy.ThemeEdits{Palettes: map[string]omarchy.ThemePalette{}, BrowserColor: p.browser, Neovim: p.neovim}

	// A one-palette theme in the other mode changes its mode.
	renamed := ""
	if len(file.Modes) == 1 && state.OtherMode == nil && file.Modes[0] != p.shown {
		renamed, edits.Mode = file.Modes[0], p.shown
	}
	for mode, req := range requests {
		loaded := mode
		if renamed != "" {
			loaded = renamed
		}
		var base *SourcePalette
		have, ok := file.Palettes[loaded]
		filePalette := &have
		if !ok {
			filePalette = nil
		} else if stored, ok := p.source.src.Baseline[loaded]; ok {
			base = &stored
		} else {
			stored = sourcePaletteOf(have)
			base = &stored
		}
		if base != nil && unchangedPalette(req, *base) {
			continue
		}
		edits.Palettes[mode] = mergePalette(req, base, filePalette, spelledColors(p.source.toml, loaded), mode == omarchy.ModeLight)
	}

	if state.Look != nil {
		look := *state.Look
		if renamed != "" {
			// The request may name the layers by the old mode or the new one;
			// the edit wants the loaded names.
			layers := map[string]map[string]omarchy.LookValue{omarchy.ModeLight: look.Light, omarchy.ModeDark: look.Dark}
			if len(layers[p.shown]) > 0 {
				layers[renamed], layers[p.shown] = layers[p.shown], nil
			}
			look.Light, look.Dark = layers[omarchy.ModeLight], layers[omarchy.ModeDark]
		}
		edits.Look = &look
	}
	return file.Edit(edits)
}

// newThemeToml writes a theme.toml from the colors.toml of each mode.
func (w *Writer) newThemeToml(p *writePlan, state *ThemeState, staging string, settings Settings) (string, error) {
	rendered, err := os.ReadFile(filepath.Join(staging, "colors.toml"))
	if err != nil {
		return "", fmt.Errorf("read generated Omarchy colors: %w", err)
	}
	colors := withAnchors(string(rendered), state.ColorRoles.Background, state.ColorRoles.Foreground)
	theme := omarchy.NewTheme{Mode: p.shown, Colors: map[string]string{p.shown: colors}, Look: state.Look, BrowserColor: p.browser}
	if p.neovim != nil {
		theme.Neovim = *p.neovim
	}
	if other := state.OtherMode; other != nil && other.LightMode != state.LightMode {
		content, err := w.renderColors(other, settings)
		if err != nil {
			return "", err
		}
		theme.Colors[modeName(other.LightMode)] = withAnchors(content, colorAt(other.Palette, 0), colorAt(other.Palette, 7))
	}
	return omarchy.NewThemeFile(theme)
}

// withAnchors adds the background and the foreground that a colors.toml, such
// as one of a custom template, leaves out. A theme.toml needs both.
func withAnchors(content, background, foreground string) string {
	have := omarchy.PaletteFromColorsToml(content)
	if !omarchy.IsThemeColor(have.Colors[0]) {
		content += fmt.Sprintf("\nbackground = %q\n", background)
	}
	if !omarchy.IsThemeColor(have.Colors[7]) {
		content += fmt.Sprintf("\nforeground = %q\n", foreground)
	}
	return content
}

// renderColors is the colors.toml of the mode that is not on screen.
func (w *Writer) renderColors(mode *ModeState, settings Settings) (string, error) {
	state := &ThemeState{LightMode: mode.LightMode, ExtendedColors: mode.ExtendedColors}
	copy(state.Palette[:], mode.Palette)
	state.ColorRoles = state.buildColorRoles()
	variables := template.BuildVariables(state.ColorRoles, state.LightMode, state.ExtendedColors)
	if err := validateTemplateInputs(variables, nil); err != nil {
		return "", err
	}
	if err := omarchy.ValidateNativeColors(mode.NativeColors); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "aether-colors-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "colors.toml")
	if err := w.processTemplate("colors.v4.toml", file, variables, nil, state.ExtendedColors); err != nil {
		return "", err
	}
	if err := appendNativeColors(file, mode.NativeColors); err != nil {
		return "", err
	}
	return platform.ReadText(file)
}

// borderLines are the border gradients of a mode as colors.toml keys, which an
// Omarchy without theme.toml support reads.
func borderLines(look omarchy.LookSettings, mode string) map[string]string {
	layer := look.Dark
	if mode == omarchy.ModeLight {
		layer = look.Light
	}
	lines := map[string]string{}
	for key, name := range map[string]string{
		omarchy.LookActiveBorder:   "hyprland_active_border",
		omarchy.LookInactiveBorder: "hyprland_inactive_border",
	} {
		value, ok := layer[key]
		if !ok {
			value = look.Both[key]
		}
		if gradient, ok := value.Value.(string); ok && value.State == omarchy.LookOK {
			lines[name] = gradient
		}
	}
	return lines
}

func addBorders(content string, borders map[string]string) string {
	if len(borders) == 0 {
		return content
	}
	var kept []string
	for _, line := range strings.SplitAfter(content, "\n") {
		key, _, _ := strings.Cut(line, "=")
		if _, replaced := borders[strings.TrimSpace(key)]; !replaced {
			kept = append(kept, line)
		}
	}
	var b strings.Builder
	b.WriteString(strings.Join(kept, ""))
	b.WriteString(borderMarker)
	for _, key := range slices.Sorted(maps.Keys(borders)) {
		fmt.Fprintf(&b, "%s = \"%s\"\n", key, borders[key])
	}
	return b.String()
}

// colorsTomlOf writes the colors.toml of one mode of a parsed theme.toml.
func colorsTomlOf(mode string, palette omarchy.ThemePalette, extra map[string]string) string {
	values := map[string]string{}
	for i, key := range slotNames {
		values[key] = palette.Colors[i]
	}
	for _, pair := range extendedNames {
		values[pair[1]] = palette.Extended[pair[0]]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Generated by Aether for Omarchy v4.\nmode = %q\n\n", mode)
	for _, key := range []string{
		"accent", "cursor", "selection", "selection_foreground", "selection_background", "muted",
		"background", "dark_background", "darker_background", "lighter_background",
		"foreground", "dark_foreground", "light_foreground", "bright_foreground",
		"red", "yellow", "orange", "green", "cyan", "blue", "magenta", "brown",
		"bright_red", "bright_yellow", "bright_green", "bright_cyan", "bright_blue", "bright_magenta",
	} {
		if values[key] != "" {
			fmt.Fprintf(&b, "%s = %q\n", key, values[key])
		}
	}
	natives := maps.Clone(extra)
	if natives == nil {
		natives = map[string]string{}
	}
	maps.Copy(natives, palette.Native)
	for _, key := range slices.Sorted(maps.Keys(natives)) {
		fmt.Fprintf(&b, "%s = %q\n", key, natives[key])
	}
	return b.String()
}

func colorsTomlMode(content string) string {
	_, bg, _, mode := omarchy.ParseColorsToml(content)
	if mode == "" {
		mode = modeName(isLightColor(bg))
	}
	return mode
}

func isLightColor(hex string) bool {
	if !color.IsHexColor(hex) {
		return false
	}
	rgb := color.HexToRGB(hex)
	return rgb.R+rgb.G+rgb.B > 382
}

func colorsAgree(content string, palette omarchy.ThemePalette) bool {
	have := omarchy.PaletteFromColorsToml(content)
	for _, key := range []string{"hyprland_active_border", "hyprland_inactive_border"} {
		delete(have.Native, key)
	}
	want := maps.Clone(palette.Native)
	delete(want, "hyprland_active_border")
	delete(want, "hyprland_inactive_border")
	equal := func(a, b string) bool { return strings.EqualFold(a, b) }
	return slices.EqualFunc(have.Colors[:], palette.Colors[:], equal) &&
		maps.EqualFunc(have.Extended, palette.Extended, equal) && maps.EqualFunc(have.Native, want, equal)
}

// writeThemeToml puts the theme.toml and the colors.toml beside it in staging,
// after Omarchy's own reader has agreed with it. It returns the text written,
// or "" when a new theme falls back to colors.toml alone.
func (w *Writer) writeThemeToml(p *writePlan, state *ThemeState, settings Settings, staging string) (string, error) {
	colorsPath := filepath.Join(staging, "colors.toml")
	var text string
	var err error
	if p.source != nil {
		text, err = p.editSource(state)
	} else {
		text, err = w.newThemeToml(p, state, staging, settings)
	}
	if err != nil {
		return "", err
	}
	parsed, err := omarchy.ParseThemeFile(text, omarchy.ChosenThemeMode())
	if err != nil {
		return "", err
	}
	staged := filepath.Join(staging, themeTomlName)
	if err := platform.WriteText(staged, text); err != nil {
		return "", fmt.Errorf("write theme.toml: %w", err)
	}
	unchanged := p.source != nil && text == p.source.toml
	// An unedited theme is what Omarchy already had.
	if p.supported && !unchanged {
		if err := verifyWithUnpack(staged, parsed); err != nil {
			log.Printf("Omarchy does not read the new theme.toml as written: %v", err)
			if p.source != nil {
				return "", &omarchy.ThemeFileError{Code: omarchy.ErrUnsafeEdit}
			}
			if p.themeOnly {
				return "", &omarchy.ThemeFileError{Code: omarchy.ErrRefusedNew}
			}
			p.Format, p.Reason, p.IgnoredPicks = FormatColorsToml, ReasonCheckFailed, []string{}
			return "", os.Remove(staged)
		}
	}

	palette := parsed.Palettes[p.shown]
	borders := borderLines(parsed.Look, p.shown)
	var colors string
	switch {
	case p.source == nil:
		rendered, err := platform.ReadText(colorsPath)
		if err != nil {
			return "", err
		}
		colors = addBorders(rendered, borders)
	case p.source.colors != "" && colorsTomlMode(p.source.colors) == p.shown &&
		(colorsAgree(withAnchors(p.source.colors, palette.Colors[0], palette.Colors[7]), palette) || !p.supported && unchanged):
		colors = p.source.colors
	default:
		colors = addBorders(colorsTomlOf(p.shown, palette, state.NativeColors), borders)
	}
	if err := platform.WriteText(colorsPath, colors); err != nil {
		return "", fmt.Errorf("write colors.toml: %w", err)
	}
	return text, nil
}

// verifyWithUnpack compares Omarchy's reading of a theme.toml with Aether's.
var verifyWithUnpack = func(file string, parsed *omarchy.ThemeFile) error {
	out, err := platform.RunStdout(20*time.Second, 4<<20, "omarchy-theme-unpack", "--json", file)
	if err != nil {
		return fmt.Errorf("omarchy-theme-unpack --json: %w", err)
	}
	var read struct {
		Modes map[string]struct {
			Palette map[string]string `json:"palette"`
		} `json:"modes"`
	}
	if err := json.Unmarshal([]byte(out), &read); err != nil {
		return fmt.Errorf("omarchy-theme-unpack --json: %w", err)
	}
	if len(read.Modes) != len(parsed.Palettes) {
		return errors.New("the modes differ")
	}
	for mode, palette := range parsed.Palettes {
		got := read.Modes[mode].Palette
		want := maps.Clone(palette.Native)
		for i, key := range slotNames {
			want[key] = palette.Colors[i]
		}
		for _, pair := range extendedNames {
			want[pair[1]] = palette.Extended[pair[0]]
		}
		for key, value := range want {
			if !strings.EqualFold(got[key], value) {
				return fmt.Errorf("%s %s is %q there and %q here", mode, key, got[key], value)
			}
		}
	}
	return nil
}

// modeWallpapers are the wallpapers of each mode, the main one first.
func (p *writePlan) modeWallpapers(state *ThemeState) (map[string][]string, error) {
	lists := map[string][]string{}
	add := func(mode string, paths ...string) {
		for _, file := range paths {
			if file != "" && !slices.Contains(lists[mode], file) {
				lists[mode] = append(lists[mode], file)
			}
		}
	}
	add(p.shown, state.WallpaperPath)
	add(p.shown, state.AdditionalImages...)
	add(p.shown, state.OriginalWallpaperPath)

	other := omarchy.ModeLight
	if p.shown == omarchy.ModeLight {
		other = omarchy.ModeDark
	}
	switch {
	case state.OtherMode != nil:
		main := &ThemeState{WallpaperPath: state.OtherMode.WallpaperPath, WallpaperBlur: state.OtherMode.WallpaperBlur}
		rendered, err := materializeWallpaper(main)
		if err != nil {
			return nil, err
		}
		add(other, rendered.WallpaperPath)
		add(other, state.OtherMode.AdditionalImages...)
		add(other, rendered.OriginalWallpaperPath)
	case p.source != nil && len(p.source.layers) > 0:
		// Nil keeps what the source shows in the other mode.
		var dirs []string
		for _, layer := range p.source.layers {
			dirs = append(dirs, layer.dir)
		}
		slices.Reverse(dirs)
		for _, wallpaper := range omarchy.ModeWallpapers(filepath.Base(dirs[0]), dirs, other) {
			if _, through := throughLink(p.source.layers, wallpaper.Path); (!through || p.source.trusted && !refusedWallpaper(wallpaper.Path)) && media.IsThemeWallpaper(wallpaper.Path) {
				add(other, wallpaper.Path)
			}
		}
	}
	return lists, nil
}

// stageModeWallpapers puts a wallpaper of both modes in backgrounds/ and the
// others in backgrounds/<mode>/ (C6). It returns where the main wallpaper of
// the shown mode went, relative to the theme folder. inPlace, when set, is the
// theme folder that the write replaces and keeps the user's links of.
func (p *writePlan) stageModeWallpapers(state *ThemeState, staging, inPlace string) (string, []string, error) {
	lists, err := p.modeWallpapers(state)
	if err != nil {
		return "", nil, err
	}
	byName := map[string]map[string]string{}
	var sources []string
	for mode, paths := range lists {
		for _, file := range paths {
			name := filepath.Base(file)
			if byName[name] == nil {
				byName[name] = map[string]string{}
			}
			if have, ok := byName[name][mode]; ok {
				same, err := sameFileContent(have, file)
				if err != nil {
					return "", nil, fmt.Errorf("read wallpaper %q: %w", file, err)
				}
				if !same {
					return "", nil, fmt.Errorf("background basename collision %q: %q and %q", name, have, file)
				}
				continue
			}
			byName[name][mode] = file
			sources = append(sources, file)
		}
	}
	main := ""
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		files := byName[name]
		light, dark := files[omarchy.ModeLight], files[omarchy.ModeDark]
		placed := map[string]string{}
		shared := false
		if light != "" && dark != "" {
			if shared, err = sameFileContent(light, dark); err != nil {
				return "", nil, fmt.Errorf("read wallpaper %q: %w", name, err)
			}
		}
		if shared {
			placed[path.Join("backgrounds", name)] = files[p.shown]
		} else {
			for mode, file := range files {
				placed[path.Join("backgrounds", mode, name)] = file
			}
		}
		for rel, file := range placed {
			if len(lists[p.shown]) > 0 && file == lists[p.shown][0] && name == filepath.Base(state.WallpaperPath) {
				main = rel
			}
			dest := filepath.Join(staging, filepath.FromSlash(rel))
			if err := makeStagedParent(staging, rel); err != nil {
				return "", nil, err
			}
			if err := stageWallpaper(file, dest, inPlace); err != nil {
				return "", nil, fmt.Errorf("copy wallpaper %q: %w", file, err)
			}
		}
	}
	return main, sources, nil
}

// stageWallpaper copies a wallpaper to dest. A link of the theme being saved
// stays a link, also when the wallpaper moves to another folder of it.
func stageWallpaper(file, dest, inPlace string) error {
	// Removed first: a link that came over from the old folder is not written to.
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return err
	}
	if inPlace != "" && within(inPlace, file) && isSymlink(file) {
		if link, out := wallpaperLink(file); out && link.allowed {
			return os.Symlink(link.target, dest)
		}
	}
	return copyWallpaper(file, dest)
}

// sameFileContent follows symlinks, unlike sameContent.
func sameFileContent(first, second string) (bool, error) {
	if first == second {
		return true, nil
	}
	a, err := filepath.EvalSymlinks(first)
	if err != nil {
		return false, err
	}
	b, err := filepath.EvalSymlinks(second)
	if err != nil {
		return false, err
	}
	return sameContent(a, b)
}

// removeModeImages drops the per-mode wallpapers that came over from the folder
// being replaced. A file the user added comes back with carryOver.
func removeModeImages(staging string) error {
	for _, mode := range []string{omarchy.ModeLight, omarchy.ModeDark} {
		dir := filepath.Join(staging, "backgrounds", mode)
		if isSymlink(dir) {
			if err := os.Remove(dir); err != nil {
				return err
			}
			continue
		}
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.IsDir() && IsImageFile(entry.Name()) {
				if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// makeStagedParent makes the folders above rel inside staging real ones, so
// nothing is written through a symlink that came over from the old folder.
func makeStagedParent(staging, rel string) error {
	dir := staging
	parts := strings.Split(rel, "/")
	for _, part := range parts[:len(parts)-1] {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err == nil && info.IsDir() {
			continue
		}
		if err == nil {
			err = os.Remove(dir)
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Mkdir(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// addSourceFiles copies the other files of the source theme into staging (C6).
// It runs after the generated files are there, which it leaves alone, and
// before the folder at target is replaced. It returns what it added. Staging can
// hold symlinks copied from target: they are replaced, never written through.
func (w *Writer) addSourceFiles(p *writePlan, staging string, previous *previousTheme, edited bool) ([]string, error) {
	if p.source == nil {
		return nil, nil
	}
	hasPreview := slices.ContainsFunc([]string{".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp"}, func(ext string) bool {
		_, err := os.Lstat(filepath.Join(staging, "preview"+ext))
		return err == nil
	})
	var added []string
	for _, rel := range slices.Sorted(maps.Keys(p.source.files)) {
		entry := p.source.files[rel]
		dest := filepath.Join(staging, filepath.FromSlash(rel))
		if !strings.Contains(rel, "/") {
			if _, err := os.Lstat(dest); err == nil || hasPreview && isPreviewName(rel) {
				continue
			}
			// An older Omarchy would read the old colors from these.
			if !p.supported && edited && (slices.Contains(omarchyGenerated, rel) || rel == "light.mode") {
				p.LeftOut = append(p.LeftOut, rel)
				continue
			}
		}
		if err := makeStagedParent(staging, rel); err != nil {
			return nil, err
		}
		info, err := os.Lstat(dest)
		// A linked folder, where the copy already has a folder of its own.
		if err == nil && info.IsDir() && entry.link != "" {
			continue
		}
		if err == nil && !info.IsDir() {
			if err := os.Remove(dest); err != nil {
				return nil, err
			}
		}
		if entry.image {
			err = copyImage(entry.path, dest)
		} else if entry.link != "" {
			err = os.Symlink(entry.link, dest)
		} else {
			err = copySourceFile(entry.path, dest, rel, previous)
		}
		if err != nil {
			return nil, fmt.Errorf("copy %q of the source theme: %w", rel, err)
		}
		added = append(added, rel)
	}
	// A relative link that stayed inside the source can lead out of the copy,
	// through a folder that the copy does not have the same way.
	root, err := filepath.EvalSymlinks(staging)
	if err != nil {
		return nil, err
	}
	for _, rel := range added {
		if p.source.files[rel].link == "" {
			continue
		}
		dest := filepath.Join(staging, filepath.FromSlash(rel))
		if target, err := filepath.EvalSymlinks(dest); err == nil && !within(root, target) {
			if err := os.Remove(dest); err != nil {
				return nil, err
			}
			p.LinksLeftOut = append(p.LinksLeftOut, rel)
		}
	}
	return added, nil
}

// copySourceFile copies a file of a source theme. Large loops and fonts must not
// make live apply slow, so it links a file that the folder being replaced
// already holds unchanged, and shares the blocks where the file system can. It
// never links the source itself, which a later edit would change.
func copySourceFile(source, dest, rel string, previous *previousTheme) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	if previous != nil && !previous.external {
		old := filepath.Join(previous.root, filepath.FromSlash(rel))
		have, err := os.Lstat(old)
		if err == nil && have.Mode().IsRegular() && have.Size() == info.Size() && have.ModTime().Equal(info.ModTime()) &&
			(os.SameFile(have, info) || previous.claimOf(rel, old, have) == claimOwned) && os.Link(old, dest) == nil {
			return nil
		}
	}
	if !cloneFile(source, dest, info.Mode().Perm()) {
		if err := platform.CopyFile(source, dest); err != nil {
			return err
		}
	}
	return os.Chtimes(dest, info.ModTime(), info.ModTime())
}

// ficlone is the FICLONE ioctl of Linux.
const ficlone = 0x40049409

// cloneFile makes dest, which must not exist, a copy-on-write copy of source.
func cloneFile(source, dest string, perm os.FileMode) bool {
	in, err := os.Open(source)
	if err != nil {
		return false
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return false
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, out.Fd(), ficlone, in.Fd())
	if err := out.Close(); errno == 0 && err == nil {
		return true
	}
	os.Remove(dest)
	return false
}

// writtenSource is the source of the editor's next write: the theme as this one
// left it at target.
func writtenSource(state *ThemeState, target, text string, files, leftOut, linksOut []string) *ThemeSource {
	return &ThemeSource{
		Toml:         text,
		Dirs:         []string{target},
		Trusted:      layersTrusted(themeLayers(filepath.Base(target))),
		Files:        files,
		LeftOut:      leftOut,
		LinksLeftOut: linksOut,
		Baseline:     editorPalettes(state),
	}
}
