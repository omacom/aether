package omarchy

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

type lookKind int

const (
	lookWhole lookKind = iota
	lookGaps           // a whole number, or four
	lookNumber
	lookBool
	lookGradient
)

type lookSpec struct {
	key  string
	kind lookKind
	max  int // the minimum of every range is 0
}

// lookSpecs is in the order a new file lists them. The ranges are those of
// HYPRLAND, BLUR, SHADOW and terminals() in omarchy-theme-unpack.
var lookSpecs = []lookSpec{
	{LookGapsIn, lookWhole, 200},
	{LookGapsOut, lookGaps, 200},
	{LookBorderSize, lookWhole, 20},
	{LookActiveBorder, lookGradient, 0},
	{LookInactiveBorder, lookGradient, 0},
	{LookRounding, lookWhole, 40},
	{LookBlurEnabled, lookBool, 0},
	{LookBlurSize, lookWhole, 64},
	{LookShadowEnabled, lookBool, 0},
	{LookShadowRange, lookWhole, 100},
	{LookTermOpacity, lookNumber, 1},
}

var reAngle = regexp.MustCompile(`^-?[0-9]{1,3}(?:\.[0-9]+)?deg$`)

func lookSpecOf(key string) (lookSpec, bool) {
	i := slices.IndexFunc(lookSpecs, func(s lookSpec) bool { return s.key == key })
	if i < 0 {
		return lookSpec{}, false
	}
	return lookSpecs[i], true
}

// validGradient is gradient() of omarchy-theme-unpack: 1 to 10 colors or names
// from the palette, and at most one angle.
func validGradient(value string, palette map[string]string) bool {
	parts := strings.FieldsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1f })
	colors, angles := 0, 0
	for _, part := range parts {
		if reAngle.MatchString(part) {
			angles++
			continue
		}
		if named, ok := palette[part]; ok {
			part = named
		}
		if !reThemeColor.MatchString(part) {
			return false
		}
		colors++
	}
	return colors >= 1 && colors <= 10 && angles <= 1
}

// wholeNumber accepts the number types of the file and of JSON.
func wholeNumber(value any, max int) (int, bool) {
	var n float64
	switch v := value.(type) {
	case int:
		n = float64(v)
	case int64:
		n = float64(v)
	case float64:
		n = v
	default:
		return 0, false
	}
	if n != math.Trunc(n) || n < 0 || n > float64(max) {
		return 0, false
	}
	return int(n), true
}

// look returns value in the form LookValue.Value has for the key. strict is for
// a value read from the file, where 8.0 is not a whole number.
func (spec lookSpec) look(value any, palette map[string]string, strict bool) (any, bool) {
	if _, isFloat := value.(float64); isFloat && strict && spec.kind != lookNumber {
		return nil, false
	}
	switch spec.kind {
	case lookWhole:
		return anyOf(wholeNumber(value, spec.max))
	case lookGaps:
		var sides []any
		switch v := value.(type) {
		case []any:
			sides = v
		case []int:
			for _, n := range v {
				sides = append(sides, n)
			}
		case []int64:
			for _, n := range v {
				sides = append(sides, n)
			}
		default:
			return anyOf(wholeNumber(value, spec.max))
		}
		if len(sides) != 4 {
			return nil, false
		}
		four := make([]int, 4)
		for i, side := range sides {
			if _, isFloat := side.(float64); isFloat && strict {
				return nil, false
			}
			n, ok := wholeNumber(side, spec.max)
			if !ok {
				return nil, false
			}
			four[i] = n
		}
		return four, true
	case lookNumber:
		var n float64
		switch v := value.(type) {
		case int:
			n = float64(v)
		case int64:
			n = float64(v)
		case float64:
			n = v
		default:
			return nil, false
		}
		if !(n >= 0 && n <= float64(spec.max)) {
			return nil, false
		}
		return n, true
	case lookBool:
		b, ok := value.(bool)
		return b, ok
	default:
		s, ok := value.(string)
		if !ok || !validGradient(s, palette) {
			return nil, false
		}
		return s, true
	}
}

