package template

import (
	"sort"
	"strings"
	"testing"

	"aether/internal/color"
)

func TestExtractVariableNames(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "simple variable",
			input: "{background}",
			want:  []string{"background"},
		},
		{
			name:  "strip modifier",
			input: "{blue.strip}",
			want:  []string{"blue"},
		},
		{
			name:  "rgb modifier",
			input: "{red.rgb}",
			want:  []string{"red"},
		},
		{
			name:  "rgba with alpha",
			input: "{background.rgba:0.5}",
			want:  []string{"background"},
		},
		{
			name:  "yaru modifier",
			input: "{accent.yaru}",
			want:  []string{"accent"},
		},
		{
			name:  "multiple variables",
			input: "bg={background} fg={foreground} accent={accent}",
			want:  []string{"accent", "background", "foreground"},
		},
		{
			name:  "deduplication",
			input: "{red} and also {red.strip} and {red.rgb}",
			want:  []string{"red"},
		},
		{
			name:  "mixed modifiers",
			input: "rgb({blue.strip}) rgba({green.rgba:0.3}) {yellow}",
			want:  []string{"blue", "green", "yellow"},
		},
		{
			name:  "no variables",
			input: "nothing here $notAVar",
			want:  nil,
		},
		{
			name:  "hyprland style",
			input: "$activeBorderColor = rgb({blue.strip})\ngeneral {\n    col.active_border = $activeBorderColor\n}",
			want:  []string{"blue"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractVariableNames(tt.input)
			sort.Strings(got)
			sort.Strings(tt.want)

			if len(got) != len(tt.want) {
				t.Errorf("ExtractVariableNames() = %v, want %v", got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("ExtractVariableNames() = %v, want %v", got, tt.want)
					return
				}
			}
		})
	}
}

