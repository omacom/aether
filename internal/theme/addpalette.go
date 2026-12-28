package theme

// The converted second palette of a one-palette theme (C22). It keeps each
// color's hue and gives it the lightness that reads on the new background,
// rather than swapping the palette around.

import (
	"errors"
	"maps"
	"math"
	"slices"
	"strings"

	"aether/internal/color"
	"aether/internal/template"
)

// AddPalette returns the other mode of the palette on screen, with the same
// wallpapers. It changes nothing.
func AddPalette(state *ThemeState) (*ModeState, error) {
	source := *state
	source.ColorRoles = source.buildColorRoles()
	vars := template.BuildVariables(source.ColorRoles, state.LightMode, state.ExtendedColors)
	if !color.IsHexColor(vars["background"]) || !color.IsHexColor(vars["foreground"]) {
		return nil, errors.New("the palette has no background and foreground")
	}
	// The stored pair of background on foreground means "automatic", which
	// BuildVariables has resolved. A palette that was loaded resolves it itself.
	c := newConverter(vars, !state.LightMode)

	out := &ModeState{
		LightMode:        !state.LightMode,
		ExtendedColors:   map[string]string{},
		NativeColors:     map[string]string{},
		WallpaperPath:    state.WallpaperPath,
		WallpaperBlur:    state.WallpaperBlur,
		AdditionalImages: slices.Clone(state.AdditionalImages),
		LockedColors:     []int{},
		Edited:           true,
	}
	if out.AdditionalImages == nil {
		out.AdditionalImages = []string{}
	}

	bg := c.background()
	least := 9.0
	if c.light {
		least = 8
	}
	fg := c.text(vars["foreground"], bg, least, 16)
	brightFg := c.text(vars["bright_fg"], bg, color.ContrastRatio(fg, bg), 19)
	lightFg := c.text(vars["light_fg"], bg, 5.5, color.ContrastRatio(fg, bg))
	darkFg := c.text(vars["dark_fg"], bg, 3, 4.6)
	// Terminals draw suggestions and other quiet text in this one.
	muted := c.text(vars["muted"], bg, 2.2, 3.6)

	palette := [16]string{0: bg, 7: fg, 8: muted, 15: brightFg}
	for i, name := range semanticOrder {
		if i != 0 && i != 7 && i != 8 && i != 15 {
			palette[i] = c.hue(name, vars[name], bg)
		}
	}
	out.Palette = slices.Clone(palette[:])
	out.BasePalette = slices.Clone(palette[:])

	selection := c.surface(vars["selection"], bg)
	// The text on a selection has to read on it.
	fill := selection
	if source := vars["selection_background"]; source != vars["selection"] && color.IsHexColor(source) {
		if strings.EqualFold(source, vars["foreground"]) {
			fill = fg
		} else {
			fill = c.surface(source, bg)
		}
	}
	selText := fg
	switch source := vars["selection_foreground"]; {
	case strings.EqualFold(source, vars["background"]):
		selText = bg
	case strings.EqualFold(source, vars["bright_fg"]):
		selText = brightFg
	}
	for _, other := range []string{fg, brightFg, bg} {
		if color.ContrastRatio(selText, fill) >= 4.5 {
			break
		}
		if color.ContrastRatio(other, fill) > color.ContrastRatio(selText, fill) {
			selText = other
		}
	}

	orange := c.hue("orange", vars["orange"], bg)
	out.ExtendedColors = map[string]string{
		"accent":               c.hue("accent", vars["accent"], bg),
		"cursor":               brightFg,
		"selection":            selection,
		"selection_background": fill,
		"selection_foreground": selText,
		"muted":                muted,
		"dark_bg":              c.shade(vars["dark_bg"], bg, -1),
		"darker_bg":            c.shade(vars["darker_bg"], bg, -2),
		"lighter_bg":           c.surface(vars["lighter_bg"], bg),
		"dark_fg":              darkFg,
		"light_fg":             lightFg,
		"bright_fg":            brightFg,
		"orange":               orange,
		"brown":                c.brown(orange, bg),
	}
	natives := maps.Clone(state.NativeColors)
	for key, value := range natives {
		out.NativeColors[key] = c.native(key, value, bg)
	}
	return out, nil
}

type converter struct {
	vars  map[string]string
	light bool // the mode being made
	from  lch
}

func newConverter(vars map[string]string, light bool) *converter {
	return &converter{vars: vars, light: light, from: lchOf(vars["background"])}
}

// lch is an OKLCH color. internal/color's conversion to OKLab has a wrong
// matrix row and does not give a color back as it was, so this has its own.
type lch struct {
	L, C, H float64
}

