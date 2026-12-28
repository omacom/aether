package omarchy

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// refusedFixtures are files Omarchy does not take.
var refusedFixtures = []string{
	"no-background", "no-colors", "empty", "broken", "duplicate-key",
	"toml11-inline", "toml11-trailing-comma", "toml11-escape", "toml11-time", "bom",
}

func themeFixtures(t testing.TB) map[string]string {
	t.Helper()
	paths, err := filepath.Glob("testdata/themefile/*.toml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	fixtures := map[string]string{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		fixtures[strings.TrimSuffix(filepath.Base(path), ".toml")] = string(data)
	}
	return fixtures
}

func mustParse(t testing.TB, text string) *ThemeFile {
	t.Helper()
	f, err := ParseThemeFile(text, "")
	if err != nil {
		t.Fatalf("parse: %v\n%s", err, text)
	}
	return f
}

func mustEdit(t testing.TB, f *ThemeFile, changes ThemeEdits) string {
	t.Helper()
	text, err := f.Edit(changes)
	if err != nil {
		t.Fatalf("edit: %v\n%s", err, f.Text)
	}
	return text
}

func copyPalette(p ThemePalette) ThemePalette {
	c := ThemePalette{Colors: p.Colors, Extended: map[string]string{}, Native: map[string]string{}}
	for k, v := range p.Extended {
		c.Extended[k] = v
	}
	for k, v := range p.Native {
		c.Native[k] = v
	}
	return c
}

func copyLook(l LookSettings) *LookSettings {
	c := &LookSettings{Both: map[string]LookValue{}, Light: map[string]LookValue{}, Dark: map[string]LookValue{}}
	for _, mode := range lookLayers {
		for k, v := range l.layer(mode) {
			c.layer(mode)[k] = v
		}
	}
	return c
}

// currentState is every field of an edit set to what the file already has.
func currentState(f *ThemeFile) ThemeEdits {
	changes := ThemeEdits{Palettes: map[string]ThemePalette{}, Look: copyLook(f.Look)}
	for mode, p := range f.Palettes {
		changes.Palettes[mode] = copyPalette(p)
	}
	if len(f.Modes) == 1 {
		changes.Mode = f.Modes[0]
	}
	return changes
}

