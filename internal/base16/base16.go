// Package base16 holds the Base16 schemes that Aether bundles. The files come
// from tinted-theming/schemes. See schemes/SOURCE.md and schemes/LICENSE.
package base16

import (
	"embed"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"aether/internal/blueprint"
)

//go:embed schemes/*.yaml schemes/*.yml schemes/LICENSE
var files embed.FS

// Preset is one bundled scheme.
type Preset struct {
	ID        string   `json:"id"`        // file stem, for example "gruvbox-dark-hard"
	Name      string   `json:"name"`      // the scheme "name:" line
	Colors    []string `json:"colors"`    // 16 colors, mapped by blueprint.ParseBase16
	LightMode bool     `json:"lightMode"` // decided by blueprint.ParseBase16
}

var (
	once    sync.Once
	presets []Preset
	loadErr error
)

// List returns the bundled schemes sorted by name. The files are parsed 1 time.
func List() ([]Preset, error) {
	once.Do(func() { presets, loadErr = load() })
	if loadErr != nil {
		return nil, loadErr
	}
	out := make([]Preset, len(presets))
	copy(out, presets)
	return out, nil
}

func load() ([]Preset, error) {
	entries, err := files.ReadDir("schemes")
	if err != nil {
		return nil, fmt.Errorf("read bundle: %w", err)
	}
	var list []Preset
	for _, entry := range entries {
		ext := path.Ext(entry.Name())
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		data, err := files.ReadFile("schemes/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		id := strings.TrimSuffix(entry.Name(), ext)
		bp, err := blueprint.ParseBase16(data, id)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		name := schemeName(data)
		if name == "" {
			name = bp.Name
		}
		list = append(list, Preset{
			ID:        id,
			Name:      name,
			Colors:    bp.Palette.Colors,
			LightMode: bp.Palette.LightMode,
		})
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := strings.ToLower(list[i].Name), strings.ToLower(list[j].Name)
		if a != b {
			return a < b
		}
		return list[i].ID < list[j].ID
	})
	return list, nil
}

// schemeName reads the top-level "name:" line, then the "scheme:" line.
func schemeName(data []byte) string {
	var scheme string
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "name:"):
			if v := yamlValue(strings.TrimPrefix(line, "name:")); v != "" {
				return v
			}
		case strings.HasPrefix(line, "scheme:"):
			scheme = yamlValue(strings.TrimPrefix(line, "scheme:"))
		}
	}
	return scheme
}

func yamlValue(raw string) string {
	v := strings.TrimSpace(raw)
	if strings.HasPrefix(v, `"`) || strings.HasPrefix(v, `'`) {
		q := v[:1]
		if end := strings.Index(v[1:], q); end >= 0 {
			return strings.TrimSpace(v[1 : end+1])
		}
	}
	if idx := strings.Index(v, " #"); idx >= 0 {
		v = v[:idx]
	}
	return strings.Trim(strings.TrimSpace(v), `"'`)
}