func lchOf(hex string) lch {
	rgb := color.HexToRGB(hex)
	linear := func(v float64) float64 {
		if v /= 255; v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b := linear(rgb.R), linear(rgb.G), linear(rgb.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	x := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	y := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s
	hue := math.Atan2(y, x) * 180 / math.Pi
	if hue < 0 {
		hue += 360
	}
	return lch{L: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s, C: math.Hypot(x, y), H: hue}
}

// linearRGB is c in linear light, outside 0 to 1 when a screen can't show it.
func linearRGB(c lch) [3]float64 {
	x, y := c.C*math.Cos(c.H*math.Pi/180), c.C*math.Sin(c.H*math.Pi/180)
	cube := func(v float64) float64 { return v * v * v }
	l := cube(c.L + 0.3963377774*x + 0.2158037573*y)
	m := cube(c.L - 0.1055613458*x - 0.0638541728*y)
	s := cube(c.L - 0.0894841775*x - 1.2914855480*y)
	return [3]float64{
		4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
	}
}

// fit makes a color of lightness l, giving up chroma until the screen can show
// it, so the hue does not drift.
func fit(l, chroma, hue float64) string {
	l = math.Max(0, math.Min(1, l))
	shows := func(c float64) bool {
		for _, v := range linearRGB(lch{L: l, C: c, H: hue}) {
			if v < -0.0005 || v > 1.0005 {
				return false
			}
		}
		return true
	}
	if !shows(chroma) {
		low, high := 0.0, chroma
		for range 16 {
			if mid := (low + high) / 2; shows(mid) {
				low = mid
			} else {
				high = mid
			}
		}
		chroma = low
	}
	var rgb [3]float64
	for i, v := range linearRGB(lch{L: l, C: chroma, H: hue}) {
		v = math.Max(0, math.Min(1, v))
		if v <= 0.0031308 {
			rgb[i] = 12.92 * v * 255
		} else {
			rgb[i] = (1.055*math.Pow(v, 1/2.4) - 0.055) * 255
		}
	}
	return color.RGBToHex(rgb[0], rgb[1], rgb[2])
}

// background keeps the tint of the old one. Black and white stay pure.
func (c *converter) background() string {
	from := c.from
	switch {
	case c.light && from.L < 0.02:
		return "#ffffff"
	case !c.light && from.L > 0.995:
		return "#000000"
	case c.light:
		return fit(0.965, math.Min(from.C*0.45, 0.018), from.H)
	default:
		return fit(0.225, math.Min(from.C*1.2, 0.022), from.H)
	}
}

// surface is a panel or highlight: it stands off the background toward the text
// about as far as it did.
func (c *converter) surface(value, bg string) string {
	if !color.IsHexColor(value) {
		return bg
	}
	from, ground := lchOf(value), lchOf(bg)
	step := math.Max(0.035, math.Min(math.Abs(from.L-c.from.L), 0.24))
	chroma := math.Min(from.C, 0.05)
	if c.light {
		return fit(ground.L-step, chroma*0.8, from.H)
	}
	// Black needs a larger step than a gray background to be seen.
	if ground.L < 0.1 {
		step += 0.1
	}
	return fit(ground.L+step, chroma, from.H)
}

// shade is darker than the background in both modes, as Omarchy's are.
func (c *converter) shade(value, bg string, rank float64) string {
	ground := lchOf(bg)
	step := 0.028 * -rank
	if !c.light {
		step = 0.035 * -rank
	}
	chroma := ground.C
	if color.IsHexColor(value) {
		chroma = math.Min(lchOf(value).C, ground.C*1.2+0.002)
	}
	return fit(ground.L-step, chroma, ground.H)
}

// readable gives value the lightness that has the target contrast on bg.
func (c *converter) readable(from lch, bg string, target, chroma float64) string {
	// Lightness moves away from the background until the contrast is there.
	end := 1.0
	if c.light {
		end = 0
	}
	near, far := lchOf(bg).L, end
	result := fit(far, chroma, from.H)
	for range 24 {
		mid := (near + far) / 2
		candidate := fit(mid, chroma, from.H)
		if color.ContrastRatio(candidate, bg) >= target {
			far, result = mid, candidate
		} else {
			near = mid
		}
	}
	return result
}

// contrastOf keeps the contrast a color had, within the range that reads.
func (c *converter) contrastOf(value string, least, most float64) float64 {
	return math.Max(least, math.Min(color.ContrastRatio(value, c.vars["background"]), math.Max(least, most)))
}

func (c *converter) text(value, bg string, least, most float64) string {
	if !color.IsHexColor(value) {
		value = c.vars["foreground"]
	}
	from := lchOf(value)
	// Tinted text looks muddy when dark.
	chroma := math.Min(from.C, 0.09)
	if c.light {
		chroma = math.Min(from.C, 0.05)
	}
	return c.readable(from, bg, c.contrastOf(value, least, most), chroma)
}

// hue keeps a named color recognizable. Yellows and oranges turn brown when
// pushed dark, so they get less contrast on a light background.
func (c *converter) hue(name, value, bg string) string {
	if !color.IsHexColor(value) {
		return value
	}
	from := lchOf(value)
	least, most, chroma := 5.0, 9.5, from.C
	if c.light {
		least, most = 4.5, 7.0
		switch {
		case strings.HasSuffix(name, "yellow") || name == "orange":
			least, most = 3.2, 4.5
		case strings.HasSuffix(name, "green") || strings.HasSuffix(name, "cyan"):
			least, most = 3.8, 5.5
		}
		// Pastels made for a dark background look gray once darkened.
		if from.C > 0.02 {
			chroma = math.Min(from.C*1.3, 0.21)
		}
	} else {
		chroma = math.Min(from.C, 0.17)
	}
	return c.readable(from, bg, c.contrastOf(value, least, most), chroma)
}

func (c *converter) brown(orange, bg string) string {
	from := lchOf(orange)
	l := from.L * 0.75
	if c.light {
		l = from.L * 0.8
	}
	return fit(l, from.C*0.75, from.H)
}

// native converts a color that Aether does not edit, by what it is near.
// Anything but a plain color, such as a gradient, stays.
func (c *converter) native(key, value, bg string) string {
	parts := strings.Fields(value)
	for i, part := range parts {
		if !strings.HasPrefix(part, "#") || !color.IsHexColor(part) {
			continue
		}
		switch {
		case strings.Contains(key, "background") || strings.Contains(key, "surface") ||
			color.ContrastRatio(part, c.vars["background"]) < 1.5:
			parts[i] = c.surface(part, bg)
		case strings.Contains(key, "foreground") || strings.Contains(key, "text"):
			parts[i] = c.text(part, bg, 4.5, 16)
		default:
			parts[i] = c.hue(key, part, bg)
		}
	}
	return strings.Join(parts, " ")
}
