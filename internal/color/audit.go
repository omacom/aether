package color

import (
	"math"
	"regexp"
	"sort"
	"strings"
)

type AuditOptions struct {
	MinDE           float64 `json:"minDE"`
	MinFgContrast   float64 `json:"minFgContrast"`
	MinAnsiContrast float64 `json:"minAnsiContrast"`
}

func DefaultAuditOptions() AuditOptions {
	return AuditOptions{
		MinDE:           10.0,
		MinFgContrast:   7.0,
		MinAnsiContrast: 3.0,
	}
}

type ContrastCheck struct {
	Key       string  `json:"key"`
	Hex       string  `json:"hex"`
	Ratio     float64 `json:"ratio"`
	Threshold float64 `json:"threshold"`
	Grade     string  `json:"grade"`
	Pass      bool    `json:"pass"`
}

type ClosePair struct {
	KeyA   string  `json:"keyA"`
	HexA   string  `json:"hexA"`
	KeyB   string  `json:"keyB"`
	HexB   string  `json:"hexB"`
	DeltaE float64 `json:"deltaE"`
}

type SurfaceStep struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	DeltaL float64 `json:"deltaL"`
	DeltaE float64 `json:"deltaE"`
}

type AuditReport struct {
	BackgroundHex       string          `json:"backgroundHex"`
	BackgroundLuminance float64         `json:"backgroundLuminance"`
	ForegroundHex       string          `json:"foregroundHex"`
	ForegroundLuminance float64         `json:"foregroundLuminance"`
	ForegroundContrast  float64         `json:"foregroundContrast"`
	ForegroundGrade     string          `json:"foregroundGrade"`
	Checks              []ContrastCheck `json:"checks"`
	FailingContrast     []ContrastCheck `json:"failingContrast"`
	ClosePairs          []ClosePair     `json:"closePairs"`
	BluishKeys          []string        `json:"bluishKeys"`
	SurfaceSteps        []SurfaceStep   `json:"surfaceSteps"`
	Pass                bool            `json:"pass"`
}

var baseKeyPrefix = regexp.MustCompile(`^(dark|darker|light|lighter|bright)_`)

func baseKeyName(key string) string {
	return baseKeyPrefix.ReplaceAllString(key, "")
}

func cielab(hex string) (float64, float64, float64) {
	rgb := HexToRGB(hex)
	r := srgbToLinear(rgb.R / 255)
	g := srgbToLinear(rgb.G / 255)
	b := srgbToLinear(rgb.B / 255)

	x := (0.4124*r + 0.3576*g + 0.1805*b) / 0.95047
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := (0.0193*r + 0.1192*g + 0.9505*b) / 1.08883

	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116.0
	}
	fx, fy, fz := f(x), f(y), f(z)
	return 116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)
}

// DeltaE76 computes CIELAB Euclidean distance between two hex colors.
func DeltaE76(hexA, hexB string) float64 {
	l1, a1, b1 := cielab(hexA)
	l2, a2, b2 := cielab(hexB)
	dl, da, db := l1-l2, a1-a2, b1-b2
	return math.Sqrt(dl*dl + da*da + db*db)
}

func RelativeLuminance(hex string) float64 {
	return getRelativeLuminance(hex)
}

func ContrastGrade(ratio float64) string {
	switch {
	case ratio >= 7.0:
		return "AAA"
	case ratio >= 4.5:
		return "AA"
	case ratio >= 3.0:
		return "AA-L"
	default:
		return "fail"
	}
}

func normalizeAuditOptions(opts AuditOptions) AuditOptions {
	def := DefaultAuditOptions()
	if opts.MinDE <= 0 {
		opts.MinDE = def.MinDE
	}
	if opts.MinFgContrast <= 0 {
		opts.MinFgContrast = def.MinFgContrast
	}
	if opts.MinAnsiContrast <= 0 {
		opts.MinAnsiContrast = def.MinAnsiContrast
	}
	return opts
}

var contrastCheckKeys = func() []string {
	keys := []string{
		"foreground",
		"bright_foreground",
		"light_foreground",
		"dark_foreground",
		"muted",
		"accent",
	}
	return append(keys, ANSIKeys...)
}()

var closePairKeys = func() []string {
	keys := make([]string, 0, len(AllCanonicalKeys))
	for _, k := range AllCanonicalKeys {
		if k == "selection_foreground" || k == "cursor" {
			continue
		}
		keys = append(keys, k)
	}
	return keys
}()

