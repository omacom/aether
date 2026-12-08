package color

import (
	"math"
	"strings"
)

const (
	GroupAll      = "all"
	GroupSurfaces = "surfaces"
	GroupText     = "text"
	GroupUI       = "ui"
	GroupANSI     = "ansi"
)

var SurfaceKeys = []string{
	"darker_background",
	"dark_background",
	"background",
	"lighter_background",
}

var TextKeys = []string{
	"foreground",
	"bright_foreground",
	"light_foreground",
	"dark_foreground",
	"muted",
}

var UIKeys = []string{
	"accent",
	"selection",
	"selection_foreground",
	"cursor",
}

var ANSIKeys = []string{
	"red",
	"orange",
	"yellow",
	"green",
	"cyan",
	"blue",
	"magenta",
	"brown",
	"bright_red",
	"bright_yellow",
	"bright_green",
	"bright_cyan",
	"bright_blue",
	"bright_magenta",
}

var AllCanonicalKeys = func() []string {
	out := make([]string, 0, len(SurfaceKeys)+len(TextKeys)+len(UIKeys)+len(ANSIKeys))
	out = append(out, SurfaceKeys...)
	out = append(out, TextKeys...)
	out = append(out, UIKeys...)
	out = append(out, ANSIKeys...)
	return out
}()

var GroupOrder = []string{GroupAll, GroupSurfaces, GroupText, GroupUI, GroupANSI}

// GroupShift defines perceptually uniform OKLab/OKLCH offsets applied to a
// color group or custom key set.
type GroupShift struct {
	Lightness     float64 `json:"lightness"`
	ChromaScale   float64 `json:"chromaScale"`
	ChromaShift   float64 `json:"chromaShift"`
	ShiftA        float64 `json:"shiftA"`
	ShiftB        float64 `json:"shiftB"`
	HueShift      float64 `json:"hueShift"`
	TowardHex     string  `json:"towardHex,omitempty"`
	TowardAmount  float64 `json:"towardAmount,omitempty"`
	SurfaceSpread float64 `json:"surfaceSpread,omitempty"`
}

func (s GroupShift) IsZero() bool {
	return s.Lightness == 0 &&
		s.ChromaScale == 0 &&
		s.ChromaShift == 0 &&
		s.ShiftA == 0 &&
		s.ShiftB == 0 &&
		s.HueShift == 0 &&
		(s.TowardHex == "" || s.TowardAmount == 0) &&
		s.SurfaceSpread == 0
}

// KeysForGroup returns the canonical colors.toml keys belonging to a named group.
func KeysForGroup(group string) []string {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "", GroupAll:
		return AllCanonicalKeys
	case GroupSurfaces:
		return SurfaceKeys
	case GroupText:
		return TextKeys
	case GroupUI:
		return UIKeys
	case GroupANSI:
		return ANSIKeys
	default:
		return nil
	}
}

func okLabToLinearRGB(lab OKLab) (float64, float64, float64) {
	l_ := lab.L + 0.3963377774*lab.A + 0.2158037573*lab.B
	m_ := lab.L - 0.1055613458*lab.A - 0.0638541728*lab.B
	s_ := lab.L - 0.0894841775*lab.A - 1.2914855480*lab.B

	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_

	r := +4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	b := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return r, g, b
}

func inSRGBGamut(r, g, b float64) bool {
	const eps = 1e-6
	return r >= -eps && r <= 1+eps && g >= -eps && g <= 1+eps && b >= -eps && b <= 1+eps
}

// OKLabToHexGamutSafe maps an OKLab color to sRGB hex by scaling chroma inward
// along constant L and hue when the target lies outside sRGB gamut.
func OKLabToHexGamutSafe(lab OKLab) string {
	if lab.L <= 0 {
		return "#000000"
	}
	if lab.L >= 1 {
		return "#ffffff"
	}
	r, g, b := okLabToLinearRGB(lab)
	if !inSRGBGamut(r, g, b) {
		lo, hi := 0.0, 1.0
		for i := 0; i < 24; i++ {
			mid := (lo + hi) * 0.5
			candidate := OKLab{L: lab.L, A: lab.A * mid, B: lab.B * mid}
			cr, cg, cb := okLabToLinearRGB(candidate)
			if inSRGBGamut(cr, cg, cb) {
				lo = mid
			} else {
				hi = mid
			}
		}
		lab.A *= lo
		lab.B *= lo
		r, g, b = okLabToLinearRGB(lab)
	}
	r = math.Max(0, math.Min(1, r))
	g = math.Max(0, math.Min(1, g))
	b = math.Max(0, math.Min(1, b))
	return RGBToHex(
		math.Round(linearToSrgb(r)*255),
		math.Round(linearToSrgb(g)*255),
		math.Round(linearToSrgb(b)*255),
	)
}