func TestThemeFileParse(t *testing.T) {
	for name, text := range themeFixtures(t) {
		t.Run(name, func(t *testing.T) {
			f, err := ParseThemeFile(text, "")
			if slices.Contains(refusedFixtures, name) {
				var fileErr *ThemeFileError
				if !errors.As(err, &fileErr) || fileErr.Code != ErrDamaged {
					t.Fatalf("want a damaged error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(f.Modes, f.Mode) || len(f.Palettes) != len(f.Modes) {
				t.Errorf("mode %q, modes %v, %d palettes", f.Mode, f.Modes, len(f.Palettes))
			}
		})
	}
}

func TestThemeFileModes(t *testing.T) {
	fixtures := themeFixtures(t)
	for _, c := range []struct{ fixture, chosen, mode, modes string }{
		{"colors-only", "", "dark", "dark"},
		{"colors-only", "light", "dark", "dark"}, // a choice the theme lacks
		{"colors-only-light", "", "light", "light"},
		{"mode-tables", "", "light", "light dark"},
		{"mode-tables", "dark", "dark", "light dark"},
		{"dark-only", "light", "dark", "dark"},
		{"shared-plus-light", "", "dark", "light dark"},
		{"shared-plus-dark", "", "light", "light dark"},
		{"shared-plus-both", "", "dark", "light dark"},
		{"declared-mode", "", "light", "light"},
		{"declared-missing-mode", "", "dark", "dark"},
		{"full", "", "dark", "light dark"},
		{"full", "light", "light", "light dark"},
	} {
		f, err := ParseThemeFile(fixtures[c.fixture], c.chosen)
		if err != nil {
			t.Fatalf("%s: %v", c.fixture, err)
		}
		if f.Mode != c.mode || strings.Join(f.Modes, " ") != c.modes {
			t.Errorf("%s chosen %q: mode %q modes %v, want %q %q", c.fixture, c.chosen, f.Mode, f.Modes, c.mode, c.modes)
		}
	}
}

func TestThemeFileRead(t *testing.T) {
	f := mustParse(t, themeFixtures(t)["full"])
	want := []string{"bar", "desktop", "hyprland", "neovim", "shell", "terminal"}
	if !slices.Equal(f.Kept, want) {
		t.Errorf("kept %v, want %v", f.Kept, want)
	}
	if !f.TerminalBlur["dark"] || !f.TerminalBlur["light"] {
		t.Errorf("terminal blur %v", f.TerminalBlur)
	}
	for key, value := range map[string]any{
		LookGapsOut: 12, LookRounding: 12, LookActiveBorder: "accent magenta 45deg",
		LookShadowRange: 18, LookTermOpacity: 0.92,
	} {
		if got := f.Look.Both[key]; got.State != LookOK || !reflect.DeepEqual(got.Value, value) {
			t.Errorf("%s = %#v, want %#v", key, got, value)
		}
	}
	if got := f.Look.Light[LookTermOpacity]; got.Value != 0.98 {
		t.Errorf("light opacity %#v", got)
	}
	if len(mustParse(t, themeFixtures(t)["mode-tables"]).Kept) != 0 {
		t.Error("a theme of colors keeps no sections")
	}

	rejected := mustParse(t, themeFixtures(t)["look-rejected"]).Look.Both
	for _, spec := range lookSpecs {
		if got := rejected[spec.key]; got.State != LookRejected || got.Raw == "" || got.Value != nil {
			t.Errorf("%s = %#v, want rejected", spec.key, got)
		}
	}
	locked := mustParse(t, themeFixtures(t)["look-locked"]).Look.Both
	if locked[LookBlurSize].State != LookLocked || locked[LookBlurSize].Raw != "3" {
		t.Errorf("blur size %#v, want locked", locked[LookBlurSize])
	}
}

func TestThemeFileNoEditKeepsBytes(t *testing.T) {
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		for label, changes := range map[string]ThemeEdits{"zero": {}, "current state": currentState(f)} {
			if got, err := f.Edit(changes); err != nil || got != text {
				t.Errorf("%s, %s: err %v\n%s", name, label, err, got)
			}
		}
	}
}

// sameColorChange reports the palette entries of after that differ from before,
// apart from the named ones.
func unexpectedChanges(before, after ThemePalette, allowed ...string) []string {
	var changed []string
	for i, key := range slotKeys {
		if !slices.Contains(allowed, key) && !sameColor(before.Colors[i], after.Colors[i]) {
			changed = append(changed, key+": "+before.Colors[i]+" -> "+after.Colors[i])
		}
	}
	for _, pair := range extendedKeys {
		key := pair[1]
		if key == "cursor" {
			key = "bright_foreground"
		}
		if !slices.Contains(allowed, key) && !sameColor(before.Extended[pair[0]], after.Extended[pair[0]]) {
			changed = append(changed, pair[1]+": "+before.Extended[pair[0]]+" -> "+after.Extended[pair[0]])
		}
	}
	for key, value := range before.Native {
		if !slices.Contains(allowed, key) && after.Native[key] != value {
			changed = append(changed, key+": "+value+" -> "+after.Native[key])
		}
	}
	for key := range after.Native {
		if _, ok := before.Native[key]; !ok && !slices.Contains(allowed, key) {
			changed = append(changed, "new "+key)
		}
	}
	return changed
}

// unsetKeys are the colors a palette does not have.
func unsetKeys(p ThemePalette) []string {
	var unset []string
	for _, key := range paletteKeys {
		i := slices.Index(slotKeys[:], key)
		if i >= 0 && p.Colors[i] == "" {
			unset = append(unset, key)
		}
		for _, pair := range extendedKeys {
			if pair[1] == key && p.Extended[pair[0]] == "" {
				unset = append(unset, key)
			}
		}
	}
	return unset
}

// setColor changes one editable color of a palette, by Omarchy's name.
func setColor(p *ThemePalette, key, value string) {
	if i := slices.Index(slotKeys[:], key); i >= 0 {
		p.Colors[i] = value
	}
	for _, pair := range extendedKeys {
		if pair[1] == key {
			p.Extended[pair[0]] = value
		}
	}
}

// outsideColors is what a color edit must leave alone.
func outsideColors(t testing.TB, text string) map[string]any {
	t.Helper()
	doc, err := parseTomlDoc(text)
	if err != nil {
		t.Fatal(err)
	}
	values := doc.values
	delete(values, "colors")
	for _, mode := range themeModes {
		if table := tableOf(values[mode]); table != nil {
			delete(table, "colors")
		}
	}
	if theme := tableOf(values["theme"]); theme != nil {
		delete(theme, "mode")
	}
	return pruneEmpty(values)
}

// TestThemeFileColorEdits changes every editable color of every mode of every
// layout: the result has that color and no other value differs.
func TestThemeFileColorEdits(t *testing.T) {
	edits, refused := 0, 0
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		for _, mode := range f.Modes {
			for _, key := range paletteKeys {
				changes := currentState(f)
				palette := changes.Palettes[mode]
				setColor(&palette, key, "#123abc")
				changes.Palettes[mode] = palette
				got, err := f.Edit(changes)
				if err != nil {
					refused++
					t.Errorf("%s %s %s: %v", name, mode, key, err)
					continue
				}
				edits++
				after := mustParse(t, got)
				if after.Mode != f.Mode || !slices.Equal(after.Modes, f.Modes) {
					t.Errorf("%s %s %s: mode %s %v\n%s", name, mode, key, after.Mode, after.Modes, got)
				}
				if c := resolvedKey(t, got, mode, key); !sameColor(c, "#123abc") {
					t.Errorf("%s %s %s = %s\n%s", name, mode, key, c, got)
				}
				for _, other := range f.Modes {
					var allowed []string
					if other == mode {
						allowed = []string{key}
					}
					before := f.Palettes[other]
					if other == mode {
						// A color the mode lacked may now have one to follow.
						allowed = append(allowed, unsetKeys(before)...)
					}
					if changed := unexpectedChanges(before, after.Palettes[other], allowed...); changed != nil {
						t.Errorf("%s: editing %s %s changed %s %v\n%s", name, mode, key, other, changed, got)
					}
				}
				if !sameToml(outsideColors(t, text), outsideColors(t, got)) {
					t.Errorf("%s %s %s changed more than colors\n%s", name, mode, key, got)
				}
			}
		}
	}
	t.Logf("%d edits, %d refused", edits, refused)
}

