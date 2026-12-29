package omarchy

// A port of how Omarchy reads theme.toml: load() and colors_toml() of
// bin/omarchy-theme-unpack, and parseColorsFile() and resolveColors() of
// cmd/omarchy-theme/color.go. TestThemeFileConformance holds it to the tool.

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

var (
	reThemeKey   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
	reThemeColor = regexp.MustCompile(`^(?:#[0-9A-Fa-f]{6}(?:[0-9A-Fa-f]{2})?|rgb\([0-9A-Fa-f]{6}\)|rgba\([0-9A-Fa-f]{8}\))$`)
	reSixHex     = regexp.MustCompile(`[0-9A-Fa-f]{6}`)
	reHyprText   = regexp.MustCompile(`^[A-Za-z0-9_ #(),.+/%-]*$`)
)

var themeModes = []string{ModeLight, ModeDark}

func otherMode(mode string) string {
	if mode == ModeLight {
		return ModeDark
	}
	return ModeLight
}

func tableOf(value any) map[string]any {
	table, _ := value.(map[string]any)
	return table
}

// lookupPath returns the value at path, through tables only.
func lookupPath(table map[string]any, path []string) (any, bool) {
	for _, part := range path[:len(path)-1] {
		if table = tableOf(table[part]); table == nil {
			return nil, false
		}
	}
	value, ok := table[path[len(path)-1]]
	return value, ok
}

func mergeTables(base, over map[string]any) map[string]any {
	merged := maps.Clone(base)
	if merged == nil {
		merged = map[string]any{}
	}
	for key, value := range over {
		sub, isTable := value.(map[string]any)
		if have := tableOf(merged[key]); isTable && have != nil {
			merged[key] = mergeTables(have, sub)
		} else {
			merged[key] = value
		}
	}
	return merged
}

// themeLayout is which modes a theme has, and what each one reads.
type themeLayout struct {
	modes     []string // light before dark
	preferred string   // the mode of the shared palette, else theme.mode
	documents map[string]map[string]any
}

func (l themeLayout) shown(chosen string) string {
	for _, mode := range append([]string{chosen, l.preferred}, l.modes...) {
		if slices.Contains(l.modes, mode) {
			return mode
		}
	}
	return ""
}

func layoutOf(values map[string]any) themeLayout {
	document := maps.Clone(values)
	theme := tableOf(document["theme"])
	variants := map[string]map[string]any{}
	delete(document, "theme")
	layout := themeLayout{documents: map[string]map[string]any{}}
	for _, mode := range themeModes {
		variants[mode] = tableOf(document[mode])
		delete(document, mode)
		if len(tableOf(variants[mode]["colors"])) > 0 {
			layout.modes = append(layout.modes, mode)
		}
	}
	if colors, ok := document["colors"]; ok {
		table := tableOf(colors)
		if table == nil {
			table = map[string]any{}
		}
		document["colors"] = table
	}
	if mode, _ := theme["mode"].(string); mode == ModeLight || mode == ModeDark {
		layout.preferred = mode
	}
	if shared := tableOf(document["colors"]); len(shared) > 0 {
		if layout.preferred == "" {
			if len(layout.modes) == 1 {
				layout.preferred = otherMode(layout.modes[0])
			} else {
				layout.preferred = modeOf(shared)
			}
		}
		if !slices.Contains(layout.modes, layout.preferred) {
			layout.modes = append(layout.modes, layout.preferred)
			slices.SortFunc(layout.modes, func(a, b string) int { return slices.Index(themeModes, a) - slices.Index(themeModes, b) })
		}
	}
	for _, mode := range layout.modes {
		layout.documents[mode] = mergeTables(document, variants[mode])
	}
	return layout
}

func modeOf(colors map[string]any) string {
	for _, key := range []string{"background", "bg", "color0"} {
		var value string
		switch v := colors[key].(type) {
		case nil:
		case string:
			value = v
		case bool:
		default:
			if s := fmt.Sprint(v); s != "0" && s != "[]" && s != "map[]" {
				value = s
			}
		}
		if value == "" {
			continue
		}
		if hex := reSixHex.FindString(value); hex != "" && isLightHex(hex) {
			return ModeLight
		}
		return ModeDark
	}
	return ModeDark
}

func isLightHex(hex string) bool {
	r, g, b := hexChannels(hex)
	return r+g+b > 382
}

func hexChannels(hex string) (int, int, int) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) < 6 {
		return 0, 0, 0
	}
	n, err := strconv.ParseUint(hex[:6], 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff)
}