func anyOf(n int, ok bool) (any, bool) {
	if !ok {
		return nil, false
	}
	return n, true
}

// tomlLook is a checked look value in the types go-toml decodes to.
func tomlLook(value any) any {
	switch v := value.(type) {
	case int:
		return int64(v)
	case []int:
		items := make([]any, len(v))
		for i, n := range v {
			items[i] = int64(n)
		}
		return items
	}
	return value
}

// CheckLookValue reports whether Omarchy takes value for a look setting, and
// returns it in the form LookValue.Value has: int, []int, float64, bool or
// string. JSON numbers are accepted. A border gradient may name colors, which
// are looked up in colorsToml.
func CheckLookValue(key string, value any, colorsToml string) (any, bool) {
	spec, ok := lookSpecOf(key)
	if !ok {
		return nil, false
	}
	var palette map[string]string
	if spec.kind == lookGradient {
		_, raw := readColorsToml(colorsToml)
		palette = resolvePalette(raw).colors
	}
	return spec.look(value, palette, false)
}

func lookPath(mode, key string) []string {
	path := strings.Split(key, ".")
	if mode != "" {
		path = append([]string{mode}, path...)
	}
	return path
}

// layer returns the map of a mode, "" for the shared one.
func (s *LookSettings) layer(mode string) map[string]LookValue {
	switch mode {
	case ModeLight:
		return s.Light
	case ModeDark:
		return s.Dark
	}
	return s.Both
}

var lookLayers = []string{"", ModeLight, ModeDark}

func readLook(doc *tomlDoc, layout themeLayout, palettes map[string]resolvedPalette) LookSettings {
	settings := LookSettings{Both: map[string]LookValue{}, Light: map[string]LookValue{}, Dark: map[string]LookValue{}}
	for _, mode := range lookLayers {
		for _, spec := range lookSpecs {
			path := lookPath(mode, spec.key)
			// A layer that is no table is ignored whole.
			if mode != "" && tableOf(doc.values[mode]) == nil {
				continue
			}
			table, blocked := doc.values, []string(nil)
			for i, part := range path[:len(path)-1] {
				next, ok := table[part]
				if !ok {
					table = nil
					break
				}
				if table = tableOf(next); table == nil {
					blocked = path[:i+1]
					break
				}
			}
			if blocked != nil {
				settings.layer(mode)[spec.key] = LookValue{Raw: doc.rawAt(blocked), State: LookLocked}
				continue
			}
			value, ok := table[path[len(path)-1]]
			if !ok {
				continue
			}
			entry := LookValue{State: LookOK}
			entry.Value, ok = spec.look(value, nil, true)
			if spec.kind == lookGradient {
				// The names mean what each mode it applies to has.
				s, isString := value.(string)
				entry.Value, ok = s, isString
				applies := []string{mode}
				if mode == "" {
					applies = nil
					for _, m := range layout.modes {
						if _, own := lookupPath(doc.values, lookPath(m, spec.key)); !own {
							applies = append(applies, m)
						}
					}
				}
				for _, m := range applies {
					ok = ok && validGradient(s, palettes[m].colors)
				}
				if len(applies) == 0 || mode != "" && !slices.Contains(layout.modes, mode) {
					ok = isString && slices.ContainsFunc(layout.modes, func(m string) bool { return validGradient(s, palettes[m].colors) })
				}
			}
			if !ok {
				entry = LookValue{Raw: doc.rawAt(path), State: LookRejected}
			}
			settings.layer(mode)[spec.key] = entry
		}
	}
	return settings
}

// rawAt is the source text of the value at path.
func (d *tomlDoc) rawAt(path []string) string {
	for _, e := range d.entries {
		if !e.inArray && slices.Equal(e.path, path) {
			return d.text[e.value.start:e.value.end]
		}
	}
	return ""
}
