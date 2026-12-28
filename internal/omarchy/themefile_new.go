package omarchy

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ThemeTomlHolds reports whether a theme.toml can hold a rendered colors.toml
// without changing any color (C20). Omarchy reads theme.toml colors as opaque
// #rrggbb, and drops other text unless the key starts with hyprland_.
func ThemeTomlHolds(colorsToml string) bool {
	keys, raw := readColorsToml(colorsToml)
	for _, key := range keys {
		if key == "mode" {
			if raw[key] != ModeLight && raw[key] != ModeDark {
				return false
			}
			continue
		}
		if written, ok := themeValue(key, raw[key]); !ok || written != raw[key] {
			return false
		}
	}
	colors := resolvePalette(raw).colors
	return colors["background"] != "" && colors["foreground"] != ""
}

// newThemeFile writes each mode's colors from its colors.toml, then the picks.
func newThemeFile(theme NewTheme) (string, error) {
	if _, ok := theme.Colors[theme.Mode]; !ok || theme.Mode != ModeLight && theme.Mode != ModeDark {
		return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: "theme", Key: "mode"}
	}
	for mode := range theme.Colors {
		if mode != ModeLight && mode != ModeDark {
			return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: mode}
		}
	}

	var b strings.Builder
	section := func(name string) {
		b.WriteString("\n[" + name + "]\n")
	}
	entry := func(key string, value any) {
		b.WriteString(renderKey([]string{key}) + " = " + renderValue(value, "") + "\n")
	}
	b.WriteString("[theme]\n")
	entry("mode", theme.Mode)

	wanted := map[string]map[string]string{}
	for _, mode := range themeModes {
		content, ok := theme.Colors[mode]
		if !ok {
			continue
		}
		name := "colors"
		if len(theme.Colors) > 1 {
			name = mode + ".colors"
		}
		section(name)
		keys, raw := readColorsToml(content)
		accepted := map[string]string{"mode": mode}
		for _, key := range keys {
			// What Omarchy would drop stays in the colors.toml beside this file.
			if _, ok := themeValue(key, raw[key]); ok && key != "theme_type" {
				entry(key, raw[key])
				accepted[key] = raw[key]
			}
		}
		wanted[mode] = accepted
	}

	look := theme.Look
	if look == nil {
		look = &LookSettings{}
	}
	palettes := map[string]resolvedPalette{}
	for mode, raw := range wanted {
		palettes[mode] = resolvePalette(rawColorsOf(raw, mode))
	}
	for _, mode := range lookLayers {
		written := ""
		for key := range look.layer(mode) {
			if _, ok := lookSpecOf(key); !ok {
				return "", unsafeEdit(lookPath(mode, key))
			}
		}
		for _, spec := range lookSpecs {
			setting, ok := look.layer(mode)[spec.key]
			if !ok || setting.State != LookOK {
				continue
			}
			path := lookPath(mode, spec.key)
			value, ok := spec.wanted(setting.Value)
			if ok && spec.kind == lookGradient {
				for name, palette := range palettes {
					if mode == "" || mode == name {
						ok = ok && validGradient(value.(string), palette.colors)
					}
				}
			}
			if !ok {
				return "", unsafeEdit(path)
			}
			if table := strings.Join(path[:len(path)-1], "."); table != written {
				section(table)
				written = table
			}
			entry(path[len(path)-1], tomlLook(value))
		}
	}

	if theme.BrowserColor != "" {
		if !reThemeColor.MatchString(theme.BrowserColor) {
			return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: "browser", Key: "color"}
		}
		section("browser")
		entry("color", "#"+reSixHex.FindString(theme.BrowserColor))
	}
	if theme.Neovim != "" {
		preset, ok := parseNeovimPreset(theme.Neovim)
		if !ok {
			return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: "neovim"}
		}
		section("neovim")
		entry("plugin", preset.plugin)
		entry("colorscheme", preset.colorscheme)
		if len(preset.options) > 0 {
			entry("options", preset.options)
		}
	}

	text := b.String()
	doc, err := parseTomlDoc(text)
	if err != nil {
		return "", &ThemeFileError{Code: ErrUnsafeEdit}
	}
	now := analyzeTheme(doc)
	if err := now.usable(theme.Mode); err != nil {
		return "", err
	}
	if len(now.layout.modes) != len(theme.Colors) || now.layout.shown("") != theme.Mode {
		return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: "theme", Key: "mode"}
	}
	for mode := range theme.Colors {
		if !maps.Equal(now.resolved[mode].colors, palettes[mode].colors) {
			return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: mode + ".colors"}
		}
	}
	return text, nil
}

