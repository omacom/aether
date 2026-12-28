package omarchy

// Holds the Go port to the real omarchy-theme-unpack. It runs only the tool's
// read-only forms (--json, --colors, --modes, --check), with a temporary HOME.
//
// The tool comes from AETHER_OMARCHY_PATH, an Omarchy checkout or install, else
// from PATH. It also needs python3 and omarchy-theme-core, which a checkout has
// to build first (see test/shell.d/theme-core.sh there):
//
//	(cd $AETHER_OMARCHY_PATH/cmd/omarchy-theme && go build -o /tmp/core/omarchy-theme-core .)
//	PATH=/tmp/core:$PATH AETHER_OMARCHY_PATH=... go test ./internal/omarchy -run Conformance -v

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type unpackTool struct {
	t    *testing.T
	path string
	home string
	env  []string
}

func needTomllib(t *testing.T) {
	t.Helper()
	if err := exec.Command("python3", "-I", "-c", "import tomllib").Run(); err != nil {
		t.Skip("python3 with tomllib (3.11 or later) is not installed")
	}
}

func newUnpackTool(t *testing.T) *unpackTool {
	t.Helper()
	root := os.Getenv("AETHER_OMARCHY_PATH")
	tool := filepath.Join(root, "bin", "omarchy-theme-unpack")
	if root == "" {
		found, err := exec.LookPath("omarchy-theme-unpack")
		if err != nil {
			t.Skip("omarchy-theme-unpack is not on PATH; set AETHER_OMARCHY_PATH")
		}
		tool = found
		if resolved, err := filepath.EvalSymlinks(found); err == nil {
			root = filepath.Dir(filepath.Dir(resolved))
		}
	}
	if _, err := os.Stat(tool); err != nil {
		t.Skipf("no omarchy-theme-unpack: %v", err)
	}
	needTomllib(t)
	path := filepath.Join(root, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
	if build := filepath.Join(root, "cmd", "omarchy-theme", "build"); os.Getenv("AETHER_OMARCHY_PATH") != "" {
		if _, err := os.Stat(filepath.Join(build, "omarchy-theme-core")); err == nil {
			path = build + string(os.PathListSeparator) + path
		}
	}
	home := t.TempDir()
	u := &unpackTool{t: t, path: tool, home: home, env: []string{
		"HOME=" + home, "OMARCHY_PATH=" + root, "PATH=" + path, "LANG=C.UTF-8", "PYTHONDONTWRITEBYTECODE=1",
	}}
	probe := exec.Command("bash", "-c", "command -v omarchy-theme-core")
	probe.Env = u.env
	if probe.Run() != nil {
		t.Skip("omarchy-theme-core is not built; see the comment in this file")
	}
	return u
}

func (u *unpackTool) run(args ...string) (stdout, stderr string, err error) {
	u.t.Helper()
	if len(args) == 0 || !slices.Contains([]string{"--json", "--colors", "--modes", "--check"}, args[0]) {
		u.t.Fatalf("not a read-only call: %v", args)
	}
	var out, errs strings.Builder
	cmd := exec.Command(u.path, args...)
	cmd.Env, cmd.Stdout, cmd.Stderr = u.env, &out, &errs
	err = cmd.Run()
	return out.String(), errs.String(), err
}

func (u *unpackTool) choose(mode string) {
	u.t.Helper()
	path := filepath.Join(u.home, ".local", "state", "omarchy", "theme-mode")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		u.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(mode+"\n"), 0o644); err != nil {
		u.t.Fatal(err)
	}
}

func (u *unpackTool) theme(text string) (dir, file string) {
	u.t.Helper()
	dir = u.t.TempDir()
	file = filepath.Join(dir, "theme.toml")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		u.t.Fatal(err)
	}
	return dir, file
}

type unpackModes struct {
	Mode  string `json:"mode"`
	Modes map[string]struct {
		Palette  map[string]string `json:"palette"`
		Settings map[string]any    `json:"settings"`
	} `json:"modes"`
}