// themeValue is what colors_toml writes for one [colors] entry, and whether it
// writes it at all.
func themeValue(key string, value any) (string, bool) {
	s, ok := value.(string)
	if !ok || key == "mode" || !reThemeKey.MatchString(key) {
		return "", false
	}
	if strings.HasPrefix(key, "hyprland_") && reHyprText.MatchString(s) {
		return s, true
	}
	if reThemeColor.MatchString(s) {
		return "#" + reSixHex.FindString(s), true
	}
	return "", false
}

// IsThemeColor reports whether Omarchy takes value as a color of a theme.toml.
func IsThemeColor(value string) bool { return reThemeColor.MatchString(value) }

// rawColors is the colors.toml a mode's [colors] gives, before the fallbacks.
func rawColors(colors map[string]any, mode string) map[string]string {
	raw := map[string]string{}
	if mode != "" {
		raw["mode"] = mode
	}
	for key, value := range colors {
		if written, ok := themeValue(key, value); ok {
			raw[key] = written
		}
	}
	return raw
}

var reValidColorValue = regexp.MustCompile(`^[A-Za-z0-9#(),._+/% -]*$`)

// readColorsToml reads a colors.toml line by line, as omarchy-theme-color does.
func readColorsToml(content string) (keys []string, colors map[string]string) {
	colors = map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		key, value, _ := strings.Cut(strings.TrimRight(line, "\r"), "=")
		key = strings.Map(func(r rune) rune {
			if r == '"' || r == '\'' || r == ' ' {
				return -1
			}
			return r
		}, key)
		if key == "" || strings.HasPrefix(key, "#") {
			continue
		}
		if i := strings.IndexAny(value, "\"'"); i >= 0 {
			value = value[i+1:]
			if end := strings.IndexAny(value, "\"'"); end >= 0 {
				value = value[:end]
			}
		} else {
			value = strings.TrimFunc(value, unicode.IsSpace)
		}
		if !nativeColorKeyPattern.MatchString(key) || !reValidColorValue.MatchString(value) {
			continue
		}
		if _, seen := colors[key]; !seen {
			keys = append(keys, key)
		}
		colors[key] = value
	}
	return keys, colors
}

var legacyPalettePairs = [][2]string{
	{"background", "bg"},
	{"dark_background", "dark_bg"},
	{"darker_background", "darker_bg"},
	{"lighter_background", "lighter_bg"},
	{"foreground", "fg"},
	{"dark_foreground", "dark_fg"},
	{"light_foreground", "light_fg"},
	{"bright_foreground", "bright_fg"},
}

var semanticAnsiPairs = [][2]string{
	{"background", "color0"},
	{"red", "color1"},
	{"green", "color2"},
	{"yellow", "color3"},
	{"blue", "color4"},
	{"magenta", "color5"},
	{"cyan", "color6"},
	{"foreground", "color7"},
	{"muted", "color8"},
	{"bright_red", "color9"},
	{"bright_green", "color10"},
	{"bright_yellow", "color11"},
	{"bright_blue", "color12"},
	{"bright_magenta", "color13"},
	{"bright_cyan", "color14"},
	{"bright_foreground", "color15"},
}

// resolvedPalette is every key omarchy-theme-color gives, with the raw key each
// one came from, or "" for a computed shade.
type resolvedPalette struct {
	colors map[string]string
	origin map[string]string
}

