package template

import (
	"fmt"

	"aether/internal/color"
)

// ColorRoles holds the semantic color assignments used for template variable
// substitution. Each field maps to a template variable of the same name.
type ColorRoles struct {
	Background          string `json:"background"`
	Foreground          string `json:"foreground"`
	Black               string `json:"black"`
	Red                 string `json:"red"`
	Green               string `json:"green"`
	Yellow              string `json:"yellow"`
	Blue                string `json:"blue"`
	Magenta             string `json:"magenta"`
	Cyan                string `json:"cyan"`
	White               string `json:"white"`
	BrightBlack         string `json:"bright_black"`
	BrightRed           string `json:"bright_red"`
	BrightGreen         string `json:"bright_green"`
	BrightYellow        string `json:"bright_yellow"`
	BrightBlue          string `json:"bright_blue"`
	BrightMagenta       string `json:"bright_magenta"`
	BrightCyan          string `json:"bright_cyan"`
	BrightWhite         string `json:"bright_white"`
	Accent              string `json:"accent"`
	Cursor              string `json:"cursor"`
	SelectionForeground string `json:"selection_foreground"`
	SelectionBackground string `json:"selection_background"`
}

// semanticOrder maps ANSI color indices 0-15 to semantic role names.
var semanticOrder = [16]string{
	"black",
	"red",
	"green",
	"yellow",
	"blue",
	"magenta",
	"cyan",
	"white",
	"bright_black",
	"bright_red",
	"bright_green",
	"bright_yellow",
	"bright_blue",
	"bright_magenta",
	"bright_cyan",
	"bright_white",
}

// rolesMap returns a map of semantic name -> hex value from the given ColorRoles.
func rolesMap(roles ColorRoles) map[string]string {
	return map[string]string{
		"background":           roles.Background,
		"foreground":           roles.Foreground,
		"black":                roles.Black,
		"red":                  roles.Red,
		"green":                roles.Green,
		"yellow":               roles.Yellow,
		"blue":                 roles.Blue,
		"magenta":              roles.Magenta,
		"cyan":                 roles.Cyan,
		"white":                roles.White,
		"bright_black":         roles.BrightBlack,
		"bright_red":           roles.BrightRed,
		"bright_green":         roles.BrightGreen,
		"bright_yellow":        roles.BrightYellow,
		"bright_blue":          roles.BrightBlue,
		"bright_magenta":       roles.BrightMagenta,
		"bright_cyan":          roles.BrightCyan,
		"bright_white":         roles.BrightWhite,
		"accent":               roles.Accent,
		"cursor":               roles.Cursor,
		"selection_foreground": roles.SelectionForeground,
		"selection_background": roles.SelectionBackground,
	}
}

// alignSelection gives an untouched theme a readable selection pair while
// keeping any explicit selection fill from overrides. The legacy default paints
// the background color onto a fill that is only slightly lighter or darker,
// which Omarchy keeps because selection_foreground is set. Write a readable text
// color and point selection_background at the active fill so the panel and file
// agree. A custom pair is left alone.
func alignSelection(vars map[string]string, lightMode bool, explicitSelection bool) {
	alignSelectionWith(vars, lightMode, func(key, value string) {
		if key == "selection" && explicitSelection {
			return
		}
		vars[key] = value
	})
}

func alignSelectionWith(vars map[string]string, lightMode bool, set func(key, value string)) {
	derivedFill := selectionColor(vars, lightMode)
	set("selection", derivedFill)
	if vars["bright_fg"] == "" {
		return
	}
	if vars["selection_foreground"] == vars["background"] &&
		vars["selection_background"] == vars["foreground"] {
		fill := vars["selection"]
		if fill == "" {
			fill = derivedFill
		}
		// Stock Omarchy themes use bright_fg. On a light theme that is the
		// paler text color.
		text := vars["bright_fg"]
		if lightMode {
			text = vars["foreground"]
		}
		set("selection_foreground", readableText(vars, text, fill))
		set("selection_background", fill)
	}
}

// readableText keeps text when it reads well on fill. Otherwise it returns the
// foreground color, the background color or one of the extra colors, if one of
// them reads better.
func readableText(vars map[string]string, text, fill string, extra ...string) string {
	best := color.ContrastRatio(text, fill)
	if best >= 4.5 {
		return text
	}
	for _, key := range append([]string{"foreground", "background"}, extra...) {
		if ratio := color.ContrastRatio(vars[key], fill); ratio > best {
			text, best = vars[key], ratio
		}
	}
	return text
}

// MatchSelection fits the selection colors to an app that overrides only one of
// them, because the other one was chosen for the theme. Call it after
// RecomputeDerived.
func MatchSelection(vars, overrides map[string]string, explicitSelection bool) {
	text, fill := overrides["selection_foreground"], overrides["selection_background"]
	if fill != "" && text == "" {
		// The current text fits the theme fill. The bright foreground can be
		// the better choice on the app fill.
		vars["selection_foreground"] = readableText(vars, vars["selection_foreground"], fill, "bright_fg")
	}
	if text != "" && fill == "" {
		ratio := color.ContrastRatio(text, vars["selection_background"])
		if ratio < 4.5 && ratio < color.ContrastRatio(text, vars["foreground"]) {
			vars["selection_background"] = vars["foreground"]
			if !explicitSelection {
				vars["selection"] = vars["foreground"]
			}
		}
	}
	setEditorSelection(vars)
}

