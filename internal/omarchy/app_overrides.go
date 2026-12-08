package omarchy

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"aether/internal/color"
	"aether/internal/platform"
)

// OverridesFile lists the app files in a theme folder that Aether rendered.
// Any other app file there was written by hand and is never touched.
const OverridesFile = "aether-overrides.json"

// OverrideApp is an app whose themed file a theme folder can ship in place of
// the one Omarchy renders from colors.toml.
type OverrideApp struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	File  string   `json:"file"`
	Keys  []string `json:"keys"`
}

var overrideAppLabels = map[string]string{
	"alacritty": "Alacritty",
	"btop":      "Btop",
	"chromium":  "Chromium",
	"foot":      "Foot",
	"ghostty":   "Ghostty",
	"kitty":     "Kitty",
	"neovim":    "Neovim",
	"vscode":    "VS Code",
}

var overrideAppFiles = map[string]string{
	"alacritty": "alacritty.toml",
	"btop":      "btop.theme",
	"chromium":  "chromium.theme",
	"foot":      "foot.ini",
	"ghostty":   "ghostty.conf",
	"kitty":     "kitty.conf",
	"neovim":    "neovim.lua",
	"vscode":    "vscode-theme.json",
}

// templateKeyAliases maps the names Omarchy templates use to the colors.toml
// key an override is stored under.
var templateKeyAliases = map[string]string{
	"bg":                   "background",
	"fg":                   "foreground",
	"dark_bg":              "dark_background",
	"darker_bg":            "darker_background",
	"lighter_bg":           "lighter_background",
	"dark_fg":              "dark_foreground",
	"light_fg":             "light_foreground",
	"bright_fg":            "bright_foreground",
	"purple":               "magenta",
	"bright_purple":        "bright_magenta",
	"selection_background": "selection",
}

var tokenRe = regexp.MustCompile(`\{\{\s*([^}]*?)\s*\}\}`)

func templateDirs() []string {
	dirs := []string{}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".config", "omarchy", "themed"))
	}
	if root := os.Getenv("OMARCHY_PATH"); root != "" {
		dirs = append(dirs, filepath.Join(root, "default", "themed"))
	}
	dirs = append(dirs, "/usr/share/omarchy/default/themed")
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "omarchy", "default", "themed"))
	}
	return dirs
}

// readAppTemplate returns the template Omarchy would render for an app file.
// A user template wins over the built-in one, as in omarchy-theme-set-templates.
func readAppTemplate(file string) (string, error) {
	for _, dir := range templateDirs() {
		data, err := os.ReadFile(filepath.Join(dir, file+".tpl"))
		if err == nil {
			return string(data), nil
		}
	}
	return "", fmt.Errorf("no Omarchy template for %s", file)
}

func canonicalTemplateKey(name string) string {
	if v, ok := templateKeyAliases[name]; ok {
		return v
	}
	return name
}

// templateKeys lists the colors.toml keys a template reads.
func templateKeys(content string) []string {
	editable := make(map[string]bool, len(color.AllCanonicalKeys))
	for _, k := range color.AllCanonicalKeys {
		editable[k] = true
	}
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSuffix(strings.TrimSuffix(name, "_strip"), "_rgb")
		if k := canonicalTemplateKey(name); editable[k] {
			seen[k] = true
		}
	}
	for _, m := range tokenRe.FindAllStringSubmatch(content, -1) {
		fields := strings.Fields(m[1])
		if len(fields) == 0 {
			continue
		}
		if strings.HasPrefix(fields[0], "mix") && len(fields) >= 3 {
			add(fields[1])
			add(fields[2])
			continue
		}
		add(fields[0])
	}
	out := make([]string, 0, len(seen))
	for _, k := range color.AllCanonicalKeys {
		if seen[k] {
			out = append(out, k)
		}
	}
	return out
}

// ListOverrideApps returns the apps that can take per-theme color overrides,
// with the colors.toml keys each one's template reads.
func ListOverrideApps() []OverrideApp {
	ids := make([]string, 0, len(overrideAppFiles))
	for id := range overrideAppFiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]OverrideApp, 0, len(ids))
	for _, id := range ids {
		file := overrideAppFiles[id]
		content, err := readAppTemplate(file)
		if err != nil {
			continue
		}
		out = append(out, OverrideApp{ID: id, Label: overrideAppLabels[id], File: file, Keys: templateKeys(content)})
	}
	return out
}