func viaJSON(t *testing.T, value any) any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// same compares the tool's reading of text with the port's: the modes, the
// shown one, every palette key and the merged settings.
func (u *unpackTool) same(label, text, chosen string) {
	t := u.t
	t.Helper()
	u.choose(chosen)
	_, file := u.theme(text)
	f, err := ParseThemeFile(text, chosen)
	if err != nil {
		t.Errorf("%s: %v\n%s", label, err, text)
		return
	}
	out, stderr, err := u.run("--json", file)
	if err != nil {
		t.Errorf("%s: --json: %v %s\n%s", label, err, stderr, text)
		return
	}
	var got unpackModes
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	doc, err := parseTomlDoc(text)
	if err != nil {
		t.Fatal(err)
	}
	a := analyzeTheme(doc)
	modes := []string{}
	for mode := range got.Modes {
		modes = append(modes, mode)
	}
	slices.Sort(modes)
	want := slices.Sorted(slices.Values(f.Modes))
	if got.Mode != f.Mode || !slices.Equal(modes, want) {
		t.Errorf("%s: the tool shows %q of %v, the port %q of %v\n%s", label, got.Mode, modes, f.Mode, want, text)
		return
	}
	for _, mode := range f.Modes {
		if !reflect.DeepEqual(got.Modes[mode].Palette, a.resolved[mode].colors) {
			t.Errorf("%s %s palette:\ntool %v\nport %v\n%s", label, mode, got.Modes[mode].Palette, a.resolved[mode].colors, text)
		}
		if !reflect.DeepEqual(viaJSON(t, got.Modes[mode].Settings), viaJSON(t, a.layout.documents[mode])) {
			t.Errorf("%s %s settings:\ntool %v\nport %v", label, mode, got.Modes[mode].Settings, a.layout.documents[mode])
		}
	}

	out, _, err = u.run("--colors", file)
	if err != nil {
		t.Errorf("%s: --colors: %v", label, err)
	} else if _, raw := readColorsToml(out); !reflect.DeepEqual(raw, a.raw[f.Mode]) {
		t.Errorf("%s colors.toml:\ntool %v\nport %v", label, raw, a.raw[f.Mode])
	}
	out, _, err = u.run("--modes", file)
	if list := strings.Fields(out); err != nil || len(list) != len(f.Modes) || list[0] != f.Mode {
		t.Errorf("%s: --modes %v %v", label, list, err)
	}
}

func TestThemeFileConformance(t *testing.T) {
	u := newUnpackTool(t)
	compared := 0
	for name, text := range themeFixtures(t) {
		for _, chosen := range []string{"", "light", "dark"} {
			u.choose(chosen)
			dir, _ := u.theme(text)
			_, stderr, err := u.run("--check", dir)
			_, parseErr := ParseThemeFile(text, chosen)
			if (err == nil) != (parseErr == nil) {
				t.Errorf("%s chosen %q: the tool says %v %q, the port %v", name, chosen, err, stderr, parseErr)
				continue
			}
			if parseErr == nil {
				u.same(name, text, chosen)
				compared++
			}
		}
	}
	t.Logf("%d readings compared", compared)
}

// TestThemeFileConformanceEdits reads what the engine writes with the tool.
func TestThemeFileConformanceEdits(t *testing.T) {
	u := newUnpackTool(t)
	converted := PaletteFromColorsToml(renderedColors(t, "light", "#f0f0f0", "#202020"))
	gruvbox := presetSources(t)["Gruvbox"]
	compared := 0
	for name, text := range themeFixtures(t) {
		if slices.Contains(refusedFixtures, name) {
			continue
		}
		f := mustParse(t, text)
		edits := map[string]ThemeEdits{}
		colors := currentState(f)
		for mode, p := range colors.Palettes {
			setColor(&p, "background", "#0f0e0d")
			setColor(&p, "yellow", "#c0b0a0")
			colors.Palettes[mode] = p
		}
		edits["colors"] = colors
		look := copyLook(f.Look)
		look.Both[LookGapsIn] = LookValue{Value: 3, State: LookOK}
		look.Both[LookTermOpacity] = LookValue{Value: 0.5, State: LookOK}
		if _, locked := f.Look.Both[LookBlurSize]; !locked || f.Look.Both[LookBlurSize].State != LookLocked {
			look.Both[LookBlurSize] = LookValue{Value: 3, State: LookOK}
		}
		edits["picks"] = ThemeEdits{Look: look, BrowserColor: "#112233", Neovim: &gruvbox}
		if len(f.Modes) == 1 {
			edits["add"] = ThemeEdits{Palettes: map[string]ThemePalette{otherMode(f.Modes[0]): converted}}
			if name != "untrusted" {
				edits["mode"] = ThemeEdits{Mode: otherMode(f.Modes[0])}
			}
		}
		for label, changes := range edits {
			got, err := f.Edit(changes)
			if err != nil {
				// A browser color cannot replace what a mode says for itself.
				if label != "picks" || name != "look-per-mode" {
					t.Errorf("%s %s: %v", name, label, err)
				}
				continue
			}
			for _, chosen := range []string{"", "light", "dark"} {
				u.same(name+" "+label, got, chosen)
				compared++
			}
		}
		if clean, removed, err := Sanitize(text); err != nil {
			t.Errorf("%s: %v", name, err)
		} else if removed != nil {
			u.same(name+" sanitized", clean, "")
			compared++
		}
	}
	t.Logf("%d readings compared", compared)
}