// rawColorsOf is the colors.toml these accepted entries come back as.
func rawColorsOf(entries map[string]string, mode string) map[string]string {
	colors := map[string]any{}
	for key, value := range entries {
		colors[key] = value
	}
	return rawColors(colors, mode)
}

// --- Untrusted themes ---

// untrustedSections are what omarchy-theme-unpack --untrusted ignores: they
// name editor plugins, which run code.
var untrustedSections = []string{"neovim", "vscode"}

func sanitizeThemeFile(text string) (string, []string, error) {
	ed, err := newTomlEditor(text)
	if err != nil {
		return "", nil, err
	}
	var removed []string
	for _, layer := range []string{"", ModeLight, ModeDark} {
		for _, name := range untrustedSections {
			path := []string{name}
			if layer != "" {
				path = []string{layer, name}
			}
			if _, ok := lookupPath(ed.want, path); !ok {
				continue
			}
			if err := ed.removeTree(path); err != nil {
				return "", nil, err
			}
			removed = append(removed, strings.Join(path, "."))
		}
	}
	if len(removed) == 0 {
		return text, nil, nil
	}
	clean, err := ed.result()
	if err != nil {
		return "", nil, err
	}
	for _, path := range removed {
		if _, ok := lookupPath(ed.doc.values, strings.Split(path, ".")); ok {
			return "", nil, unsafeEdit(strings.Split(path, "."))
		}
	}
	slices.Sort(removed)
	return clean, removed, nil
}

// --- Neovim presets ---

type neovimPreset struct {
	plugin, colorscheme string
	options             map[string]any // in the types go-toml decodes to
}

func (p neovimPreset) equals(section map[string]any) bool {
	plugin, _ := section["plugin"].(string)
	colorscheme, _ := section["colorscheme"].(string)
	return plugin == p.plugin && colorscheme == p.colorscheme &&
		sameToml(pruneEmpty(tableOf(section["options"])), pruneEmpty(p.options))
}

// NeovimPresetFits reports whether [neovim] gives the same setup as a Neovim
// preset (C21): a plugin, plain options and a colorscheme, with nothing else.
func NeovimPresetFits(source string) bool {
	_, ok := parseNeovimPreset(source)
	return ok
}

var (
	reLuaToken   = regexp.MustCompile(`^(?:\s+|("[ !#-\[\]-~]*")|(-?[0-9]+(?:\.[0-9]+)?\b)|([A-Za-z_][A-Za-z0-9_]*)|([{}\[\]=,;]))`)
	rePluginName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_.-]+$`)
	reSchemeName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	reLuaName    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type luaReader struct {
	tokens []string
	depth  int
}

func (r *luaReader) next() string {
	if len(r.tokens) == 0 {
		return ""
	}
	token := r.tokens[0]
	r.tokens = r.tokens[1:]
	return token
}

func (r *luaReader) peek(n int) string {
	if n >= len(r.tokens) {
		return ""
	}
	return r.tokens[n]
}

// luaTable is a table constructor: its positional and its named fields.
type luaTable struct {
	listed []any
	named  map[string]any
}

// value reads a literal.
func (r *luaReader) value() (any, bool) {
	switch token := r.next(); {
	case token == "true", token == "false":
		return token == "true", true
	case strings.HasPrefix(token, `"`):
		return token[1 : len(token)-1], true
	case token == "{":
		if r.depth++; r.depth > 8 {
			return nil, false
		}
		defer func() { r.depth-- }()
		table := luaTable{named: map[string]any{}}
		for r.peek(0) != "}" {
			key, keyed := "", false
			if r.peek(0) == "[" && strings.HasPrefix(r.peek(1), `"`) && r.peek(2) == "]" && r.peek(3) == "=" {
				r.next()
				quoted := r.next()
				key, keyed = quoted[1:len(quoted)-1], true
				r.next()
				r.next()
			} else if r.peek(1) == "=" {
				key, keyed = r.next(), true
				r.next()
				if !reLuaName.MatchString(key) || luaReserved[key] {
					return nil, false
				}
			}
			item, ok := r.value()
			if !ok {
				return nil, false
			}
			if !keyed {
				table.listed = append(table.listed, item)
			} else if _, twice := table.named[key]; twice {
				return nil, false
			} else {
				table.named[key] = item
			}
			if r.peek(0) == "," || r.peek(0) == ";" {
				r.next()
			} else if r.peek(0) != "}" {
				return nil, false
			}
		}
		r.next()
		return table, true
	case token != "" && (token[0] == '-' || token[0] >= '0' && token[0] <= '9'):
		if n, err := strconv.ParseInt(token, 10, 64); err == nil {
			return n, true
		}
		f, err := strconv.ParseFloat(token, 64)
		return f, err == nil && strings.Contains(token, ".")
	}
	return nil, false
}