// OKLCHToHexGamutSafe converts OKLCH to a gamut-safe sRGB hex string.
func OKLCHToHexGamutSafe(lch OKLCH) string {
	return OKLabToHexGamutSafe(OKLCHToOKLab(lch))
}

// ShiftHex applies a single GroupShift transform to a hex color in OKLab/OKLCH space.
func ShiftHex(hex string, shift GroupShift) string {
	if !IsHexColor(hex) || shift.IsZero() {
		return hex
	}

	lch := HexToOKLCH(hex)
	if shift.HueShift != 0 {
		lch.H = math.Mod(lch.H+shift.HueShift+3600, 360)
	}
	if shift.ChromaScale != 0 {
		lch.C = math.Max(0, lch.C*(1+shift.ChromaScale))
	}
	if shift.ChromaShift != 0 {
		lch.C = math.Max(0, lch.C+shift.ChromaShift)
	}

	lab := OKLCHToOKLab(lch)
	if shift.Lightness != 0 {
		lab.L = math.Max(0, math.Min(1, lab.L+shift.Lightness))
	}
	lab.A += shift.ShiftA
	lab.B += shift.ShiftB

	if shift.TowardAmount > 0 && IsHexColor(shift.TowardHex) {
		t := math.Max(0, math.Min(1, shift.TowardAmount))
		target := HexToOKLab(shift.TowardHex)
		lab.L += (target.L - lab.L) * t
		lab.A += (target.A - lab.A) * t
		lab.B += (target.B - lab.B) * t
	}

	return OKLabToHexGamutSafe(lab)
}

func applySurfaceSpread(colors map[string]string, spread float64, locked map[string]bool) {
	if spread == 0 {
		return
	}
	bgHex := colors["background"]
	if !IsHexColor(bgHex) {
		return
	}
	bgLab := HexToOKLab(bgHex)
	factor := math.Max(0.1, 1+spread)
	for _, key := range []string{"darker_background", "dark_background", "lighter_background"} {
		if locked[key] {
			continue
		}
		hex := colors[key]
		if !IsHexColor(hex) {
			continue
		}
		lab := HexToOKLab(hex)
		lab.L = math.Max(0, math.Min(1, bgLab.L+(lab.L-bgLab.L)*factor))
		lab.A = bgLab.A + (lab.A-bgLab.A)*factor
		lab.B = bgLab.B + (lab.B-bgLab.B)*factor
		colors[key] = OKLabToHexGamutSafe(lab)
	}
}

// ShiftKeys applies shift to the specified keys in base, leaving locked keys intact.
func ShiftKeys(base map[string]string, keys []string, shift GroupShift, locked map[string]bool) map[string]string {
	out := make(map[string]string, len(base))
	for k, v := range base {
		out[k] = v
	}
	if shift.IsZero() {
		return out
	}
	for _, key := range keys {
		if locked[key] {
			continue
		}
		if hex, ok := out[key]; ok && IsHexColor(hex) {
			out[key] = ShiftHex(hex, shift)
		}
	}
	if shift.SurfaceSpread != 0 {
		applySurfaceSpread(out, shift.SurfaceSpread, locked)
	}
	return out
}

// ApplyGroupShifts applies non-destructive per-group shifts to base in canonical
// order ("all" first, then "surfaces", "text", "ui", "ansi").
func ApplyGroupShifts(base map[string]string, shifts map[string]GroupShift, locked map[string]bool) map[string]string {
	out := make(map[string]string, len(base))
	for k, v := range base {
		out[k] = v
	}
	if len(shifts) == 0 {
		return out
	}
	for _, group := range GroupOrder {
		shift, ok := shifts[group]
		if !ok || shift.IsZero() {
			continue
		}
		keys := KeysForGroup(group)
		for _, key := range keys {
			if locked[key] {
				continue
			}
			if hex, exists := out[key]; exists && IsHexColor(hex) {
				out[key] = ShiftHex(hex, shift)
			}
		}
		if shift.SurfaceSpread != 0 && (group == GroupAll || group == GroupSurfaces) {
			applySurfaceSpread(out, shift.SurfaceSpread, locked)
		}
	}
	return out
}