func TestThemeFileConformanceNew(t *testing.T) {
	u := newUnpackTool(t)
	check := func(label string, input NewTheme) {
		text, err := NewThemeFile(input)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		u.choose("")
		dir, _ := u.theme(text)
		for mode := range input.Colors {
			if _, stderr, err := u.run("--check", dir, mode); err != nil || stderr != "" {
				t.Errorf("%s %s: %v %q\n%s", label, mode, err, stderr, text)
			}
			u.same(label, text, mode)
		}
	}
	check("one palette", newThemeInput(t, false))
	check("two palettes", newThemeInput(t, true))
	fitting := 0
	for name, source := range presetSources(t) {
		if !NeovimPresetFits(source) {
			continue
		}
		fitting++
		input := newThemeInput(t, false)
		input.Neovim = source
		check(name, input)
	}
	t.Logf("%d presets", fitting)
}

// TestThemeFileConformanceLook gives the tool every look value at its limits
// and past them: the port calls a value rejected exactly when the tool does.
func TestThemeFileConformanceLook(t *testing.T) {
	u := newUnpackTool(t)
	literals := map[lookKind][]string{
		lookBool:     {"true", "false", "1", "0", `"true"`, "1.0"},
		lookNumber:   {"0", "1", "0.0", "1.0", "0.5", "-0.0", "1.0001", "-0.1", "2", "nan", "inf", "true", `"0.5"`},
		lookGradient: {`"red"`, `"#ff0000"`, `"#ff000080 rgb(00ff00) rgba(0000ff80) 45deg"`, `"accent -90.5deg"`, `"45deg red"`, `"45deg"`, `""`, `"red 1deg 2deg"`, `"red red red red red red red red red red"`, `"red red red red red red red red red red red"`, `"nothing"`, `"mode"`, `"color4"`, `"bg"`, `"rgb(ff0000) 1000deg"`, `"#fff"`, `"rgb( ff0000 )"`, `"red\taccent"`, `"red\u00a0accent"`, "7", `["red"]`, "true"},
	}
	compared := 0
	for _, spec := range lookSpecs {
		values := literals[spec.kind]
		if spec.kind == lookWhole || spec.kind == lookGaps {
			max := strconv.Itoa(spec.max)
			past := strconv.Itoa(spec.max + 1)
			values = []string{"0", max, past, "-1", "+1", "0x2", "1.0", "true", `"1"`, "[1]", "99999999999"}
			if spec.kind == lookGaps {
				values = append(values, "[0, 0, 0, 0]", "[200, 200, 200, 200]", "[201, 0, 0, 0]", "[0, 0, 0]", "[0, 0, 0, 0, 0]", "[0, 1.0, 0, 0]", "[-1, 0, 0, 0]", "{ top = 1 }")
			}
		}
		table, key := spec.key[:strings.LastIndexByte(spec.key, '.')], spec.key[strings.LastIndexByte(spec.key, '.')+1:]
		for _, literal := range values {
			text := "[colors]\nbackground = \"#000000\"\nforeground = \"#ffffff\"\nred = \"#ff0000\"\naccent = \"#00ff00\"\n\n[" + table + "]\n" + key + " = " + literal + "\n"
			f, err := ParseThemeFile(text, "")
			if err != nil {
				t.Errorf("%s = %s: %v", spec.key, literal, err)
				continue
			}
			dir, _ := u.theme(text)
			_, stderr, err := u.run("--check", dir)
			if err != nil {
				t.Errorf("%s = %s: %v %s", spec.key, literal, err, stderr)
				continue
			}
			compared++
			toolRejects := strings.Contains(stderr, key+" ")
			if entry := f.Look.Both[spec.key]; (entry.State == LookRejected) != toolRejects {
				t.Errorf("%s = %s: port %q, tool %q", spec.key, literal, entry.State, stderr)
			}
		}
	}
	t.Logf("%d values compared", compared)
}

