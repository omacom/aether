package theme

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"aether/internal/color"
	"aether/internal/omarchy"
	media "aether/internal/wallpaper"

	toml "github.com/pelletier/go-toml/v2"
)

// LoadThemeDocument reads the Library theme called name for the editor. It
// writes nothing. A theme.toml that Omarchy refuses gives a
// *omarchy.ThemeFileError.
func LoadThemeDocument(name string) (*ThemeDocument, error) {
	layers := themeLayers(name)
	if !slices.ContainsFunc(layers, func(l themeLayer) bool { return !l.backgroundsOnly }) {
		return nil, fmt.Errorf("theme %q: %w", name, fs.ErrNotExist)
	}
	doc := &ThemeDocument{
		Palettes:     map[string]ModePalette{},
		Look:         omarchy.LookSettings{Both: map[string]omarchy.LookValue{}, Light: map[string]omarchy.LookValue{}, Dark: map[string]omarchy.LookValue{}},
		TerminalBlur: map[string]bool{},
		KeptSections: []string{},
		Missing:      []string{},
		LinksLeftOut: []string{},
	}
	trusted := layersTrusted(layers)
	palettes := map[string]omarchy.ThemePalette{}

	if tomlFile := winningFile(layers, themeTomlName); tomlFile != "" {
		// Its whole text goes into every copy.
		if target, err := filepath.EvalSymlinks(tomlFile); err != nil || !insideAny(realRoots(layers), target) {
			return nil, fmt.Errorf("theme %q: theme.toml is a link to a file outside the theme", name)
		}
		data, err := os.ReadFile(tomlFile)
		if err != nil {
			return nil, fmt.Errorf("read theme.toml: %w", err)
		}
		source := &ThemeSource{Name: name, Toml: string(data)}
		for _, layer := range layers {
			source.Dirs = append(source.Dirs, layer.dir)
		}
		folders, err := resolveSource(source)
		if err != nil {
			return nil, err
		}
		trusted = folders.trusted
		file, err := omarchy.ParseThemeFile(folders.toml, omarchy.ChosenThemeMode())
		if err != nil {
			return nil, err
		}
		files, leftOut, linksOut, err := folders.sourceFiles()
		if err != nil {
			return nil, fmt.Errorf("list theme files: %w", err)
		}
		source.Toml, source.Trusted, source.LeftOut = folders.toml, trusted, leftOut
		source.LinksLeftOut, doc.LinksLeftOut = linksOut, slices.Clone(linksOut)
		source.Files = slices.Sorted(maps.Keys(files))

		doc.Source, doc.Modes, doc.ShownMode = source, file.Modes, file.Mode
		doc.Look, doc.TerminalBlur, doc.KeptSections = file.Look, file.TerminalBlur, file.Kept
		if doc.KeptSections == nil {
			doc.KeptSections = []string{}
		}
		doc.HasFrame = hasWindowFrame(folders.toml)
		palettes = file.Palettes

		// An older Omarchy shows the colors.toml, so the editor does too (C16).
		if colors := readShown(layers, "colors.toml"); colors != "" && !omarchy.ReadsThemeToml() {
			mode := colorsTomlMode(colors)
			if !slices.Contains(file.Modes, mode) {
				mode = file.Mode
			}
			palettes = maps.Clone(palettes)
			palettes[mode] = omarchy.PaletteFromColorsToml(colors)
			doc.ShownMode = mode
		}
	} else if colors := readShown(layers, "colors.toml"); colors != "" {
		mode := colorsTomlMode(colors)
		doc.Modes, doc.ShownMode = []string{mode}, mode
		palettes[mode] = omarchy.PaletteFromColorsToml(colors)
	} else if kitty := readShown(layers, "kitty.conf"); kitty != "" {
		slots, bg, _ := omarchy.ParseKittyConf(kitty)
		mode := omarchy.ModeDark
		if isLightColor(bg) {
			mode = omarchy.ModeLight
		}
		doc.Modes, doc.ShownMode = []string{mode}, mode
		palettes[mode] = omarchy.ThemePalette{Colors: slots, Extended: map[string]string{}, Native: map[string]string{}}
	} else {
		return nil, fmt.Errorf("theme %q has no colors", name)
	}

	for mode, palette := range palettes {
		palettes[mode] = completed(palette)
	}
	if doc.Source != nil {
		// What the editor holds now, so that a save finds what the user changed.
		doc.Source.Baseline = map[string]SourcePalette{}
		for mode, palette := range palettes {
			doc.Source.Baseline[mode] = sourcePaletteOf(palette)
		}
	}

	sources := make([]string, 0, len(layers))
	for _, layer := range layers {
		sources = append(sources, layer.dir)
	}
	slices.Reverse(sources)
	refused := map[string]bool{}
	for _, mode := range doc.Modes {
		palette := palettes[mode]
		wallpapers := []DocumentWallpaper{}
		for _, wallpaper := range omarchy.ModeWallpapers(name, sources, mode) {
			// Omarchy reads the mode folders only of a theme with a theme.toml.
			if dir := filepath.Base(filepath.Dir(wallpaper.Path)); doc.Source == nil && (dir == omarchy.ModeLight || dir == omarchy.ModeDark) {
				continue
			}
			if rel, through := throughLink(layers, wallpaper.Path); through && !trusted {
				refused[rel] = true
				continue
			}
			if link, out := wallpaperLink(wallpaper.Path); out && !link.allowed {
				if !slices.Contains(doc.LinksLeftOut, link.rel) {
					doc.LinksLeftOut = append(doc.LinksLeftOut, link.rel)
				}
				continue
			}
			// After the link checks, which name what they refuse.
			if !media.IsThemeWallpaper(wallpaper.Path) {
				continue
			}
			wallpapers = append(wallpapers, DocumentWallpaper{Path: wallpaper.Path, Shared: wallpaper.Shared && len(doc.Modes) > 1})
		}
		doc.Palettes[mode] = ModePalette{
			Palette:        slices.Clone(palette.Colors[:]),
			ExtendedColors: palette.Extended,
			NativeColors:   palette.Native,
			Wallpapers:     wallpapers,
		}
	}
	if doc.Source != nil {
		for rel := range refused {
			if !slices.Contains(doc.Source.LeftOut, rel) {
				doc.Source.LeftOut = append(doc.Source.LeftOut, rel)
			}
		}
		slices.Sort(doc.Source.LeftOut)
	}
	slices.Sort(doc.LinksLeftOut)
	return doc, nil
}