func TestReplaceVariable(t *testing.T) {
	tests := []struct {
		name    string
		content string
		key     string
		value   string
		want    string
	}{
		{
			name:    "plain hex replacement",
			content: "color = {background}",
			key:     "background",
			value:   "#1e1e2e",
			want:    "color = #1e1e2e",
		},
		{
			name:    "strip modifier removes hash",
			content: "rgb({blue.strip})",
			key:     "blue",
			value:   "#89b4fa",
			want:    "rgb(89b4fa)",
		},
		{
			name:    "strip on value without hash",
			content: "{key.strip}",
			key:     "key",
			value:   "nohash",
			want:    "nohash",
		},
		{
			name:    "rgb modifier converts to decimal",
			content: "color: {red.rgb};",
			key:     "red",
			value:   "#f38ba8",
			want:    "color: 243,139,168;",
		},
		{
			name:    "rgb pure black",
			content: "{bg.rgb}",
			key:     "bg",
			value:   "#000000",
			want:    "0,0,0",
		},
		{
			name:    "rgb pure white",
			content: "{fg.rgb}",
			key:     "fg",
			value:   "#ffffff",
			want:    "255,255,255",
		},
		{
			name:    "rgb non-hex value passes through",
			content: "{key.rgb}",
			key:     "key",
			value:   "notahex",
			want:    "notahex",
		},
		{
			name:    "rgba default alpha",
			content: "{blue.rgba}",
			key:     "blue",
			value:   "#89b4fa",
			want:    "rgba(137, 180, 250, 1)",
		},
		{
			name:    "rgba custom alpha",
			content: "{blue.rgba:0.5}",
			key:     "blue",
			value:   "#89b4fa",
			want:    "rgba(137, 180, 250, 0.5)",
		},
		{
			name:    "rgba zero alpha",
			content: "{bg.rgba:0}",
			key:     "bg",
			value:   "#1e1e2e",
			want:    "rgba(30, 30, 46, 0)",
		},
		{
			name:    "rgba non-hex passes through",
			content: "{key.rgba:0.5}",
			key:     "key",
			value:   "notahex",
			want:    "notahex",
		},
		{
			name:    "yaru modifier blue",
			content: "icon-theme={accent.yaru}",
			key:     "accent",
			value:   "#89b4fa", // blue hue (~217°)
			want:    "icon-theme=Yaru-blue",
		},
		{
			name:    "yaru modifier red",
			content: "{accent.yaru}",
			key:     "accent",
			value:   "#ff0000",
			want:    "Yaru-red",
		},
		{
			name:    "yaru non-hex passes through",
			content: "{key.yaru}",
			key:     "key",
			value:   "notahex",
			want:    "notahex",
		},
		{
			name:    "multiple occurrences of same variable",
			content: "{bg} and {bg} again",
			key:     "bg",
			value:   "#000000",
			want:    "#000000 and #000000 again",
		},
		{
			name:    "all modifiers in one template",
			content: "{c} {c.strip} {c.rgb} {c.rgba} {c.rgba:0.3} {c.yaru}",
			key:     "c",
			value:   "#00ff00", // green hue (120°)
			want:    "#00ff00 00ff00 0,255,0 rgba(0, 255, 0, 1) rgba(0, 255, 0, 0.3) Yaru-sage",
		},
		{
			name:    "unrelated variables are untouched",
			content: "{other} stays, {mine} changes",
			key:     "mine",
			value:   "#aabbcc",
			want:    "{other} stays, #aabbcc changes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReplaceVariable(tt.content, tt.key, tt.value)
			if got != tt.want {
				t.Errorf("ReplaceVariable() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProcessTemplate(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		variables map[string]string
		want      string
	}{
		{
			name:    "single variable",
			content: "bg={background}",
			variables: map[string]string{
				"background": "#1e1e2e",
			},
			want: "bg=#1e1e2e",
		},
		{
			name:    "multiple variables",
			content: "bg={background}\nfg={foreground}\naccent={accent}",
			variables: map[string]string{
				"background": "#1e1e2e",
				"foreground": "#cdd6f4",
				"accent":     "#89b4fa",
			},
			want: "bg=#1e1e2e\nfg=#cdd6f4\naccent=#89b4fa",
		},
		{
			name:    "mixed modifiers across variables",
			content: "border=rgb({blue.strip})\noverlay={background.rgba:0.8}\nicons={accent.yaru}",
			variables: map[string]string{
				"blue":       "#89b4fa",
				"background": "#1e1e2e",
				"accent":     "#89b4fa",
			},
			want: "border=rgb(89b4fa)\noverlay=rgba(30, 30, 46, 0.8)\nicons=Yaru-blue",
		},
		{
			name:      "no variables in template",
			content:   "static content\nno placeholders here",
			variables: map[string]string{"background": "#000"},
			want:      "static content\nno placeholders here",
		},
		{
			name:      "empty template",
			content:   "",
			variables: map[string]string{"background": "#000"},
			want:      "",
		},
		{
			name:      "empty variables",
			content:   "{background}",
			variables: map[string]string{},
			want:      "{background}",
		},
		{
			name:    "real-world cava template",
			content: "[color]\nbackground = 'default'\nforeground = '{magenta}'\ngradient = 1\ngradient_color_1 = '{blue}'\ngradient_color_2 = '{magenta}'\ngradient_color_3 = '{cyan}'",
			variables: map[string]string{
				"magenta": "#cba6f7",
				"blue":    "#89b4fa",
				"cyan":    "#94e2d5",
			},
			want: "[color]\nbackground = 'default'\nforeground = '#cba6f7'\ngradient = 1\ngradient_color_1 = '#89b4fa'\ngradient_color_2 = '#cba6f7'\ngradient_color_3 = '#94e2d5'",
		},
		{
			name:    "real-world hyprland template",
			content: "$activeBorderColor = rgb({blue.strip})\ngeneral {\n    col.active_border = $activeBorderColor\n}",
			variables: map[string]string{
				"blue": "#89b4fa",
			},
			want: "$activeBorderColor = rgb(89b4fa)\ngeneral {\n    col.active_border = $activeBorderColor\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ProcessTemplate(tt.content, tt.variables)
			if got != tt.want {
				t.Errorf("ProcessTemplate() =\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// sampleRoles is a complete ColorRoles for variable-derivation tests.
func sampleRoles() ColorRoles {
	return ColorRoles{
		Background:          "#1e1e2e",
		Foreground:          "#cdd6f4",
		Black:               "#45475a",
		Red:                 "#f38ba8",
		Green:               "#a6e3a1",
		Yellow:              "#f9e2af",
		Blue:                "#89b4fa",
		Magenta:             "#cba6f7",
		Cyan:                "#94e2d5",
		White:               "#bac2de",
		BrightBlack:         "#585b70",
		BrightRed:           "#f38ba8",
		BrightGreen:         "#a6e3a1",
		BrightYellow:        "#f9e2af",
		BrightBlue:          "#89b4fa",
		BrightMagenta:       "#cba6f7",
		BrightCyan:          "#94e2d5",
		BrightWhite:         "#a6adc8",
		Accent:              "#89b4fa",
		Cursor:              "#cdd6f4",
		SelectionForeground: "#1e1e2e",
		SelectionBackground: "#585b70",
	}
}

// A pinned shade override wins over the derived default, while non-pinned
// shades stay derived. This backs the Shades editor's per-color pinning.
func TestBuildVariablesOverrides(t *testing.T) {
	roles := sampleRoles()
	derived := BuildVariables(roles, false, nil)["dark_bg"]

	vars := BuildVariables(roles, false, map[string]string{
		"dark_bg": "#abcdef",
		"orange":  "#ff8800",
	})
	if vars["dark_bg"] != "#abcdef" {
		t.Errorf("dark_bg = %q, want pinned #abcdef", vars["dark_bg"])
	}
	if vars["orange"] != "#ff8800" {
		t.Errorf("orange = %q, want pinned #ff8800", vars["orange"])
	}
	// A non-pinned shade is still derived (and the pin didn't leak into it).
	if vars["darker_bg"] == "#abcdef" {
		t.Errorf("darker_bg should stay derived, got the pinned value")
	}
	// Sanity: the pin actually changed dark_bg away from its derived default.
	if derived == "#abcdef" {
		t.Skip("derived dark_bg coincidentally equals the pin; test is vacuous")
	}
}

func TestBuildVariablesDerivesOmarchySelection(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground

	dark := BuildVariables(roles, false, nil)
	if got, want := dark["selection"], "#353543"; got != want {
		t.Errorf("dark selection = %q, want %q", got, want)
	}

	light := BuildVariables(roles, true, nil)
	if got, want := light["selection"], "#1a1a27"; got != want {
		t.Errorf("light selection = %q, want %q", got, want)
	}
	if dark["selection_foreground"] != dark["bright_fg"] {
		t.Errorf("dark selection_foreground = %q, want bright_fg %q", dark["selection_foreground"], dark["bright_fg"])
	}
	if dark["selection_background"] != dark["selection"] {
		t.Errorf("dark selection_background = %q, want fill %q", dark["selection_background"], dark["selection"])
	}
	if ratio := color.ContrastRatio(dark["selection_foreground"], dark["selection"]); ratio < 4.5 {
		t.Errorf("dark selection contrast = %v, want at least 4.5", ratio)
	}
	if light["selection_foreground"] != roles.Foreground {
		t.Errorf("light selection_foreground = %q, want foreground %q", light["selection_foreground"], roles.Foreground)
	}
	if light["selection_background"] != light["selection"] {
		t.Errorf("light selection_background = %q, want fill %q", light["selection_background"], light["selection"])
	}
}

func TestLightThemeSelectionStaysReadable(t *testing.T) {
	roles := sampleRoles()
	roles.Background = "#eff1f5"
	roles.Foreground = "#4c4f69"
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground

	vars := BuildVariables(roles, true, nil)
	if ratio := color.ContrastRatio(vars["selection_foreground"], vars["selection"]); ratio < 4.5 {
		t.Errorf("light selection contrast = %v, want at least 4.5 (%s on %s)", ratio, vars["selection_foreground"], vars["selection"])
	}

	pinned := BuildVariables(roles, true, map[string]string{"selection": "#1e66f5"})
	if pinned["selection_foreground"] != roles.Background {
		t.Errorf("selection_foreground on a dark pinned fill = %q, want background %q", pinned["selection_foreground"], roles.Background)
	}
}

// VS Code and Zed draw the tint translucent, which hides the default fill.
func TestSelectionTintStandsOut(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground
	for _, light := range []bool{false, true} {
		if got := BuildVariables(roles, light, nil)["selection_tint"]; got != roles.Foreground {
			t.Errorf("tint for the default fill = %q, want foreground %q (light %v)", got, roles.Foreground, light)
		}
	}
	custom := map[string]string{"selection_foreground": "#ffffff", "selection_background": "#1e66f5"}
	if got := BuildVariables(roles, false, custom)["selection_tint"]; got != "#1e66f5" {
		t.Errorf("tint for a custom fill = %q, want #1e66f5", got)
	}
}

func TestBuildVariablesPreservesCustomSelection(t *testing.T) {
	roles := sampleRoles()
	vars := BuildVariables(roles, false, nil)

	if got, want := vars["selection"], roles.SelectionBackground; got != want {
		t.Errorf("selection = %q, want custom background %q", got, want)
	}
	if vars["selection_foreground"] != roles.SelectionForeground {
		t.Errorf("selection_foreground = %q, want custom %q", vars["selection_foreground"], roles.SelectionForeground)
	}
}

func TestRecomputeDerivedRepairsDarkSelectionOnce(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground
	vars := BuildVariables(roles, false, nil)
	before := vars["selection_foreground"]
	RecomputeDerived(vars, nil)
	if vars["selection_foreground"] != before {
		t.Errorf("second derive changed selection_foreground from %s to %s", before, vars["selection_foreground"])
	}
	if vars["selection_background"] != vars["selection"] {
		t.Errorf("selection_background = %q, want %q", vars["selection_background"], vars["selection"])
	}
}

func TestStoredLegacySelectionOverrideStillAligns(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground
	vars := BuildVariables(roles, false, map[string]string{
		"selection_foreground": roles.Background,
		"selection_background": roles.Foreground,
	})
	if vars["selection_foreground"] != vars["bright_fg"] {
		t.Errorf("stored default selection_foreground = %q, want bright_fg %q", vars["selection_foreground"], vars["bright_fg"])
	}
	light := BuildVariables(roles, true, map[string]string{
		"selection_foreground": roles.Background,
		"selection_background": roles.Foreground,
	})
	if light["selection_foreground"] != roles.Foreground {
		t.Errorf("light selection_foreground = %q, want foreground %q", light["selection_foreground"], roles.Foreground)
	}
	custom := BuildVariables(roles, false, map[string]string{
		"selection_foreground": "#abcdef",
		"selection_background": "#123456",
	})
	if custom["selection_foreground"] != "#abcdef" || custom["selection"] != "#123456" {
		t.Errorf("custom selection = %s / %s", custom["selection_foreground"], custom["selection"])
	}
}

func TestExplicitSelectionOverrideIsPreserved(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground

	t.Run("dark blueprint pinning selection only", func(t *testing.T) {
		vars := BuildVariables(roles, false, map[string]string{
			"selection": "#334455",
		})
		if vars["selection"] != "#334455" {
			t.Errorf("selection = %q, want #334455", vars["selection"])
		}
		if vars["selection_foreground"] != vars["bright_fg"] {
			t.Errorf("selection_foreground = %q, want bright_fg %q", vars["selection_foreground"], vars["bright_fg"])
		}
		if vars["selection_background"] != "#334455" {
			t.Errorf("selection_background = %q, want #334455", vars["selection_background"])
		}
	})

	t.Run("dark theme with legacy pair and pinned selection", func(t *testing.T) {
		vars := BuildVariables(roles, false, map[string]string{
			"selection":            "#334455",
			"selection_foreground": roles.Background,
			"selection_background": roles.Foreground,
		})
		if vars["selection"] != "#334455" {
			t.Errorf("selection = %q, want #334455", vars["selection"])
		}
		if vars["selection_foreground"] != vars["bright_fg"] {
			t.Errorf("selection_foreground = %q, want bright_fg %q", vars["selection_foreground"], vars["bright_fg"])
		}
		if vars["selection_background"] != "#334455" {
			t.Errorf("selection_background = %q, want #334455", vars["selection_background"])
		}
	})

	t.Run("light theme with pinned selection", func(t *testing.T) {
		vars := BuildVariables(roles, true, map[string]string{
			"selection": "#aabbcc",
		})
		if vars["selection"] != "#aabbcc" {
			t.Errorf("selection = %q, want #aabbcc", vars["selection"])
		}
		if vars["selection_foreground"] != roles.Background {
			t.Errorf("selection_foreground = %q, want background %q", vars["selection_foreground"], roles.Background)
		}
	})

	t.Run("distinct explicit selection and selection_background", func(t *testing.T) {
		vars := BuildVariables(roles, false, map[string]string{
			"selection":            "#334455",
			"selection_background": "#667788",
			"selection_foreground": "#ffffff",
		})
		if vars["selection"] != "#334455" {
			t.Errorf("selection = %q, want #334455", vars["selection"])
		}
		if vars["selection_background"] != "#667788" {
			t.Errorf("selection_background = %q, want #667788", vars["selection_background"])
		}
		if vars["selection_foreground"] != "#ffffff" {
			t.Errorf("selection_foreground = %q, want #ffffff", vars["selection_foreground"])
		}
	})

	t.Run("empty selection override derives fill", func(t *testing.T) {
		vars := BuildVariables(roles, false, map[string]string{
			"selection": "",
		})
		if vars["selection"] != "#353543" {
			t.Errorf("selection = %q, want derived #353543", vars["selection"])
		}
	})

	t.Run("RecomputeDerived aligns selection_background to explicit selection", func(t *testing.T) {
		vars := map[string]string{
			"background":           roles.Background,
			"foreground":           roles.Foreground,
			"red":                  roles.Red,
			"bright_black":         roles.BrightBlack,
			"selection":            "#334455",
			"selection_foreground": roles.Background,
			"selection_background": roles.Foreground,
			"theme_type":           "dark",
		}
		RecomputeDerived(vars, map[string]string{"selection": "#334455"})
		if vars["selection"] != "#334455" {
			t.Errorf("selection = %q, want #334455", vars["selection"])
		}
		if vars["selection_foreground"] != vars["bright_fg"] {
			t.Errorf("selection_foreground = %q, want bright_fg %q", vars["selection_foreground"], vars["bright_fg"])
		}
		if vars["selection_background"] != "#334455" {
			t.Errorf("selection_background = %q, want #334455", vars["selection_background"])
		}
	})
}

func TestReportedDarkWallpaperSelectionStaysReadable(t *testing.T) {
	roles := sampleRoles()
	roles.Background = "#050603"
	roles.Foreground = "#d7d5c4"
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground

	vars := BuildVariables(roles, false, nil)
	if vars["selection"] == roles.Background || vars["selection_foreground"] == roles.Background {
		t.Fatalf("selection pair still uses the background: fill %s text %s", vars["selection"], vars["selection_foreground"])
	}
	if ratio := color.ContrastRatio(vars["selection_foreground"], vars["selection"]); ratio < 4.5 {
		t.Errorf("reported dark wallpaper contrast = %v, want at least 4.5 (%s on %s)", ratio, vars["selection_foreground"], vars["selection"])
	}
}

func TestRenderedDarkSelectionUsesBrightForeground(t *testing.T) {
	roles := sampleRoles()
	roles.SelectionForeground = roles.Background
	roles.SelectionBackground = roles.Foreground
	vars := BuildVariables(roles, false, nil)
	got := ProcessTemplate("selection = \"{selection}\"\nselection_foreground = \"{selection_foreground}\"\n", vars)
	want := "selection = \"" + vars["selection"] + "\"\nselection_foreground = \"" + vars["bright_fg"] + "\"\n"
	if got != want {
		t.Errorf("rendered =\n%s\nwant:\n%s", got, want)
	}
}

// RecomputeDerived (run for per-app overrides) must NOT recompute a key listed
// in its explicit set — that's how a globally pinned shade survives when an app
// also has its own overrides. Without it in the set, the shade re-derives.
func TestRecomputeDerivedPreservesExplicit(t *testing.T) {
	roles := sampleRoles()

	kept := BuildVariables(roles, false, map[string]string{"dark_bg": "#abcdef"})
	RecomputeDerived(kept, map[string]string{"dark_bg": "#abcdef"})
	if kept["dark_bg"] != "#abcdef" {
		t.Errorf("dark_bg = %q, want preserved #abcdef", kept["dark_bg"])
	}

	dropped := BuildVariables(roles, false, map[string]string{"dark_bg": "#abcdef"})
	RecomputeDerived(dropped, map[string]string{})
	if dropped["dark_bg"] == "#abcdef" {
		t.Errorf("dark_bg should re-derive when not in the explicit set")
	}
}

func TestBuildVariables(t *testing.T) {
	roles := ColorRoles{
		Background:          "#1e1e2e",
		Foreground:          "#cdd6f4",
		Black:               "#45475a",
		Red:                 "#f38ba8",
		Green:               "#a6e3a1",
		Yellow:              "#f9e2af",
		Blue:                "#89b4fa",
		Magenta:             "#cba6f7",
		Cyan:                "#94e2d5",
		White:               "#bac2de",
		BrightBlack:         "#585b70",
		BrightRed:           "#f38ba8",
		BrightGreen:         "#a6e3a1",
		BrightYellow:        "#f9e2af",
		BrightBlue:          "#89b4fa",
		BrightMagenta:       "#cba6f7",
		BrightCyan:          "#94e2d5",
		BrightWhite:         "#a6adc8",
		Accent:              "#89b4fa",
		Cursor:              "#cdd6f4",
		SelectionForeground: "#1e1e2e",
		SelectionBackground: "#585b70",
	}

	t.Run("dark mode", func(t *testing.T) {
		vars := BuildVariables(roles, false, nil)

		// Check base colors
		if vars["background"] != "#1e1e2e" {
			t.Errorf("background = %s, want #1e1e2e", vars["background"])
		}
		if vars["foreground"] != "#cdd6f4" {
			t.Errorf("foreground = %s, want #cdd6f4", vars["foreground"])
		}

		// Check ANSI aliases
		if vars["color0"] != "#45475a" {
			t.Errorf("color0 = %s, want #45475a", vars["color0"])
		}
		if vars["color1"] != "#f38ba8" {
			t.Errorf("color1 = %s, want #f38ba8", vars["color1"])
		}

		// Check derived variables exist and are hex
		for _, key := range []string{"bg", "fg", "dark_bg", "darker_bg", "lighter_bg", "dark_fg", "light_fg", "bright_fg", "orange", "brown"} {
			if v := vars[key]; v == "" || v[0] != '#' {
				t.Errorf("%s = %q, expected non-empty hex", key, v)
			}
		}

		// Check aliases
		if vars["bg"] != vars["background"] {
			t.Errorf("bg = %s, want %s (same as background)", vars["bg"], vars["background"])
		}
		if vars["muted"] != vars["bright_black"] {
			t.Errorf("muted = %s, want %s (same as bright_black)", vars["muted"], vars["bright_black"])
		}

		// Check theme type
		if vars["theme_type"] != "dark" {
			t.Errorf("theme_type = %s, want dark", vars["theme_type"])
		}
	})

	t.Run("light mode", func(t *testing.T) {
		vars := BuildVariables(roles, true, nil)
		if vars["theme_type"] != "light" {
			t.Errorf("theme_type = %s, want light", vars["theme_type"])
		}
	})

	t.Run("defaults for empty extended colors", func(t *testing.T) {
		emptyRoles := ColorRoles{
			Background: "#1e1e2e",
			Foreground: "#cdd6f4",
			Blue:       "#89b4fa",
		}
		vars := BuildVariables(emptyRoles, false, nil)

		if vars["accent"] != "#89b4fa" {
			t.Errorf("accent = %s, want #89b4fa (default to blue)", vars["accent"])
		}
		if vars["cursor"] != "#cdd6f4" {
			t.Errorf("cursor = %s, want #cdd6f4 (default to foreground)", vars["cursor"])
		}
		if vars["selection_foreground"] != vars["bright_fg"] {
			t.Errorf("selection_foreground = %s, want bright_fg %s", vars["selection_foreground"], vars["bright_fg"])
		}
		if vars["selection_background"] != vars["selection"] {
			t.Errorf("selection_background = %s, want derived selection %s", vars["selection_background"], vars["selection"])
		}
		if color.ContrastRatio(vars["selection_foreground"], vars["selection"]) < 4.5 {
			t.Errorf("selection contrast %v is below 4.5 (%s on %s)", color.ContrastRatio(vars["selection_foreground"], vars["selection"]), vars["selection_foreground"], vars["selection"])
		}
	})
}

func TestRecomputeDerived(t *testing.T) {
	// Start with a base variable set
	vars := map[string]string{
		"background":           "#1e1e2e",
		"foreground":           "#cdd6f4",
		"red":                  "#f38ba8",
		"magenta":              "#cba6f7",
		"bright_black":         "#45475a",
		"bright_magenta":       "#cba6f7",
		"selection_background": "#45475a",
	}
	// Simulate BuildVariables setting initial derived values
	vars["bg"] = vars["background"]
	vars["fg"] = vars["foreground"]

	t.Run("override background propagates to bg and dark_bg", func(t *testing.T) {
		merged := make(map[string]string, len(vars))
		for k, v := range vars {
			merged[k] = v
		}
		merged["background"] = "#ff0000" // override
		overrides := map[string]string{"background": "#ff0000"}

		RecomputeDerived(merged, overrides)

		if merged["bg"] != "#ff0000" {
			t.Errorf("bg = %s, want #ff0000", merged["bg"])
		}
		if !strings.HasPrefix(merged["dark_bg"], "#") {
			t.Errorf("dark_bg should be computed, got %s", merged["dark_bg"])
		}
		if merged["dark_bg"] == "" {
			t.Error("dark_bg should not be empty")
		}
	})

	t.Run("explicit override of derived var is preserved", func(t *testing.T) {
		merged := make(map[string]string, len(vars))
		for k, v := range vars {
			merged[k] = v
		}
		merged["background"] = "#ff0000"
		merged["dark_bg"] = "#00ff00" // explicit override
		overrides := map[string]string{
			"background": "#ff0000",
			"dark_bg":    "#00ff00",
		}

		RecomputeDerived(merged, overrides)

		// dark_bg was explicitly overridden, should NOT be recomputed
		if merged["dark_bg"] != "#00ff00" {
			t.Errorf("dark_bg = %s, want #00ff00 (explicit override)", merged["dark_bg"])
		}
		// bg was NOT explicitly overridden, should be recomputed from background
		if merged["bg"] != "#ff0000" {
			t.Errorf("bg = %s, want #ff0000 (derived from background)", merged["bg"])
		}
	})
}