// AuditPalette evaluates contrast ratios, CIELAB dE76 separation, bluish channel
// dominance, foreground luminance, and surface step spacing.
func AuditPalette(colors map[string]string, opts AuditOptions) AuditReport {
	opts = normalizeAuditOptions(opts)
	bg := colors["background"]
	fg := colors["foreground"]

	report := AuditReport{
		BackgroundHex:   bg,
		ForegroundHex:   fg,
		Checks:          []ContrastCheck{},
		FailingContrast: []ContrastCheck{},
		ClosePairs:      []ClosePair{},
		BluishKeys:      []string{},
		SurfaceSteps:    []SurfaceStep{},
	}

	if IsHexColor(bg) {
		report.BackgroundLuminance = math.Round(getRelativeLuminance(bg)*1000) / 10
	}
	if IsHexColor(fg) {
		report.ForegroundLuminance = math.Round(getRelativeLuminance(fg)*1000) / 10
	}
	if IsHexColor(bg) && IsHexColor(fg) {
		cr := ContrastRatio(fg, bg)
		report.ForegroundContrast = math.Round(cr*100) / 100
		report.ForegroundGrade = ContrastGrade(cr)
	}

	if IsHexColor(bg) {
		for _, key := range contrastCheckKeys {
			hex := colors[key]
			if !IsHexColor(hex) {
				continue
			}
			threshold := opts.MinAnsiContrast
			if key == "foreground" {
				threshold = opts.MinFgContrast
			}
			cr := ContrastRatio(hex, bg)
			check := ContrastCheck{
				Key:       key,
				Hex:       strings.ToLower(hex),
				Ratio:     math.Round(cr*100) / 100,
				Threshold: threshold,
				Grade:     ContrastGrade(cr),
				Pass:      cr >= threshold,
			}
			report.Checks = append(report.Checks, check)
			if !check.Pass {
				report.FailingContrast = append(report.FailingContrast, check)
			}
		}
	}

	presentClose := make([]string, 0, len(closePairKeys))
	for _, k := range closePairKeys {
		if IsHexColor(colors[k]) {
			presentClose = append(presentClose, k)
		}
	}
	for i := 0; i < len(presentClose); i++ {
		for j := i + 1; j < len(presentClose); j++ {
			ka, kb := presentClose[i], presentClose[j]
			if baseKeyName(ka) == baseKeyName(kb) {
				continue
			}
			de := DeltaE76(colors[ka], colors[kb])
			if de < opts.MinDE {
				report.ClosePairs = append(report.ClosePairs, ClosePair{
					KeyA:   ka,
					HexA:   strings.ToLower(colors[ka]),
					KeyB:   kb,
					HexB:   strings.ToLower(colors[kb]),
					DeltaE: math.Round(de*10) / 10,
				})
			}
		}
	}

	for _, key := range AllCanonicalKeys {
		hex := colors[key]
		if !IsHexColor(hex) {
			continue
		}
		rgb := HexToRGB(hex)
		if rgb.B > rgb.R && rgb.B > rgb.G {
			report.BluishKeys = append(report.BluishKeys, key)
		}
	}
	sort.Strings(report.BluishKeys)

	surfaceChain := []string{"darker_background", "dark_background", "background", "lighter_background"}
	for i := 0; i+1 < len(surfaceChain); i++ {
		a, b := surfaceChain[i], surfaceChain[i+1]
		ha, hb := colors[a], colors[b]
		if !IsHexColor(ha) || !IsHexColor(hb) {
			continue
		}
		la, lb := HexToOKLab(ha).L, HexToOKLab(hb).L
		report.SurfaceSteps = append(report.SurfaceSteps, SurfaceStep{
			From:   a,
			To:     b,
			DeltaL: math.Round((lb-la)*1000) / 1000,
			DeltaE: math.Round(DeltaE76(ha, hb)*10) / 10,
		})
	}

	report.Pass = len(report.FailingContrast) == 0 && len(report.ClosePairs) == 0
	return report
}

// FixContrast nudges OKLCH lightness on unlocked failing keys until they reach
// their contrast threshold against background, preserving hue and chroma as closely as possible.
func FixContrast(colors map[string]string, locked map[string]bool, opts AuditOptions) (map[string]string, []string) {
	opts = normalizeAuditOptions(opts)
	out := make(map[string]string, len(colors))
	for k, v := range colors {
		out[k] = v
	}
	bg := out["background"]
	if !IsHexColor(bg) {
		return out, nil
	}

	bgLight := getRelativeLuminance(bg) >= 0.35
	var changed []string

	for _, key := range contrastCheckKeys {
		if locked[key] {
			continue
		}
		hex := out[key]
		if !IsHexColor(hex) {
			continue
		}
		threshold := opts.MinAnsiContrast
		if key == "foreground" {
			threshold = opts.MinFgContrast
		}
		if ContrastRatio(hex, bg) >= threshold {
			continue
		}

		lch := HexToOKLCH(hex)
		lo, hi := 0.0, lch.L
		if !bgLight {
			lo, hi = lch.L, 1.0
		}

		best := hex
		for i := 0; i < 24; i++ {
			mid := (lo + hi) * 0.5
			candidate := OKLCHToHexGamutSafe(OKLCH{L: mid, C: lch.C, H: lch.H})
			if ContrastRatio(candidate, bg) >= threshold {
				best = candidate
				if bgLight {
					lo = mid
				} else {
					hi = mid
				}
			} else {
				if bgLight {
					hi = mid
				} else {
					lo = mid
				}
			}
		}

		if best != hex {
			out[key] = best
			changed = append(changed, key)
		}
	}

	return out, changed
}