func resolvedKey(t testing.TB, text, mode, key string) string {
	t.Helper()
	doc, err := parseTomlDoc(text)
	if err != nil {
		t.Fatal(err)
	}
	return analyzeTheme(doc).resolved[mode].colors[key]
}

// TestThemeFileLookEdits sets, changes and clears every look setting in every
// layer of every layout.
func TestThemeFileLookEdits(t *testing.T) {
	values := map[lookKind]any{lookWhole: float64(7), lookGaps: []any{4.0, 3.0, 2.0, 1.0}, lookNumber: 0.5, lookBool: true, lookGradient: "foreground background 30deg"}
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		for _, mode := range lookLayers {
			if mode != "" && !slices.Contains(f.Modes, mode) {
				continue
			}
			for _, spec := range lookSpecs {
				have, has := f.Look.layer(mode)[spec.key]
				changes := ThemeEdits{Look: copyLook(f.Look)}
				changes.Look.layer(mode)[spec.key] = LookValue{Value: values[spec.kind], State: LookOK}
				got, err := f.Edit(changes)
				if has && have.State == LookLocked {
					if err == nil {
						t.Errorf("%s %s %s: a locked value was written", name, mode, spec.key)
					}
					continue
				}
				if err != nil {
					t.Errorf("%s %q set %s: %v", name, mode, spec.key, err)
					continue
				}
				after := mustParse(t, got)
				want, _ := CheckLookValue(spec.key, values[spec.kind], "")
				if spec.kind == lookGradient {
					want = values[spec.kind]
				}
				if entry := after.Look.layer(mode)[spec.key]; !reflect.DeepEqual(entry.Value, want) || entry.State != LookOK {
					t.Errorf("%s %q %s = %#v\n%s", name, mode, spec.key, entry, got)
				}
				delete(after.Look.layer(mode), spec.key)
				rest := copyLook(f.Look)
				delete(rest.layer(mode), spec.key)
				// Terminal opacity and the like must not disturb the others.
				if !reflect.DeepEqual(copyLook(after.Look), rest) {
					t.Errorf("%s %q %s changed other look settings: %#v\n%s", name, mode, spec.key, after.Look, got)
				}
				for _, m := range f.Modes {
					if !reflect.DeepEqual(after.Palettes[m], f.Palettes[m]) {
						t.Errorf("%s %q %s changed the %s palette", name, mode, spec.key, m)
					}
				}

				again := mustParse(t, got)
				clear := ThemeEdits{Look: copyLook(again.Look)}
				delete(clear.Look.layer(mode), spec.key)
				cleared, err := again.Edit(clear)
				if err != nil {
					t.Errorf("%s %q clear %s: %v\n%s", name, mode, spec.key, err, got)
					continue
				}
				if _, still := mustParse(t, cleared).Look.layer(mode)[spec.key]; still {
					t.Errorf("%s %q %s still set\n%s", name, mode, spec.key, cleared)
				}
				// A value that was added and cleared leaves no trace. A file
				// without a final newline gains one.
				if !has && cleared != text && name != "no-final-newline" && name != "inline-tables" {
					t.Errorf("%s %q set and clear %s:\n%q\n%q", name, mode, spec.key, text, cleared)
				}
			}
		}
	}
}