// VS Code paints the editor selection at 0x60 opacity over the editor
// background. The terminal uses the opaque fill and needs its own text color.
func setEditorSelection(vars map[string]string) {
	// A fill close to the background would vanish under transparency.
	vars["selection_tint"] = vars["selection_background"]
	if color.ContrastRatio(vars["selection_tint"], vars["background"]) < 1.5 {
		vars["selection_tint"] = vars["foreground"]
	}
	tint := color.HexToRGB(vars["selection_tint"])
	bg := color.HexToRGB(vars["background"])
	const alpha = 0x60 / 255.0
	blend := func(base, overlay float64) float64 {
		return base + alpha*(overlay-base)
	}
	fill := color.RGBToHex(blend(bg.R, tint.R), blend(bg.G, tint.G), blend(bg.B, tint.B))
	vars["editor_selection_foreground"] = readableText(vars, vars["selection_foreground"], fill)
}

func selectionColor(vars map[string]string, lightMode bool) string {
	// The legacy default is an inverted selection pair. Omarchy v4 only has a
	// selection background token and supplies its own foreground, so derive a
	// nearby surface color instead of exporting the normal foreground as a fill.
	if vars["selection_foreground"] == vars["background"] &&
		vars["selection_background"] == vars["foreground"] {
		if lightMode {
			return color.DarkenRGB(vars["background"], 85)
		}
		return color.LightenRGB(vars["background"], 10)
	}
	return vars["selection_background"]
}

// BuildVariables creates the full template variable map from color roles.
// It includes: semantic names, color0-15 aliases, extended colors, and
// derived shade variables (dark_bg, lighter_bg, orange, brown, etc.).
//
// overrides holds explicit semantic values that win over the derived defaults
// (the Shades editor pins a hand-tuned dark_bg/orange/etc. here). Pass nil when
// there are none. In practice the only keys that change anything are the
// derived shades: accent/cursor/selection (and background/foreground on
// imports) carry the same value already folded in via roles.
func BuildVariables(roles ColorRoles, lightMode bool, overrides map[string]string) map[string]string {
	vars := rolesMap(roles)

	// Ensure extended color defaults if empty
	if vars["accent"] == "" {
		vars["accent"] = vars["blue"]
	}
	if vars["cursor"] == "" {
		vars["cursor"] = vars["foreground"]
	}
	if vars["selection_foreground"] == "" {
		vars["selection_foreground"] = vars["background"]
	}
	if vars["selection_background"] == "" {
		vars["selection_background"] = vars["foreground"]
	}

	// Add color0-15 aliases (backwards compatibility with existing templates)
	for i, name := range semanticOrder {
		vars[fmt.Sprintf("color%d", i)] = vars[name]
	}

	// Theme type for VSCode and other templates. `mode` is the name omarchy's
	// colors.toml uses; `theme_type` is kept as an alias for existing templates.
	if lightMode {
		vars["theme_type"] = "light"
	} else {
		vars["theme_type"] = "dark"
	}
	vars["mode"] = vars["theme_type"]

	// Derived shade variables (matches omarchy-theme-set-templates)
	vars["bg"] = vars["background"]
	vars["fg"] = vars["foreground"]
	vars["dark_bg"] = color.DarkenRGB(vars["background"], 75)
	vars["darker_bg"] = color.DarkenRGB(vars["background"], 50)
	vars["lighter_bg"] = color.LightenRGB(vars["background"], 10)
	vars["dark_fg"] = color.DarkenRGB(vars["foreground"], 75)
	vars["light_fg"] = color.LightenRGB(vars["foreground"], 15)
	vars["bright_fg"] = color.LightenRGB(vars["foreground"], 25)
	vars["muted"] = vars["bright_black"]

	orange := color.LightenRGB(vars["red"], 15)
	vars["orange"] = orange
	vars["brown"] = color.DarkenRGB(orange, 60)

	// Explicit overrides win over the derived defaults (last word).
	for k, v := range overrides {
		if v != "" {
			vars[k] = v
		}
	}
	// The stored theme keeps the legacy selection pair as extended colors.
	// Those land in overrides and would put the background color back on
	// the fill, so align after they are applied. A custom pair or an explicit
	// selection override is kept as written.
	alignSelection(vars, lightMode, overrides["selection"] != "")
	setEditorSelection(vars)

	return vars
}

// RecomputeDerived recalculates alias and derived variables from the current
// base values in vars. Call this after applying per-app overrides so that
// overriding e.g. "background" also updates "bg", "dark_bg", etc.
// Variables that are explicitly present in overrides are preserved as-is.
func RecomputeDerived(vars map[string]string, overrides map[string]string) {
	set := func(key, value string) {
		if _, explicit := overrides[key]; !explicit {
			vars[key] = value
		}
	}

	set("bg", vars["background"])
	set("fg", vars["foreground"])
	set("dark_bg", color.DarkenRGB(vars["background"], 75))
	set("darker_bg", color.DarkenRGB(vars["background"], 50))
	set("lighter_bg", color.LightenRGB(vars["background"], 10))
	set("dark_fg", color.DarkenRGB(vars["foreground"], 75))
	set("light_fg", color.LightenRGB(vars["foreground"], 15))
	set("bright_fg", color.LightenRGB(vars["foreground"], 25))
	set("muted", vars["bright_black"])
	orange := color.LightenRGB(vars["red"], 15)
	set("orange", orange)
	set("brown", color.DarkenRGB(orange, 60))
	alignSelectionWith(vars, vars["theme_type"] == "light", set)
	set("mode", vars["theme_type"])

	for i, name := range semanticOrder {
		key := fmt.Sprintf("color%d", i)
		set(key, vars[name])
	}
}
