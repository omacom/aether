package omarchy

import (
	"maps"
	"reflect"
	"slices"
	"strings"
)

// themeAnalysis is a theme.toml as Omarchy reads it.
type themeAnalysis struct {
	doc      *tomlDoc
	layout   themeLayout
	raw      map[string]map[string]string // colors.toml by mode, before fallbacks
	resolved map[string]resolvedPalette
}

func analyzeTheme(doc *tomlDoc) themeAnalysis {
	a := themeAnalysis{doc: doc, layout: layoutOf(doc.values), raw: map[string]map[string]string{}, resolved: map[string]resolvedPalette{}}
	for _, mode := range a.layout.modes {
		a.raw[mode] = rawColors(tableOf(a.layout.documents[mode]["colors"]), mode)
		a.resolved[mode] = resolvePalette(a.raw[mode])
	}
	return a
}

// usable is nil when Omarchy takes the theme in the mode it would show.
func (a themeAnalysis) usable(chosen string) error {
	mode := a.layout.shown(chosen)
	for _, key := range []string{"background", "foreground"} {
		if mode == "" || a.resolved[mode].colors[key] == "" {
			return &ThemeFileError{Code: ErrDamaged, Section: "colors", Key: key}
		}
	}
	return nil
}

// --- The edit ---

type themeEdit struct {
	*tomlEditor
	before themeAnalysis

	modes     []string // wanted
	def       string   // wanted mode without a user's choice
	preferred string   // theme.mode to pin, when the file would no longer give def

	// intent is what each mode's resolved keys have to be afterwards.
	intent  map[string]map[string]string
	origin  map[string]map[string]string
	natives map[string][]string // wanted native keys by mode
	added   string              // the mode this edit creates

	movedFrom, movedTo string
}

func (ed *themeEdit) analyze() themeAnalysis { return analyzeTheme(ed.doc) }

func (f *ThemeFile) edit(changes ThemeEdits) (string, error) {
	tomlEd, err := newTomlEditor(f.Text)
	if err != nil {
		return "", err
	}
	ed := &themeEdit{
		tomlEditor: tomlEd,
		before:     analyzeTheme(tomlEd.doc),
		intent:     map[string]map[string]string{},
		origin:     map[string]map[string]string{},
		natives:    map[string][]string{},
	}
	if err := ed.before.usable(f.Mode); err != nil {
		return "", err
	}
	ed.modes = slices.Clone(ed.before.layout.modes)
	ed.def = ed.before.layout.shown("")
	ed.preferred = ed.before.layout.preferred
	if !slices.Contains(ed.modes, ed.preferred) {
		ed.preferred = ed.def
	}
	for mode := range changes.Palettes {
		if mode != ModeLight && mode != ModeDark {
			return "", &ThemeFileError{Code: ErrUnsafeEdit, Section: mode}
		}
	}

	if err := ed.editLook(changes.Look); err != nil {
		return "", err
	}
	if err := ed.changeMode(changes.Mode); err != nil {
		return "", err
	}
	if err := ed.editPalettes(changes.Palettes); err != nil {
		return "", err
	}
	if err := ed.editBrowser(changes.BrowserColor); err != nil {
		return "", err
	}
	if err := ed.editNeovim(changes.Neovim); err != nil {
		return "", err
	}
	if !ed.changed {
		return f.Text, nil
	}
	text, err := ed.result()
	if err != nil {
		return "", err
	}
	if err := ed.verify(changes); err != nil {
		return "", err
	}
	return text, nil
}

// movedLayer is where a layer of the loaded file is after a mode change.
func (ed *themeEdit) movedLayer(mode string) string {
	if mode != "" && mode == ed.movedFrom {
		return ed.movedTo
	}
	return mode
}