func TestThemeFileExactEdits(t *testing.T) {
	base := "# mine\n[theme]\nmode = \"dark\" # keep\n\n[colors]\nbackground = '#000000'   # deep\nforeground = \"#ffffff\"\n\n[hyprland]\n  gaps_in = 4 # snug\n\n# about the bar\n[bar]\nposition = \"top\"\n"
	look := func(f *ThemeFile, set map[string]any, clear ...string) ThemeEdits {
		l := copyLook(f.Look)
		for k, v := range set {
			l.Both[k] = LookValue{Value: v, State: LookOK}
		}
		for _, k := range clear {
			delete(l.Both, k)
		}
		return ThemeEdits{Look: l}
	}
	background := func(f *ThemeFile, color string) ThemeEdits {
		p := copyPalette(f.Palettes["dark"])
		p.Colors[0] = color
		return ThemeEdits{Palettes: map[string]ThemePalette{"dark": p}}
	}
	replace := func(old, new string) string { return strings.Replace(base, old, new, 1) }

	f := mustParse(t, base)
	for _, c := range []struct {
		name    string
		changes ThemeEdits
		want    string
	}{
		// The shades of the old background are what the editor still shows, so
		// they are pinned.
		{"change a value in place", look(f, map[string]any{LookGapsIn: 6}), replace("gaps_in = 4", "gaps_in = 6")},
		{"add beside its siblings", look(f, map[string]any{LookRounding: 8}), replace("# snug\n", "# snug\n  rounding = 8\n")},
		{"add a table at the end", look(f, map[string]any{LookBlurSize: 3}), base + "\n[hyprland.blur]\nsize = 3\n"},
		{"clear a key and keep the commented table", look(f, nil, LookGapsIn), replace("[hyprland]\n  gaps_in = 4 # snug\n\n", "[hyprland]\n\n")},
		{"add the browser color", ThemeEdits{BrowserColor: "#101010"}, base + "\n[browser]\ncolor = \"#101010\"\n"},
	} {
		want := c.want
		if c.name == "clear a key and keep the commented table" {
			// "# about the bar" sits in [hyprland]'s body, so the header stays.
			want = replace("  gaps_in = 4 # snug\n", "")
		}
		if got := mustEdit(t, f, c.changes); got != want {
			t.Errorf("%s:\n%q\nwant\n%q", c.name, got, want)
		}
	}

	got := mustEdit(t, f, background(f, "#010101"))
	if !strings.HasPrefix(got, "# mine\n[theme]\nmode = \"dark\" # keep\n\n[colors]\nbackground = '#010101'   # deep\n") {
		t.Errorf("quotes and comment lost:\n%s", got)
	}

	// Following the fallbacks instead of pinning changes one line only.
	only := ThemeEdits{Palettes: map[string]ThemePalette{"dark": {Colors: [16]string{0: "#010101"}}}}
	if got := mustEdit(t, f, only); got != replace("'#000000'", "'#010101'") {
		t.Errorf("one changed line:\n%q", got)
	}

	crlf := mustParse(t, strings.ReplaceAll(base, "\n", "\r\n"))
	got = mustEdit(t, crlf, look(crlf, map[string]any{LookBlurSize: 3, LookRounding: 2}))
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Errorf("mixed line endings: %q", got)
	}

	inline := mustParse(t, "colors = { background = \"#000000\", foreground = \"#ffffff\" }\nhyprland = { blur = { size = 4 } }\n")
	got = mustEdit(t, inline, look(inline, map[string]any{LookBlurEnabled: true, LookGapsIn: 2}))
	want := "colors = { background = \"#000000\", foreground = \"#ffffff\" }\nhyprland = { blur = { size = 4, enabled = true }, gaps_in = 2 }\n"
	if got != want {
		t.Errorf("inline:\n%q\nwant\n%q", got, want)
	}

	dotted := mustParse(t, "colors.background = \"#000000\"\ncolors.foreground = \"#ffffff\"\nhyprland.blur.size = 4\n")
	got = mustEdit(t, dotted, look(dotted, map[string]any{LookBlurEnabled: false}))
	if want := dotted.Text + "hyprland.blur.enabled = false\n"; got != want {
		t.Errorf("dotted:\n%q\nwant\n%q", got, want)
	}

	// A change of a per-mode value leaves the shared one.
	perMode := mustParse(t, themeFixtures(t)["look-per-mode"])
	l := copyLook(perMode.Look)
	l.Light[LookGapsIn] = LookValue{Value: 1, State: LookOK}
	if got := mustEdit(t, perMode, ThemeEdits{Look: l}); got != strings.Replace(perMode.Text, "gaps_in = 9", "gaps_in = 1", 1) {
		t.Errorf("per mode:\n%s", got)
	}
}