// tomlOf turns a Lua literal into TOML's types. A table with both kinds of
// field has no TOML form. An empty one is a table.
func tomlOf(value any) (any, bool) {
	table, isTable := value.(luaTable)
	if !isTable {
		return value, true
	}
	if len(table.listed) == 0 {
		named := map[string]any{}
		for key, item := range table.named {
			converted, ok := tomlOf(item)
			if !ok {
				return nil, false
			}
			named[key] = converted
		}
		return named, true
	}
	if len(table.named) > 0 {
		return nil, false
	}
	listed := make([]any, len(table.listed))
	for i, item := range table.listed {
		converted, ok := tomlOf(item)
		if !ok {
			return nil, false
		}
		listed[i] = converted
	}
	return listed, true
}

var luaReserved = map[string]bool{
	"and": true, "break": true, "do": true, "else": true, "elseif": true, "end": true, "false": true,
	"for": true, "function": true, "goto": true, "if": true, "in": true, "local": true, "nil": true,
	"not": true, "or": true, "repeat": true, "return": true, "then": true, "true": true, "until": true, "while": true,
}

// parseNeovimPreset accepts exactly the shape omarchy-theme-unpack writes:
//
//	return {
//	  { "owner/plugin", priority = 1000, opts = { ... } },
//	  { "LazyVim/LazyVim", opts = { colorscheme = "name" } },
//	}
//
// Comments, functions and any other key are refused.
func parseNeovimPreset(source string) (neovimPreset, bool) {
	var preset neovimPreset
	r := &luaReader{}
	for source != "" {
		token := reLuaToken.FindString(source)
		if token == "" {
			return preset, false
		}
		source = source[len(token):]
		if token = strings.TrimSpace(token); token != "" {
			r.tokens = append(r.tokens, token)
		}
	}
	if r.next() != "return" {
		return preset, false
	}
	value, ok := r.value()
	specs, isTable := value.(luaTable)
	if !ok || !isTable || len(r.tokens) != 0 || len(specs.named) != 0 || len(specs.listed) != 2 {
		return preset, false
	}
	// A spec is one plugin name and these fields.
	spec := func(value any, fields ...string) (string, map[string]any, bool) {
		table, ok := value.(luaTable)
		if !ok || len(table.listed) != 1 || len(table.named) != len(fields) {
			return "", nil, false
		}
		for _, field := range fields {
			if _, ok := table.named[field]; !ok {
				return "", nil, false
			}
		}
		name, ok := table.listed[0].(string)
		return name, table.named, ok
	}
	plugin, own, ok := spec(specs.listed[0], "priority", "opts")
	if !ok || !rePluginName.MatchString(plugin) || own["priority"] != int64(1000) {
		return preset, false
	}
	distro, lazy, ok := spec(specs.listed[1], "opts")
	if !ok || distro != "LazyVim/LazyVim" {
		return preset, false
	}
	options, ok := tomlOf(own["opts"])
	if !ok || tableOf(options) == nil {
		return preset, false
	}
	scheme, ok := tomlOf(lazy["opts"])
	if !ok || len(tableOf(scheme)) != 1 {
		return preset, false
	}
	name, ok := tableOf(scheme)["colorscheme"].(string)
	if !ok || !reSchemeName.MatchString(name) {
		return preset, false
	}
	return neovimPreset{plugin: plugin, colorscheme: name, options: tableOf(options)}, true
}