func (ed *themeEdit) editLook(wanted *LookSettings) error {
	if wanted == nil {
		return nil
	}
	current := readLook(ed.doc, ed.before.layout, ed.before.resolved)
	for _, mode := range lookLayers {
		for key := range wanted.layer(mode) {
			if _, ok := lookSpecOf(key); !ok {
				return unsafeEdit(lookPath(mode, key))
			}
		}
		for _, spec := range lookSpecs {
			path := lookPath(mode, spec.key)
			want, wanted := wanted.layer(mode)[spec.key]
			have, has := current.layer(mode)[spec.key]
			switch {
			case !wanted:
				if has && have.State != LookLocked {
					if err := ed.remove(path); err != nil {
						return err
					}
				}
			case want.State != LookOK:
			default:
				value, ok := spec.wanted(want.Value)
				if !ok || has && have.State == LookLocked {
					return ed.refuse(path)
				}
				if has && have.State == LookOK && reflect.DeepEqual(have.Value, value) {
					continue
				}
				if err := ed.set(path, tomlLook(value)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// wanted checks a value to be written. A gradient's names are checked at the
// end, against the palette the file then has.
func (spec lookSpec) wanted(value any) (any, bool) {
	if spec.kind == lookGradient {
		s, ok := value.(string)
		return s, ok
	}
	return spec.look(value, nil, false)
}

// changeMode makes a one-palette theme a theme of the other mode.
func (ed *themeEdit) changeMode(mode string) error {
	if mode == "" || len(ed.modes) == 1 && mode == ed.modes[0] {
		return nil
	}
	if len(ed.modes) != 1 || mode != ModeLight && mode != ModeDark {
		return ed.refuse([]string{"theme", "mode"})
	}
	old := ed.modes[0]
	_, hasOld := ed.want[old]
	if _, hasNew := ed.want[mode]; hasOld && hasNew {
		return unsafeEdit([]string{mode})
	}
	if hasOld {
		if err := ed.renameTop(old, mode); err != nil {
			return err
		}
	}
	_, declared := lookupPath(ed.want, []string{"theme", "mode"})
	if declared || len(tableOf(ed.want["colors"])) > 0 {
		if err := ed.set([]string{"theme", "mode"}, mode); err != nil {
			return err
		}
	}
	ed.movedFrom, ed.movedTo = old, mode
	ed.modes, ed.def, ed.preferred = []string{mode}, mode, mode
	return nil
}

// paletteKeys is the order colors are written in. Keys that others fall back to
// come first.
var paletteKeys = []string{
	"background", "foreground", "accent",
	"red", "green", "yellow", "blue", "magenta", "cyan",
	"dark_foreground", "muted",
	"bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
	"selection_background", "selection", "selection_foreground",
	"light_foreground", "lighter_background", "dark_background", "darker_background",
	"orange", "brown",
}

// keyAliases are the names that say the same as key.
func keyAliases(key string) []string {
	aliases := []string{key}
	for _, pairs := range [][][2]string{legacyPalettePairs, semanticAnsiPairs, {{"magenta", "purple"}, {"bright_magenta", "bright_purple"}}} {
		for _, pair := range pairs {
			if pair[0] == key {
				aliases = append(aliases, pair[1])
			}
		}
	}
	return aliases
}

// wantedColors turns a ThemePalette into Omarchy's keys, leaving out what it
// does not give. cursor is left out too: Omarchy makes it bright_foreground.
func wantedColors(mode string, p ThemePalette, current map[string]string) (map[string]string, error) {
	wanted := map[string]string{}
	add := func(key, value string) error {
		if value == "" {
			return nil
		}
		if !reThemeColor.MatchString(value) {
			return unsafeEdit([]string{mode, "colors", key})
		}
		value = "#" + reSixHex.FindString(value)
		if have, ok := wanted[key]; ok && !sameColor(have, value) {
			// muted and bright_foreground are both a slot and an extended
			// color: the one that was changed counts.
			switch {
			case sameColor(have, current[key]):
			case sameColor(value, current[key]):
				return nil
			default:
				return unsafeEdit([]string{mode, "colors", key})
			}
		}
		wanted[key] = value
		return nil
	}
	for i, key := range slotKeys {
		if err := add(key, p.Colors[i]); err != nil {
			return nil, err
		}
	}
	for _, pair := range extendedKeys {
		if pair[0] == "cursor" {
			continue
		}
		if err := add(pair[1], p.Extended[pair[0]]); err != nil {
			return nil, err
		}
	}
	for key, value := range p.Native {
		if !isNativeKey(key) {
			return nil, unsafeEdit([]string{mode, "colors", key})
		}
		written, ok := themeValue(key, value)
		if !ok {
			return nil, unsafeEdit([]string{mode, "colors", key})
		}
		wanted[key] = written
	}
	return wanted, nil
}

func (ed *themeEdit) editPalettes(palettes map[string]ThemePalette) error {
	// The loaded modes, under the names they now have.
	for _, old := range ed.before.layout.modes {
		mode := ed.movedLayer(old)
		current := ed.before.resolved[old].colors
		ed.origin[mode] = ed.before.resolved[old].origin
		for key := range ed.before.raw[old] {
			if isNativeKey(key) {
				ed.natives[mode] = append(ed.natives[mode], key)
			}
		}
		palette, edited := palettes[mode]
		if !edited {
			// Nothing of an untouched mode may move, ANSI names included.
			ed.intent[mode] = maps.Clone(current)
			delete(ed.intent[mode], "mode")
			delete(ed.intent[mode], "theme_type")
			continue
		}
		wanted, err := wantedColors(mode, palette, current)
		if err != nil {
			return err
		}
		for _, key := range ed.natives[mode] {
			if _, ok := wanted[key]; !ok {
				wanted[key] = current[key]
			}
		}
		for key := range wanted {
			if isNativeKey(key) && !slices.Contains(ed.natives[mode], key) {
				ed.natives[mode] = append(ed.natives[mode], key)
			}
		}
		ed.intent[mode] = wanted
	}

	for _, mode := range themeModes {
		palette, ok := palettes[mode]
		if !ok || slices.Contains(ed.modes, mode) {
			continue
		}
		if err := ed.addPalette(mode, palette); err != nil {
			return err
		}
	}
	return ed.settle()
}

// addPalette starts [mode.colors] with every color of the converted copy, so
// that none of the shared palette shows through (C22).
func (ed *themeEdit) addPalette(mode string, palette ThemePalette) error {
	wanted, err := wantedColors(mode, palette, nil)
	if err != nil {
		return err
	}
	if wanted["background"] == "" || wanted["foreground"] == "" {
		return unsafeEdit([]string{mode, "colors", "background"})
	}
	ed.added = mode
	ed.modes = append(ed.modes, mode)
	slices.SortFunc(ed.modes, func(a, b string) int { return slices.Index(themeModes, a) - slices.Index(themeModes, b) })
	ed.intent[mode] = wanted

	for _, key := range paletteKeys {
		if value := wanted[key]; value != "" {
			if err := ed.set([]string{mode, "colors", key}, value); err != nil {
				return err
			}
		}
	}
	// Names of the shared palette that would otherwise carry its old colors.
	shared := tableOf(ed.want["colors"])
	for _, key := range paletteKeys {
		for _, alias := range keyAliases(key) {
			if _, ok := shared[alias]; ok && ansiOrPurple(alias) && wanted[key] != "" {
				if err := ed.set([]string{mode, "colors", alias}, wanted[key]); err != nil {
					return err
				}
			}
		}
	}
	natives := slices.Sorted(maps.Keys(wanted))
	for _, key := range natives {
		if !isNativeKey(key) {
			continue
		}
		ed.natives[mode] = append(ed.natives[mode], key)
		if have, ok := themeValue(key, shared[key]); !ok || have != wanted[key] {
			if err := ed.set([]string{mode, "colors", key}, wanted[key]); err != nil {
				return err
			}
		}
	}
	// Shared native colors apply to the new mode as they are.
	for key, value := range shared {
		if written, ok := themeValue(key, value); ok && isNativeKey(key) && !slices.Contains(ed.natives[mode], key) {
			ed.natives[mode] = append(ed.natives[mode], key)
			ed.intent[mode][key] = written
		}
	}
	return nil
}

func ansiOrPurple(key string) bool {
	return ansiColorKeyPattern.MatchString(key) || key == "purple" || key == "bright_purple"
}

// settle writes colors until every mode resolves to what is intended: the
// changed ones, and those a fallback would have moved along.
func (ed *themeEdit) settle() error {
	written := map[string]bool{}
	for {
		now := ed.analyze()
		if !slices.Equal(now.layout.modes, ed.modes) || now.layout.shown("") != ed.def {
			if written["theme.mode"] {
				return ed.refuse([]string{"theme", "mode"})
			}
			written["theme.mode"] = true
			if err := ed.set([]string{"theme", "mode"}, ed.preferred); err != nil {
				return err
			}
			continue
		}
		mode, key := ed.mismatch(now)
		if mode == "" {
			return nil
		}
		value := ed.intent[mode][key]
		if value == "" {
			return ed.refuse([]string{mode, "colors", key})
		}
		// The key that supplies the value now, or the canonical one.
		target := key
		if from := ed.origin[mode][key]; from != "" && slices.Contains(keyAliases(key), from) && !written[mode+" "+from] {
			target = from
		}
		if written[mode+" "+target] {
			return ed.refuse([]string{mode, "colors", key})
		}
		written[mode+" "+target] = true
		if err := ed.set(ed.colorPath(now, mode, target), value); err != nil {
			return err
		}
	}
}

// mismatch is the next color to write: first those the file spells out.
func (ed *themeEdit) mismatch(now themeAnalysis) (string, string) {
	for _, direct := range []bool{true, false} {
		for _, mode := range ed.modes {
			intent := ed.intent[mode]
			keys := slices.Clone(paletteKeys)
			for _, key := range slices.Sorted(maps.Keys(intent)) {
				if !slices.Contains(paletteKeys, key) {
					keys = append(keys, key)
				}
			}
			for _, key := range keys {
				value, ok := intent[key]
				if !ok || sameColor(now.resolved[mode].colors[key], value) {
					continue
				}
				from := ed.origin[mode][key]
				if direct == (from != "" && slices.Contains(keyAliases(key), from)) {
					return mode, key
				}
			}
		}
	}
	return "", ""
}

// colorPath is the table a mode's color is written to.
func (ed *themeEdit) colorPath(now themeAnalysis, mode, key string) []string {
	own := tableOf(tableOf(now.doc.values[mode])["colors"])
	inOwn := []string{mode, "colors", key}
	shared := []string{"colors", key}
	if _, ok := own[key]; ok || mode == ed.added {
		return inOwn
	}
	_, isShared := tableOf(now.doc.values["colors"])[key]
	feedsOthers := slices.ContainsFunc(now.layout.modes, func(other string) bool {
		_, overrides := lookupPath(now.doc.values, []string{other, "colors", key})
		return other != mode && !overrides
	})
	// A mode that has no such color could not be pinned back to having none.
	leaks := feedsOthers && slices.ContainsFunc(now.layout.modes, func(other string) bool {
		_, overrides := lookupPath(now.doc.values, []string{other, "colors", key})
		return other != mode && !overrides && now.resolved[other].colors[key] == ""
	})
	switch {
	case leaks:
		return inOwn
	case isShared && !feedsOthers:
		return shared
	case len(own) > 0:
		return inOwn
	}
	return shared
}

// effective is the value at path as each mode reads it.
func effective(layout themeLayout, path ...string) []any {
	values := make([]any, len(layout.modes))
	for i, mode := range layout.modes {
		values[i], _ = lookupPath(layout.documents[mode], path)
	}
	return values
}

func (ed *themeEdit) editBrowser(color string) error {
	if color == "" {
		return nil
	}
	path := []string{"browser", "color"}
	if !reThemeColor.MatchString(color) {
		return ed.refuse(path)
	}
	now := ed.analyze()
	var overrides []string
	differs := false
	for i, value := range effective(now.layout, path...) {
		mode := now.layout.modes[i]
		s, _ := value.(string)
		if named, ok := now.resolved[mode].colors[s]; ok {
			s = named
		}
		differs = differs || !sameColor(s, color)
		if _, ok := lookupPath(now.doc.values, []string{mode, "browser", "color"}); ok {
			overrides = append(overrides, mode)
		}
	}
	switch {
	case !differs:
		return nil
	case len(overrides) == 0:
	case len(now.layout.modes) == 1:
		path = append([]string{overrides[0]}, path...)
	default:
		// One color cannot replace what a mode says for itself without
		// discarding it.
		return ed.refuse([]string{overrides[0], "browser", "color"})
	}
	return ed.set(path, "#"+reSixHex.FindString(color))
}

func (ed *themeEdit) editNeovim(source *string) error {
	if source == nil {
		return nil
	}
	remove := func(paths ...[]string) error {
		for _, path := range paths {
			if _, ok := lookupPath(ed.want, path); ok {
				if err := ed.removeTree(path); err != nil {
					return err
				}
			}
		}
		return nil
	}
	perMode := [][]string{{ModeLight, "neovim"}, {ModeDark, "neovim"}}
	if *source == "" {
		return remove(append(perMode, []string{"neovim"})...)
	}
	preset, ok := parseNeovimPreset(*source)
	if !ok {
		return &ThemeFileError{Code: ErrUnsafeEdit, Section: "neovim"}
	}
	if !slices.ContainsFunc(effective(ed.analyze().layout, "neovim"), func(v any) bool { return !preset.equals(tableOf(v)) }) {
		return nil
	}
	if err := remove(perMode...); err != nil {
		return err
	}
	if current, ok := ed.want["neovim"]; ok && tableOf(current) == nil {
		return ed.refuse([]string{"neovim"})
	}
	for _, pair := range [][2]string{{"plugin", preset.plugin}, {"colorscheme", preset.colorscheme}} {
		if have, _ := tableOf(ed.want["neovim"])[pair[0]].(string); have != pair[1] {
			if err := ed.set([]string{"neovim", pair[0]}, pair[1]); err != nil {
				return err
			}
		}
	}
	options := tableOf(tableOf(ed.want["neovim"])["options"])
	if !sameToml(pruneEmpty(options), pruneEmpty(preset.options)) {
		if err := remove([]string{"neovim", "options"}); err != nil {
			return err
		}
		if len(preset.options) > 0 {
			return ed.set([]string{"neovim", "options"}, preset.options)
		}
	}
	return nil
}

// verify reads the result afresh and compares what Omarchy will make of it with
// what was asked for.
func (ed *themeEdit) verify(changes ThemeEdits) error {
	now := ed.analyze()
	fail := func(path ...string) error { return unsafeEdit(path) }
	if !slices.Equal(now.layout.modes, ed.modes) || now.layout.shown("") != ed.def {
		return fail("theme", "mode")
	}
	for _, mode := range ed.modes {
		colors := now.resolved[mode].colors
		for key, value := range ed.intent[mode] {
			if !sameColor(colors[key], value) {
				return fail(mode, "colors", key)
			}
		}
		for key := range now.raw[mode] {
			if isNativeKey(key) && !slices.Contains(ed.natives[mode], key) {
				return fail(mode, "colors", key)
			}
		}
		// A mode Omarchy already refused may stay that way.
		old := mode
		if mode == ed.movedTo {
			old = ed.movedFrom
		}
		if now.usable(mode) != nil && (mode == ed.added || ed.before.usable(old) == nil) {
			return fail(mode, "colors", "background")
		}
	}

	if changes.Look == nil {
		return nil
	}
	after := readLook(now.doc, now.layout, now.resolved)
	// wanted is each setting by where it now is, with the layer it came from.
	wanted := map[string]map[string]string{}
	for _, old := range lookLayers {
		mode := ed.movedLayer(old)
		if wanted[mode] == nil {
			wanted[mode] = map[string]string{}
		}
		for key := range changes.Look.layer(old) {
			wanted[mode][key] = old
		}
	}
	for _, mode := range lookLayers {
		for key, have := range after.layer(mode) {
			if _, ok := wanted[mode][key]; !ok && have.State != LookLocked {
				return fail(lookPath(mode, key)...)
			}
		}
		for key, old := range wanted[mode] {
			want := changes.Look.layer(old)[key]
			if want.State != LookOK {
				continue
			}
			spec, _ := lookSpecOf(key)
			value, _ := spec.wanted(want.Value)
			have, ok := after.layer(mode)[key]
			if ok && have.State == LookOK && reflect.DeepEqual(have.Value, value) {
				continue
			}
			// A gradient the file already had may be rejected and unchanged.
			before, _ := lookupPath(ed.before.doc.values, lookPath(old, key))
			if s, _ := before.(string); !ok || have.State == LookOK || spec.kind != lookGradient || s != value {
				return fail(lookPath(mode, key)...)
			}
		}
	}
	return nil
}

// keptSections names what the file holds that Aether cannot edit (C4).
func keptSections(values map[string]any) []string {
	kept := map[string]bool{}
	var walk func(table map[string]any)
	walk = func(table map[string]any) {
		for name, value := range table {
			switch name {
			case "colors":
			case ModeLight, ModeDark:
				if sub := tableOf(value); sub != nil {
					walk(sub)
				}
			default:
				sub := tableOf(value)
				if sub == nil || hasOtherSettings(sub, name) {
					kept[name] = true
				}
			}
		}
	}
	walk(values)
	return slices.Sorted(maps.Keys(kept))
}

// hasOtherSettings reports settings of a section beyond theme.mode and the look
// settings.
func hasOtherSettings(table map[string]any, path string) bool {
	for key, value := range table {
		full := path + "." + key
		if _, look := lookSpecOf(full); look || full == "theme.mode" {
			continue
		}
		isParent := slices.ContainsFunc(lookSpecs, func(s lookSpec) bool { return strings.HasPrefix(s.key, full+".") })
		if sub := tableOf(value); isParent && sub != nil {
			if hasOtherSettings(sub, full) {
				return true
			}
			continue
		}
		return true
	}
	return false
}