func TestThemeFileRefuses(t *testing.T) {
	text := "[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\nhyprland_active_border = \"rgb(ffffff)\"\n\n[hyprland]\ngaps_out = [\n  1, # top\n  2, 3, 4,\n]\n"
	two := themeFixtures(t)["mode-tables"]
	for _, c := range []struct {
		name, text string
		changes    func(f *ThemeFile) ThemeEdits
		section    string
		key        string
	}{
		{"a value out of range", text, lookSet(LookGapsIn, 201), "hyprland", "gaps_in"},
		{"a fraction for a whole number", text, lookSet(LookRounding, 8.5), "hyprland", "rounding"},
		{"a border naming no color", text, lookSet(LookActiveBorder, "nothing"), "hyprland", "active_border"},
		{"a value with a comment inside it", text, lookSet(LookGapsOut, 3), "hyprland", "gaps_out"},
		{"a color that is none", text, func(f *ThemeFile) ThemeEdits {
			p := copyPalette(f.Palettes["dark"])
			p.Colors[1] = "red"
			return ThemeEdits{Palettes: map[string]ThemePalette{"dark": p}}
		}, "dark.colors", "red"},
		{"muted two ways", text, func(f *ThemeFile) ThemeEdits {
			p := copyPalette(f.Palettes["dark"])
			p.Colors[8], p.Extended["muted"] = "#111111", "#222222"
			return ThemeEdits{Palettes: map[string]ThemePalette{"dark": p}}
		}, "dark.colors", "muted"},
		{"the mode of a two-palette theme", two, func(*ThemeFile) ThemeEdits { return ThemeEdits{Mode: "dark"} }, "theme", "mode"},
		{"both modes have tables", "[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n[light.terminal]\nopacity = 1\n[dark.terminal]\nopacity = 1\n",
			func(*ThemeFile) ThemeEdits { return ThemeEdits{Mode: "light"} }, "", "light"},
		{"colors that are no table", "light = 1\n[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n",
			func(f *ThemeFile) ThemeEdits {
				return ThemeEdits{Palettes: map[string]ThemePalette{"light": f.Palettes["dark"]}}
			}, "light.colors", "background"},
		{"a browser color a mode overrides", two + "\n[light.browser]\ncolor = \"#111111\"\n",
			func(*ThemeFile) ThemeEdits { return ThemeEdits{BrowserColor: "#222222"} }, "light.browser", "color"},
		{"a preset that does not fit", text, func(*ThemeFile) ThemeEdits {
			source := "return {}"
			return ThemeEdits{Neovim: &source}
		}, "neovim", ""},
	} {
		f := mustParse(t, c.text)
		got, err := f.Edit(c.changes(f))
		var fileErr *ThemeFileError
		if got != "" || !errors.As(err, &fileErr) || fileErr.Code != ErrUnsafeEdit {
			t.Errorf("%s: got %v %q", c.name, err, got)
			continue
		}
		if fileErr.Section != c.section || fileErr.Key != c.key {
			t.Errorf("%s: names %q %q, want %q %q", c.name, fileErr.Section, fileErr.Key, c.section, c.key)
		}
	}
}

func lookSet(key string, value any) func(*ThemeFile) ThemeEdits {
	return func(f *ThemeFile) ThemeEdits {
		l := copyLook(f.Look)
		l.Both[key] = LookValue{Value: value, State: LookOK}
		return ThemeEdits{Look: l}
	}
}

func TestThemeFileAddPalette(t *testing.T) {
	converted := PaletteFromColorsToml("background = \"#fafafa\"\nforeground = \"#202020\"\nred = \"#c00000\"\ngreen = \"#00a000\"\nyellow = \"#a0a000\"\nblue = \"#0000c0\"\nmagenta = \"#a000a0\"\ncyan = \"#00a0a0\"\naccent = \"#0000c0\"\n")
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		if len(f.Modes) != 1 {
			continue
		}
		have, add := f.Modes[0], otherMode(f.Modes[0])
		got, err := f.Edit(ThemeEdits{Palettes: map[string]ThemePalette{add: converted}})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		after := mustParse(t, got)
		if len(after.Modes) != 2 || after.Mode != have {
			t.Errorf("%s: mode %s of %v\n%s", name, after.Mode, after.Modes, got)
			continue
		}
		if changed := unexpectedChanges(f.Palettes[have], after.Palettes[have]); changed != nil {
			t.Errorf("%s: the %s palette changed %v\n%s", name, have, changed, got)
		}
		// Native colors of the shared palette come along.
		natives := slices.Collect(mapKeys(after.Palettes[add].Native))
		if changed := unexpectedChanges(converted, after.Palettes[add], natives...); changed != nil {
			t.Errorf("%s: the added palette differs %v\n%s", name, changed, got)
		}
	}
}