type overridesDoc struct {
	Version int                          `json:"version"`
	Apps    map[string]map[string]string `json:"apps"`
}

// LoadAppOverrides reads the overrides Aether saved in a theme folder.
func LoadAppOverrides(themeDir string) map[string]map[string]string {
	out := map[string]map[string]string{}
	data, err := os.ReadFile(filepath.Join(themeDir, OverridesFile))
	if err != nil {
		return out
	}
	var doc overridesDoc
	if json.Unmarshal(data, &doc) != nil {
		return out
	}
	for app, keys := range doc.Apps {
		if _, ok := overrideAppFiles[app]; !ok {
			continue
		}
		clean := map[string]string{}
		for k, v := range keys {
			if v = strings.ToLower(strings.TrimSpace(v)); color.IsHexColor(v) {
				clean[k] = v
			}
		}
		out[app] = clean
	}
	return out
}

// HandWrittenApps lists override apps whose file the theme folder ships and
// Aether did not write.
func HandWrittenApps(themeDir string) []string {
	if themeDir == "" {
		return nil
	}
	managed := LoadAppOverrides(themeDir)
	var out []string
	for app, file := range overrideAppFiles {
		if _, ok := managed[app]; ok {
			continue
		}
		if _, err := os.Stat(filepath.Join(themeDir, file)); err == nil {
			out = append(out, app)
		}
	}
	sort.Strings(out)
	return out
}