// TestThemeFileConformanceSyntax breaks the fixtures at random: the port takes
// a file as TOML exactly when Python does.
func TestThemeFileConformanceSyntax(t *testing.T) {
	needTomllib(t)
	pieces := []string{"\n", "\r", "\r\n", " ", "\t", "\"", "'", "\"\"\"", "'''", "\\", "\\e", "\\x41", "\\u00e9", "\\ud800", "#", "=", ".", ",", "[", "]", "[[", "]]", "{", "}",
		"a", "1", "_", "-", "+", ":", "07:32", "07:32:00", "1979-05-27", "1979-05-27T07:32Z", "1979-05-27 07:32:00", "0x", "0o7", "inf", "nan", "01", "1_", "1.", ".1", "1e+", "é", "\x00", "\x01", "\x0b", "\x0c", "\x7f", "\ufeff", "\u2028", "{a=1,}", "{\n}", "[1,]", "true", "[colors]", "a.b=1\n"}
	random := rand.New(rand.NewPCG(1, 2))
	bases := []string{"", "a = 1\n", "x = { y = 1 }\n", "[t]\nk = [\n 1,\n]\n", "a.b = 1\n[a.c]\n", "# c\nk = 'v' # c\n"}
	fixtures := themeFixtures(t)
	for _, name := range slices.Sorted(mapKeys(fixtures)) {
		bases = append(bases, fixtures[name])
	}
	var documents []string
	for range 40000 {
		text := bases[random.IntN(len(bases))]
		for range 1 + random.IntN(3) {
			at := random.IntN(len(text) + 1)
			end := min(len(text), at+[]int{0, 0, 0, 1, 1, 4}[random.IntN(6)])
			text = text[:at] + pieces[random.IntN(len(pieces))] + text[end:]
		}
		if strings.ToValidUTF8(text, "") == text {
			documents = append(documents, text)
		}
	}
	input, err := json.Marshal(documents)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-I", "-c", `
import io, json, sys, tomllib
def ok(text):
    try:
        tomllib.load(io.BytesIO(text.encode()))
        return True
    except (ValueError, RecursionError):
        return False
print(json.dumps([ok(text) for text in json.load(sys.stdin)]))
`)
	cmd.Stdin = strings.NewReader(string(input))
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var python []bool
	if err := json.Unmarshal(out, &python); err != nil {
		t.Fatal(err)
	}
	lenient, strict := 0, 0
	for i, text := range documents {
		_, err := parseTomlDoc(text)
		switch {
		case err == nil && !python[i]:
			if lenient++; lenient <= 12 {
				t.Errorf("the port takes what Python refuses: %q", text)
			}
		case err != nil && python[i]:
			// Refusing more is safe, but worth knowing.
			if strict++; strict <= 8 {
				t.Logf("the port refuses what Python takes: %q", text)
			}
		}
	}
	t.Logf("%d documents: %d taken against Python, %d refused against it", len(documents), lenient, strict)
}

// TestThemeFileConformanceRandom compares the fallbacks, and the files the
// engine writes, on random layouts.
func TestThemeFileConformanceRandom(t *testing.T) {
	u := newUnpackTool(t)
	r := rand.New(rand.NewPCG(5, 6))
	compared := 0
	for compared < 200 && !t.Failed() {
		text := randomTheme(r)
		f, err := ParseThemeFile(text, "")
		if err != nil {
			continue
		}
		u.same("random", text, "")
		_, changes, _ := randomEdit(r, f)
		if got, err := f.Edit(changes); err == nil {
			u.same("random edit", got, "")
			compared++
		}
		compared++
	}
	t.Logf("%d readings compared", compared)
}