// completed gives the editor a color for every slot, as it needs one, where
// the theme leaves one to each app.
func completed(p omarchy.ThemePalette) omarchy.ThemePalette {
	for i := range p.Colors {
		if color.IsHexColor(p.Colors[i]) {
			continue
		}
		fallback := 7
		if i == 0 || i == 8 {
			fallback = 0
		} else if i > 8 && color.IsHexColor(p.Colors[i-8]) {
			fallback = i - 8
		}
		p.Colors[i] = p.Colors[fallback]
	}
	p.Extended = maps.Clone(p.Extended)
	maps.DeleteFunc(p.Extended, func(_, value string) bool { return value == "" })
	return p
}

// throughLink reports whether a file of a theme folder is reached through a
// symlink below that folder, and its path there.
func throughLink(layers []themeLayer, file string) (string, bool) {
	for _, layer := range layers {
		rel, err := filepath.Rel(layer.dir, file)
		if err != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
			continue
		}
		resolved, err := filepath.EvalSymlinks(file)
		root, rootErr := filepath.EvalSymlinks(layer.dir)
		return filepath.ToSlash(rel), err != nil || rootErr != nil || resolved != filepath.Join(root, rel)
	}
	return "", false
}

func hasWindowFrame(text string) bool {
	var values map[string]any
	if err := toml.Unmarshal([]byte(text), &values); err != nil {
		return false
	}
	for _, table := range []any{values, values[omarchy.ModeLight], values[omarchy.ModeDark]} {
		top, _ := table.(map[string]any)
		windows, _ := top["windows"].(map[string]any)
		if _, ok := windows["frame"]; ok {
			return true
		}
	}
	return false
}