// resolvedTable returns the value table Omarchy's renderer uses for a palette.
func resolvedTable(mode string, colors, native map[string]string) (map[string]string, error) {
	var buf bytes.Buffer
	if mode == "light" || mode == "dark" {
		fmt.Fprintf(&buf, "mode = %q\n", mode)
	}
	keys := make([]string, 0, len(colors)+len(native))
	for k := range colors {
		keys = append(keys, k)
	}
	for k := range native {
		if _, dup := colors[k]; !dup {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := colors[k]
		if !ok {
			v = native[k]
		}
		fmt.Fprintf(&buf, "%s = %q\n", k, v)
	}

	if path, err := exec.LookPath("omarchy-theme-color"); err == nil {
		tmp, err := os.CreateTemp("", "aether-colors-*.toml")
		if err != nil {
			return nil, err
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.Write(buf.Bytes()); err != nil {
			tmp.Close()
			return nil, err
		}
		tmp.Close()
		out, err := exec.Command(path, "--file", tmp.Name(), "--all").Output()
		if err == nil {
			table := map[string]string{}
			sc := bufio.NewScanner(bytes.NewReader(out))
			for sc.Scan() {
				if k, v, ok := strings.Cut(sc.Text(), "\t"); ok {
					table[k] = v
				}
			}
			if len(table) > 0 {
				return table, nil
			}
		}
	}

	table := map[string]string{}
	for k, v := range native {
		table[k] = v
	}
	for k, v := range colors {
		table[k] = v
	}
	for alias, canon := range templateKeyAliases {
		if v, ok := table[canon]; ok {
			table[alias] = v
		}
	}
	if mode != "" {
		table["mode"] = mode
		table["theme_type"] = mode
	}
	return table, nil
}

func mixHex(a, b, amountRaw string) (string, bool) {
	if !color.IsHexColor(a) || !color.IsHexColor(b) {
		return "", false
	}
	pct := strings.HasSuffix(amountRaw, "%")
	amount, err := strconv.ParseFloat(strings.TrimSuffix(amountRaw, "%"), 64)
	if err != nil {
		return "", false
	}
	if pct || amount > 1 {
		amount /= 100
	}
	amount = max(0, min(1, amount))
	ch := func(hex string, i int) float64 {
		n, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		return float64(n)
	}
	out := "#"
	for i := 0; i < 3; i++ {
		out += fmt.Sprintf("%02x", int(ch(a, i)*(1-amount)+ch(b, i)*amount+0.5))
	}
	return out, true
}

func rgbTriple(hex string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return fmt.Sprintf("%d,%d,%d", n>>16&0xff, n>>8&0xff, n&0xff)
}

// renderOmarchyTemplate substitutes Omarchy template tokens. A token it does
// not know is left as written, as Omarchy's renderer does.
func renderOmarchyTemplate(content string, table map[string]string) string {
	format := func(value, suffix string) string {
		switch suffix {
		case "_strip":
			return strings.TrimPrefix(value, "#")
		case "_rgb":
			if color.IsHexColor(value) {
				return rgbTriple(value)
			}
		}
		return value
	}
	return tokenRe.ReplaceAllStringFunc(content, func(tok string) string {
		fields := strings.Fields(tokenRe.FindStringSubmatch(tok)[1])
		if len(fields) == 0 {
			return tok
		}
		if len(fields) == 4 && (fields[0] == "mix" || fields[0] == "mix_strip" || fields[0] == "mix_rgb") {
			if v, ok := mixHex(table[fields[1]], table[fields[2]], fields[3]); ok {
				return format(v, strings.TrimPrefix(fields[0], "mix"))
			}
			return tok
		}
		if len(fields) != 1 {
			return tok
		}
		name := fields[0]
		if v, ok := table[name]; ok {
			return v
		}
		for _, suffix := range []string{"_strip", "_rgb"} {
			if base, found := strings.CutSuffix(name, suffix); found {
				if v, ok := table[base]; ok {
					return format(v, suffix)
				}
			}
		}
		return tok
	})
}

// RenderAppFile renders one app's themed file for a palette with that app's
// overrides applied on top.
func RenderAppFile(app, mode string, colors, native, overrides map[string]string) (string, error) {
	file, ok := overrideAppFiles[app]
	if !ok {
		return "", fmt.Errorf("unknown override app %q", app)
	}
	content, err := readAppTemplate(file)
	if err != nil {
		return "", err
	}
	merged := make(map[string]string, len(colors)+len(overrides))
	for k, v := range colors {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}
	table, err := resolvedTable(mode, merged, native)
	if err != nil {
		return "", err
	}
	return renderOmarchyTemplate(content, table), nil
}

// CleanAppOverrides drops empty apps, unknown apps and invalid colors.
func CleanAppOverrides(in map[string]map[string]string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for app, keys := range in {
		if _, ok := overrideAppFiles[app]; !ok {
			return nil, fmt.Errorf("unknown override app %q", app)
		}
		clean := map[string]string{}
		for k, v := range keys {
			v = strings.ToLower(strings.TrimSpace(v))
			if v == "" {
				continue
			}
			if !color.IsHexColor(v) {
				return nil, fmt.Errorf("%s override %q is not a hex color: %q", app, k, v)
			}
			clean[k] = v
		}
		if len(clean) > 0 {
			out[app] = clean
		}
	}
	return out, nil
}

// SaveAppOverrides renders every overridden app's file into the theme folder,
// removes files Aether wrote for apps that no longer have overrides, and
// records the result in OverridesFile. It refuses to replace a file the theme
// author wrote by hand.
func SaveAppOverrides(themeDir, mode string, colors, native map[string]string, overrides map[string]map[string]string) error {
	clean, err := CleanAppOverrides(overrides)
	if err != nil {
		return err
	}
	previous := LoadAppOverrides(themeDir)
	for app := range clean {
		if _, managed := previous[app]; managed {
			continue
		}
		if _, err := os.Stat(filepath.Join(themeDir, overrideAppFiles[app])); err == nil {
			return fmt.Errorf("%s already ships a hand-written %s; Aether will not replace it", filepath.Base(themeDir), overrideAppFiles[app])
		}
	}

	for app, keys := range clean {
		rendered, err := RenderAppFile(app, mode, colors, native, keys)
		if err != nil {
			return err
		}
		if err := platform.WriteText(filepath.Join(themeDir, overrideAppFiles[app]), rendered); err != nil {
			return fmt.Errorf("write %s: %w", overrideAppFiles[app], err)
		}
	}
	for app := range previous {
		if _, keep := clean[app]; keep {
			continue
		}
		if err := os.Remove(filepath.Join(themeDir, overrideAppFiles[app])); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove %s: %w", overrideAppFiles[app], err)
		}
	}

	sidecar := filepath.Join(themeDir, OverridesFile)
	if len(clean) == 0 {
		if err := os.Remove(sidecar); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove %s: %w", OverridesFile, err)
		}
		return nil
	}
	data, err := json.MarshalIndent(overridesDoc{Version: 1, Apps: clean}, "", "  ")
	if err != nil {
		return err
	}
	return platform.WriteText(sidecar, string(data)+"\n")
}