func resolvePalette(raw map[string]string) resolvedPalette {
	c, origin := maps.Clone(raw), map[string]string{}
	if c == nil {
		c = map[string]string{}
	}
	for key := range c {
		origin[key] = key
	}
	set := func(key, value, from string) { c[key], origin[key] = value, from }
	alias := func(key, fallback string) {
		if c[key] == "" {
			set(key, c[fallback], origin[fallback])
		}
	}
	firstOf := func(key string, fallbacks ...string) {
		if c[key] != "" {
			return
		}
		for _, fallback := range fallbacks {
			if c[fallback] != "" {
				set(key, c[fallback], origin[fallback])
				return
			}
		}
		set(key, "", "")
	}
	mix := func(key, from, with string, percent int) {
		if c[key] == "" {
			set(key, mixColors(c[from], with, percent), "")
		}
	}

	for _, pair := range legacyPalettePairs {
		alias(pair[0], pair[1])
	}
	alias("background", "color0")
	alias("foreground", "color7")
	if c["background"] != "" {
		set("color0", c["background"], origin["background"])
	}
	if c["foreground"] != "" {
		set("color7", c["foreground"], origin["foreground"])
	}
	for _, pair := range semanticAnsiPairs {
		if pair[0] != "background" && pair[0] != "foreground" && pair[0] != "muted" && pair[0] != "bright_foreground" {
			alias(pair[0], pair[1])
		}
	}
	alias("magenta", "purple")
	alias("bright_magenta", "bright_purple")

	firstOf("light_foreground", "color7", "foreground")
	firstOf("bright_foreground", "color15", "foreground")
	set("cursor", c["bright_foreground"], origin["bright_foreground"])
	firstOf("lighter_background", "color0", "background")
	firstOf("dark_foreground", "color8", "foreground")
	firstOf("muted", "color8", "dark_foreground")
	firstOf("selection", "selection_background", "color8", "color0", "background")
	alias("selection_background", "selection")
	alias("selection_foreground", "bright_foreground")
	alias("orange", "yellow")
	mix("brown", "orange", "#000000", 50)
	mix("dark_background", "background", "#000000", 25)
	mix("darker_background", "background", "#000000", 50)
	for _, hue := range []string{"red", "yellow", "green", "cyan", "blue", "magenta"} {
		mix("bright_"+hue, hue, "#ffffff", 20)
	}
	alias("purple", "magenta")
	alias("bright_purple", "bright_magenta")
	for _, pair := range semanticAnsiPairs {
		alias(pair[1], pair[0])
	}
	alias("accent", "color4")
	for _, pair := range legacyPalettePairs {
		if c[pair[0]] != "" {
			set(pair[1], c[pair[0]], origin[pair[0]])
		}
	}

	alias("mode", "theme_type")
	if c["mode"] == "" {
		c["mode"] = ModeDark
		if len(c["background"]) == 7 && c["background"][0] == '#' && reSixHex.MatchString(c["background"]) && isLightHex(c["background"]) {
			c["mode"] = ModeLight
		}
	}
	c["theme_type"] = c["mode"]
	return resolvedPalette{colors: c, origin: origin}
}

// mixColors blends percent of end into start with omarchy-theme-color's integer
// rounding. A color it can't read counts as black.
func mixColors(start, end string, percent int) string {
	channels := func(color string) (int, int, int) {
		hex := strings.TrimPrefix(color, "#")
		if len(hex) != 6 || !reSixHex.MatchString(hex) {
			return 0, 0, 0
		}
		return hexChannels(hex)
	}
	sr, sg, sb := channels(start)
	er, eg, eb := channels(end)
	scaled := percent * 100
	blend := func(s, e int) int { return (s*(10000-scaled) + e*scaled + 5000) / 10000 }
	return fmt.Sprintf("#%02x%02x%02x", blend(sr, er), blend(sg, eg), blend(sb, eb))
}

// slotKeys are the palette keys that Omarchy's terminals read for the 16 slots.
var slotKeys = [16]string{
	"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
	"muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
}

// extendedKeys maps Aether's names of the other editable colors to Omarchy's.
var extendedKeys = [][2]string{
	{"accent", "accent"},
	{"cursor", "cursor"},
	{"selection", "selection"},
	{"selection_foreground", "selection_foreground"},
	{"selection_background", "selection_background"},
	{"muted", "muted"},
	{"dark_bg", "dark_background"},
	{"darker_bg", "darker_background"},
	{"lighter_bg", "lighter_background"},
	{"dark_fg", "dark_foreground"},
	{"light_fg", "light_foreground"},
	{"bright_fg", "bright_foreground"},
	{"orange", "orange"},
	{"brown", "brown"},
}

func isNativeKey(key string) bool {
	_, editable := editableColorKeys[key]
	return !editable && !nativePaletteKeys[key] && !ansiColorKeyPattern.MatchString(key)
}

func paletteOf(raw, resolved map[string]string) ThemePalette {
	p := ThemePalette{Extended: map[string]string{}, Native: map[string]string{}}
	for i, key := range slotKeys {
		p.Colors[i] = resolved[key]
	}
	for _, pair := range extendedKeys {
		p.Extended[pair[0]] = resolved[pair[1]]
	}
	for key, value := range raw {
		if isNativeKey(key) {
			p.Native[key] = value
		}
	}
	return p
}

// PaletteFromColorsToml is a rendered colors.toml as Omarchy resolves it, the
// form ThemeEdits.Palettes takes.
func PaletteFromColorsToml(content string) ThemePalette {
	_, raw := readColorsToml(content)
	return paletteOf(raw, resolvePalette(raw).colors)
}

// normalColor makes two spellings of one opaque color compare equal. Other
// values come back as they are.
func normalColor(value string) string {
	if reThemeColor.MatchString(value) {
		return "#" + strings.ToLower(reSixHex.FindString(value))
	}
	return value
}

func sameColor(a, b string) bool { return normalColor(a) == normalColor(b) }
