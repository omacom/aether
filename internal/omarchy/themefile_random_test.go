package omarchy

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// randomKeys are every name a palette color goes by.
var randomKeys = []string{
	"background", "bg", "foreground", "fg", "accent", "cursor", "selection", "selection_background", "selection_foreground", "muted",
	"dark_background", "dark_bg", "darker_bg", "lighter_background", "dark_foreground", "light_fg", "bright_foreground", "bright_fg",
	"red", "green", "yellow", "blue", "magenta", "purple", "cyan", "orange", "brown", "bright_red", "bright_purple", "bright_blue",
	"color0", "color1", "color4", "color7", "color8", "color9", "color13", "color15", "hyprland_active_border", "splash_background",
}

func randomColor(r *rand.Rand) string {
	// A small set, so that colors coincide, as in real themes.
	return []string{"#000000", "#ffffff", "#1a1b26", "#e1e2e7", "#ff0000", "#00ff00", "#0000ff", "#808080", "#C0FFEE", "#7aa2f780"}[r.IntN(10)]
}

// randomTheme is a theme.toml in a random layout and style. Some have no
// background for the shown mode, which Omarchy refuses.
func randomTheme(r *rand.Rand) string {
	var tables []string
	switch r.IntN(6) {
	case 0:
		tables = []string{"colors"}
	case 1:
		tables = []string{"dark.colors"}
	case 2:
		tables = []string{"dark.colors", "light.colors"}
	case 3:
		tables = []string{"colors", "light.colors"}
	case 4:
		tables = []string{"colors", "dark.colors"}
	default:
		tables = []string{"colors", "dark.colors", "light.colors"}
	}
	density := 2 + r.IntN(6)
	var head, body strings.Builder
	if r.IntN(3) == 0 {
		fmt.Fprintf(&head, "theme.mode = %q\n", themeModes[r.IntN(2)])
	}
	for i, table := range tables {
		var pairs []string
		for _, key := range randomKeys {
			basic := key == "background" || key == "foreground"
			if basic && (i == 0 && r.IntN(12) > 0 || r.IntN(3) == 0) || !basic && r.IntN(density) == 0 {
				pairs = append(pairs, fmt.Sprintf("%s = %q", key, randomColor(r)))
			}
		}
		if len(pairs) == 0 {
			pairs = []string{fmt.Sprintf("red = %q", randomColor(r))}
		}
		r.Shuffle(len(pairs), func(a, b int) { pairs[a], pairs[b] = pairs[b], pairs[a] })
		switch r.IntN(4) {
		case 0: // inline
			fmt.Fprintf(&head, "%s = { %s }\n", table, strings.Join(pairs, ", "))
		case 1: // dotted
			for _, pair := range pairs {
				fmt.Fprintf(&head, "%s.%s # %d\n", table, pair, i)
			}
		default:
			fmt.Fprintf(&body, "\n# table %d\n[%s]\n%s\n", i, table, strings.Join(pairs, "\n"))
		}
	}
	text := head.String() + body.String()
	if r.IntN(4) == 0 {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// randomEdit is one change and the check of its result.
func randomEdit(r *rand.Rand, f *ThemeFile) (label string, changes ThemeEdits, check func(t *testing.T, got string)) {
	changes = currentState(f)
	unchanged := func(t *testing.T, got string, mode, now string, allowed ...string) {
		t.Helper()
		after := mustParse(t, got)
		if changed := unexpectedChanges(f.Palettes[mode], after.Palettes[now], allowed...); changed != nil {
			t.Errorf("%s: %s changed %v\nfrom %q\nto   %q", label, mode, changed, f.Text, got)
		}
	}
	switch kind := r.IntN(5); {
	case kind == 0 && len(f.Modes) == 1:
		add := otherMode(f.Modes[0])
		converted := PaletteFromColorsToml("background = \"#fafafa\"\nforeground = \"#202020\"\nred = \"#c00000\"\ngreen = \"#00a000\"\nyellow = \"#a0a000\"\nblue = \"#0000c0\"\nmagenta = \"#a000a0\"\ncyan = \"#00a0a0\"\n")
		return "add " + add, ThemeEdits{Palettes: map[string]ThemePalette{add: converted}}, func(t *testing.T, got string) {
			t.Helper()
			after := mustParse(t, got)
			if len(after.Modes) != 2 || after.Mode != f.Mode {
				t.Errorf("add: %s of %v\nfrom %q\nto   %q", after.Mode, after.Modes, f.Text, got)
				return
			}
			unchanged(t, got, f.Mode, f.Mode)
			natives := slices.Collect(mapKeys(after.Palettes[add].Native))
			if changed := unexpectedChanges(converted, after.Palettes[add], natives...); changed != nil {
				t.Errorf("add: %v\nfrom %q\nto   %q", changed, f.Text, got)
			}
		}
	case kind == 1 && len(f.Modes) == 1:
		mode := otherMode(f.Modes[0])
		return "mode", ThemeEdits{Mode: mode}, func(t *testing.T, got string) {
			t.Helper()
			if after := mustParse(t, got); !slices.Equal(after.Modes, []string{mode}) {
				t.Errorf("mode: %v\nfrom %q\nto   %q", after.Modes, f.Text, got)
				return
			}
			unchanged(t, got, f.Modes[0], mode)
		}
	}
	mode := f.Modes[r.IntN(len(f.Modes))]
	palette := changes.Palettes[mode]
	var keys []string
	for range 1 + r.IntN(3) {
		key := paletteKeys[r.IntN(len(paletteKeys))]
		setColor(&palette, key, "#123abc")
		keys = append(keys, key)
	}
	changes.Palettes[mode] = palette
	label = fmt.Sprintf("color %s %v", mode, keys)
	return label, changes, func(t *testing.T, got string) {
		t.Helper()
		after := mustParse(t, got)
		if after.Mode != f.Mode || !slices.Equal(after.Modes, f.Modes) {
			t.Errorf("%s: %s of %v\nfrom %q\nto   %q", label, after.Mode, after.Modes, f.Text, got)
			return
		}
		for _, key := range keys {
			if c := resolvedKey(t, got, mode, key); !sameColor(c, "#123abc") {
				t.Errorf("%s: %s = %s\nfrom %q\nto   %q", label, key, c, f.Text, got)
			}
		}
		for _, m := range f.Modes {
			if m == mode {
				unchanged(t, got, m, m, append(unsetKeys(f.Palettes[m]), keys...)...)
			} else {
				unchanged(t, got, m, m)
			}
		}
	}
}

// TestThemeFileRandomLayouts edits themes of every mix of names, tables and
// styles. A refusal is allowed; a wrong result is not.
func TestThemeFileRandomLayouts(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	count := 6000
	if testing.Short() {
		count = 500
	}
	edits, refused := 0, map[string]int{}
	for range count {
		text := randomTheme(r)
		f, err := ParseThemeFile(text, "")
		if err != nil {
			continue
		}
		if got, err := f.Edit(currentState(f)); err != nil || got != text {
			t.Fatalf("no-op: %v\n%q\n%q", err, text, got)
		}
		label, changes, check := randomEdit(r, f)
		got, err := f.Edit(changes)
		if err != nil {
			refused[strings.Fields(label)[0]]++
			continue
		}
		edits++
		check(t, got)
		if t.Failed() {
			return
		}
	}
	t.Logf("%d edits made, refused %v", edits, refused)
}