func mapKeys(m map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func TestThemeFileChangeMode(t *testing.T) {
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		if len(f.Modes) != 1 {
			continue
		}
		old, mode := f.Modes[0], otherMode(f.Modes[0])
		got, err := f.Edit(ThemeEdits{Mode: mode, Look: copyLook(f.Look)})
		if name == "untrusted" {
			// It has settings for both modes, so neither can take the other's place.
			if err == nil {
				t.Errorf("%s: renamed onto a mode that has settings", name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		after := mustParse(t, got)
		if after.Mode != mode || !slices.Equal(after.Modes, []string{mode}) {
			t.Errorf("%s: mode %s of %v\n%s", name, after.Mode, after.Modes, got)
			continue
		}
		if changed := unexpectedChanges(f.Palettes[old], after.Palettes[mode]); changed != nil {
			t.Errorf("%s: %v\n%s", name, changed, got)
		}
	}
	f := mustParse(t, "[theme]\nmode = \"dark\"\n[dark.colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n['dark'.terminal]\nopacity = 0.5\n")
	want := "[theme]\nmode = \"light\"\n[light.colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n[light.terminal]\nopacity = 0.5\n"
	if got := mustEdit(t, f, ThemeEdits{Mode: "light"}); got != want {
		t.Errorf("rename:\n%q", got)
	}
}

func TestThemeFileSanitize(t *testing.T) {
	text := themeFixtures(t)["untrusted"]
	clean, removed, err := Sanitize(text)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"dark.vscode", "light.neovim", "neovim"}; !slices.Equal(removed, want) {
		t.Errorf("removed %v", removed)
	}
	if strings.Contains(clean, "plugin") || strings.Contains(clean, "vscode") || !strings.HasSuffix(clean, "[terminal]\nopacity = 0.5\n") {
		t.Errorf("clean:\n%s", clean)
	}
	for _, other := range []string{
		"neovim.plugin = \"a/b\"\n\"neovim\".colorscheme = \"c\"\n",
		"neovim = { plugin = \"a/b\" }\nlight = { vscode = { theme = \"t\" }, terminal = { opacity = 1 } }\n",
		"[[neovim]]\nplugin = \"a/b\"\n[neovim.options]\nx = 1\n[vscode]\n",
		"[light]\nneovim.plugin = \"a/b\"\n",
	} {
		clean, removed, err := Sanitize(other)
		if err != nil || len(removed) == 0 || strings.Contains(clean, "a/b") || strings.Contains(clean, "theme =") {
			t.Errorf("%q: %v %v %q", other, removed, err, clean)
		}
	}
	plain := themeFixtures(t)["mode-tables"]
	if clean, removed, err := Sanitize(plain); err != nil || removed != nil || clean != plain {
		t.Errorf("a theme without plugins changed: %v %v", removed, err)
	}
	if _, _, err := Sanitize("[neovim\n"); err == nil {
		t.Error("a damaged file was cleaned")
	}
}

func TestIsThemeFile(t *testing.T) {
	for text, want := range map[string]bool{
		"[colors]\nbackground = \"#000000\"\n":                 true,
		"[light.colors]\nbackground = \"#000000\"\n":           true,
		"colors.background = \"#000000\"\n":                    true,
		"[colors]\nbackground = \"#000000\"\nbroken\n":         true,
		"background = \"#000000\"\nforeground = \"#ffffff\"\n": false,
		"[colors.primary]\nbackground = \"#000000\"\n":         false,
		"background \"#000000\n":                               false,
		"":                                                     false,
	} {
		if IsThemeFile(text) != want {
			t.Errorf("IsThemeFile(%q) = %v", text, !want)
		}
	}
}

// renderedColors fills Aether's colors.toml template.
func renderedColors(t testing.TB, mode, background, foreground string) string {
	t.Helper()
	data, err := os.ReadFile("../../templates/colors.v4.toml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.NewReplacer("{mode}", mode, "{background}", background, "{foreground}", foreground).Replace(string(data))
	for i := 0; strings.Contains(text, "{"); i++ {
		start := strings.IndexByte(text, '{')
		key := text[start : strings.IndexByte(text[start:], '}')+start+1]
		text = strings.ReplaceAll(text, key, []string{"#7aa2f7", "#F7768E", "#9ece6a", "#e0af68"}[i%4])
	}
	return text
}

func presetSources(t testing.TB) map[string]string {
	t.Helper()
	data, err := os.ReadFile("../../frontend/src/lib/constants/neovim-presets.ts")
	if err != nil {
		t.Fatal(err)
	}
	presets := map[string]string{}
	for _, block := range strings.Split(string(data), "name: '")[1:] {
		name, rest, _ := strings.Cut(block, "'")
		_, rest, _ = strings.Cut(rest, "config: `")
		source, _, found := strings.Cut(rest, "`")
		if found {
			presets[name] = strings.ReplaceAll(source, `\t`, "\t")
		}
	}
	return presets
}

func TestNeovimPresetFits(t *testing.T) {
	presets := presetSources(t)
	var fit []string
	for name, source := range presets {
		if NeovimPresetFits(source) {
			fit = append(fit, name)
		}
	}
	slices.Sort(fit)
	want := []string{"Cyberdream", "Everforest", "Gruvbox", "Kanagawa", "Material", "Monokai Pro", "One Dark", "One Light",
		"Osaka Jade (Bamboo)", "Ristretto", "Solarized Dark", "Solarized Light", "Tokyo Night", "Tokyo Night Day"}
	if len(presets) != 41 || !slices.Equal(fit, want) {
		t.Errorf("%d presets, fitting %v", len(presets), fit)
	}
	tokyo := presets["Tokyo Night"]
	for _, source := range []string{
		"", "return {}", tokyo + "\nos.execute()", "-- x\n" + tokyo,
		strings.Replace(tokyo, "1000", "900", 1),
		strings.Replace(tokyo, `"night"`, `vim.o.background`, 1),
		strings.Replace(tokyo, `style = "night",`, `"a", style = "night",`, 1),
		strings.Replace(tokyo, `priority = 1000,`, `priority = 1000, lazy = false,`, 1),
		strings.Replace(tokyo, `"night"`, `"a\"b"`, 1),
	} {
		if NeovimPresetFits(source) {
			t.Errorf("fits: %q", source)
		}
	}
}

func TestThemeFileNeovim(t *testing.T) {
	presets := presetSources(t)
	gruvbox, none := presets["Gruvbox"], ""
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		got, err := f.Edit(ThemeEdits{Neovim: &gruvbox})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		added := mustParse(t, got)
		if again := mustEdit(t, added, ThemeEdits{Neovim: &gruvbox}); again != got {
			t.Errorf("%s: the same preset twice changed the file", name)
		}
		removed := mustEdit(t, added, ThemeEdits{Neovim: &none})
		if strings.Contains(removed, "neovim]") || strings.Contains(removed, "gruvbox") {
			t.Errorf("%s: not removed\n%s", name, removed)
		}
	}
	f := mustParse(t, themeFixtures(t)["full"])
	got := mustEdit(t, f, ThemeEdits{Neovim: &gruvbox})
	want := strings.NewReplacer(`"folke/tokyonight.nvim"`, `"ellisonleao/gruvbox.nvim"`, `colorscheme = "tokyonight"`, `colorscheme = "gruvbox"`,
		"\n[neovim.options]\nstyle = \"night\"\n", "").Replace(f.Text)
	want = strings.Replace(want, "colorscheme = \"gruvbox\"\n", "colorscheme = \"gruvbox\"\noptions = { contrast = \"hard\" }\n", 1)
	if got != want {
		t.Errorf("replace:\n%s", got)
	}
}

func TestThemeTomlHolds(t *testing.T) {
	rendered := renderedColors(t, "dark", "#101010", "#e0e0e0")
	for text, want := range map[string]bool{
		rendered: true,
		rendered + "hyprland_active_border = \"rgb(ffffff) 45deg\"\n": true,
		rendered + "splash_background = \"#00000080\"\n":              false,
		rendered + "gradient = \"rgb(ffffff) 45deg\"\n":               false,
		rendered + "light_mode = \"true\"\n":                          false,
		rendered + "_private = \"#000000\"\n":                         false,
		"accent = \"#000000\"\n":                                      false,
	} {
		if got := ThemeTomlHolds(text); got != want {
			t.Errorf("ThemeTomlHolds = %v for %q", got, text[max(0, len(text)-60):])
		}
	}
}

func newThemeInput(t testing.TB, two bool) NewTheme {
	theme := NewTheme{
		Mode:   "dark",
		Colors: map[string]string{"dark": renderedColors(t, "dark", "#101010", "#e0e0e0")},
		Look: &LookSettings{Both: map[string]LookValue{
			LookGapsIn: {Value: 3.0, State: LookOK}, LookGapsOut: {Value: []any{1.0, 2.0, 3.0, 4.0}, State: LookOK},
			LookActiveBorder: {Value: "accent red 45deg", State: LookOK}, LookBlurEnabled: {Value: false, State: LookOK},
			LookShadowRange: {Value: 9, State: LookOK}, LookTermOpacity: {Value: 1.0, State: LookOK},
			LookRounding: {Raw: "-1", State: LookRejected},
		}},
		BrowserColor: "#202020",
		Neovim:       presetSources(t)["Tokyo Night"],
	}
	if two {
		theme.Colors["light"] = renderedColors(t, "light", "#f0f0f0", "#202020")
		theme.Look.Light = map[string]LookValue{LookGapsIn: {Value: 8, State: LookOK}}
	}
	return theme
}

func TestNewThemeFile(t *testing.T) {
	for _, two := range []bool{false, true} {
		input := newThemeInput(t, two)
		text, err := NewThemeFile(input)
		if err != nil {
			t.Fatal(err)
		}
		f := mustParse(t, text)
		if f.Mode != "dark" || len(f.Modes) != len(input.Colors) {
			t.Fatalf("mode %s of %v", f.Mode, f.Modes)
		}
		for mode, colors := range input.Colors {
			if want := PaletteFromColorsToml(colors); !reflect.DeepEqual(f.Palettes[mode], want) {
				t.Errorf("%s: %#v\nwant %#v", mode, f.Palettes[mode], want)
			}
		}
		if f.Look.Both[LookGapsIn].Value != 3 || f.Look.Both[LookTermOpacity].Value != 1.0 || len(f.Look.Both) != 6 {
			t.Errorf("look %#v", f.Look.Both)
		}
		if two && f.Look.Light[LookGapsIn].Value != 8 {
			t.Errorf("light look %#v", f.Look.Light)
		}
		if again := mustEdit(t, f, currentState(f)); again != text {
			t.Errorf("not stable")
		}
	}
	for name, change := range map[string]func(*NewTheme){
		"no colors for the mode": func(n *NewTheme) { n.Mode = "light" },
		"no background":          func(n *NewTheme) { n.Colors["dark"] = "accent = \"#000000\"\n" },
		"out of range":           func(n *NewTheme) { n.Look.Both[LookGapsIn] = LookValue{Value: 999, State: LookOK} },
		"unknown look key":       func(n *NewTheme) { n.Look.Both["hyprland.x"] = LookValue{Value: 1, State: LookOK} },
		"a preset with config":   func(n *NewTheme) { n.Neovim = presetSources(t)["Nord"] },
	} {
		input := newThemeInput(t, false)
		change(&input)
		if text, err := NewThemeFile(input); err == nil || text != "" {
			t.Errorf("%s: accepted", name)
		}
	}
}

// FuzzThemeFileEdit holds any file the engine takes to two rules: no change
// keeps its bytes, and an edit that is made has the wanted color and leaves
// every other palette value alone.
func FuzzThemeFileEdit(f *testing.F) {
	for _, text := range themeFixtures(f) {
		f.Add(text, uint8(0), uint8(0))
		f.Add(text, uint8(21), uint8(1))
	}
	f.Fuzz(func(t *testing.T, text string, key, mode uint8) {
		file, err := ParseThemeFile(text, "")
		if err != nil {
			return
		}
		if got, err := file.Edit(currentState(file)); err == nil && got != text {
			t.Fatalf("no-op changed the file:\n%q\n%q", text, got)
		}
		name := paletteKeys[int(key)%len(paletteKeys)]
		target := file.Modes[int(mode)%len(file.Modes)]
		changes := currentState(file)
		palette := changes.Palettes[target]
		setColor(&palette, name, "#123abc")
		changes.Palettes[target] = palette
		got, err := file.Edit(changes)
		if err != nil {
			var fileErr *ThemeFileError
			if !errors.As(err, &fileErr) || got != "" {
				t.Fatalf("%v %q", err, got)
			}
			return
		}
		after := mustParse(t, got)
		if c := resolvedKey(t, got, target, name); !sameColor(c, "#123abc") {
			t.Fatalf("%s %s = %s\n%q\n%q", target, name, c, text, got)
		}
		for _, m := range file.Modes {
			var allowed []string
			if m == target {
				allowed = append(unsetKeys(file.Palettes[m]), name)
			}
			if changed := unexpectedChanges(file.Palettes[m], after.Palettes[m], allowed...); changed != nil {
				t.Fatalf("%v\n%q\n%q", changed, text, got)
			}
		}
		if !sameToml(outsideColors(t, text), outsideColors(t, got)) {
			t.Fatalf("more than colors changed:\n%q\n%q", text, got)
		}
	})
}

// A refusal names the line of the file the user has, not of the text with the
// edits made so far.
func TestRefusalNamesTheLineOfTheFile(t *testing.T) {
	const text = "[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n\n[hyprland]\nborder_size = 1\n\n[light.browser]\ncolor = \"#111111\"\n\n[dark.colors]\nbackground = \"#000000\"\n"
	f := mustParse(t, text)
	// The new look settings are written above the refused line.
	_, err := f.Edit(ThemeEdits{
		Look:         &LookSettings{Both: map[string]LookValue{LookBorderSize: {Value: 1, State: LookOK}, LookRounding: {Value: 4, State: LookOK}, LookGapsIn: {Value: 2, State: LookOK}}},
		BrowserColor: "#222222",
	})
	var refused *ThemeFileError
	if !errors.As(err, &refused) || refused.Line != 9 {
		t.Errorf("error = %v, want line 9", err)
	}
}

// Only tables that style something are named (C4): not [theme], which describes
// the theme, and not a value outside every table.
func TestKeptSectionsNameOnlyStyling(t *testing.T) {
	f := mustParse(t, "name = \"x\"\n[theme]\nname = \"Night\"\nauthor = \"a\"\n[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\n[light.theme]\nname = \"Day\"\n[mystery]\nkey = 1\n")
	if !slices.Equal(f.Kept, []string{"mystery"}) {
		t.Errorf("kept %v", f.Kept)
	}
}
