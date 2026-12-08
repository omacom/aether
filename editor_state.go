package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"aether/internal/color"
	"aether/internal/omarchy"
)

type Variant struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Mode        string            `json:"mode"`
	Colors      map[string]string `json:"colors"`
}

type EditorSnapshot struct {
	ThemeName       string                       `json:"themeName"`
	ThemeDir        string                       `json:"themeDir"`
	ColorsPath      string                       `json:"colorsPath"`
	IsWritable      bool                         `json:"isWritable"`
	IsOmarchyTheme  bool                         `json:"isOmarchyTheme"`
	Mode            string                       `json:"mode"`
	BaseColors      map[string]string            `json:"baseColors"`
	Colors          map[string]string            `json:"colors"`
	ExplicitKeys    []string                     `json:"explicitKeys"`
	NativeColors    map[string]string            `json:"nativeColors"`
	Shifts          map[string]color.GroupShift  `json:"shifts"`
	LockedKeys      map[string]bool              `json:"lockedKeys"`
	Wallpapers      []string                     `json:"wallpapers"`
	ActiveWallpaper string                       `json:"activeWallpaper"`
	Variants        []Variant                    `json:"variants"`
	ActiveVariant   string                       `json:"activeVariant"`
	AppOverrides    map[string]map[string]string `json:"appOverrides"`
	HandWrittenApps []string                     `json:"handWrittenApps"`
	Dirty           bool                         `json:"dirty"`
	Audit           color.AuditReport            `json:"audit"`
}

type editorState struct {
	mu              sync.RWMutex
	themeName       string
	themeDir        string
	colorsPath      string
	isWritable      bool
	isOmarchyTheme  bool
	mode            string
	diskMode        string
	diskColors      map[string]string
	baseColors      map[string]string
	colors          map[string]string
	explicitKeys    map[string]bool
	nativeColors    map[string]string
	shifts          map[string]color.GroupShift
	lockedKeys      map[string]bool
	wallpapers      []string
	activeWallpaper string
	variants        []Variant
	activeVariant   string
	appOverrides    map[string]map[string]string
	diskOverrides   map[string]map[string]string
	handWrittenApps []string
}

func defaultEditorColors() map[string]string {
	return map[string]string{
		"darker_background":    "#11111b",
		"dark_background":      "#181825",
		"background":           "#1e1e2e",
		"lighter_background":   "#313244",
		"foreground":           "#cdd6f4",
		"bright_foreground":    "#ffffff",
		"light_foreground":     "#bac2de",
		"dark_foreground":      "#a6adc8",
		"muted":                "#6c7086",
		"accent":               "#89b4fa",
		"selection":            "#45475a",
		"selection_foreground": "#cdd6f4",
		"cursor":               "#f5e0dc",
		"red":                  "#f38ba8",
		"orange":               "#fab387",
		"yellow":               "#f9e2af",
		"green":                "#a6e3a1",
		"cyan":                 "#94e2d5",
		"blue":                 "#89b4fa",
		"magenta":              "#cba6f7",
		"brown":                "#b4785a",
		"bright_red":           "#f38ba8",
		"bright_yellow":        "#f9e2af",
		"bright_green":         "#a6e3a1",
		"bright_cyan":          "#94e2d5",
		"bright_blue":          "#89b4fa",
		"bright_magenta":       "#cba6f7",
	}
}

func newEditorState() *editorState {
	base := defaultEditorColors()
	return &editorState{
		mode:         "dark",
		diskMode:     "dark",
		diskColors:   cloneStringMap(base),
		baseColors:   cloneStringMap(base),
		colors:       cloneStringMap(base),
		explicitKeys: map[string]bool{},
		nativeColors: map[string]string{},
		shifts:       map[string]color.GroupShift{},
		lockedKeys:   map[string]bool{},
		wallpapers:   []string{},
		variants: []Variant{
			{Name: "Original", Mode: "dark", Colors: cloneStringMap(base)},
		},
		activeVariant:   "Original",
		appOverrides:    map[string]map[string]string{},
		diskOverrides:   map[string]map[string]string{},
		handWrittenApps: []string{},
	}
}

func (s *editorState) loadTheme(t *omarchy.EditorTheme) EditorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.themeName = t.Name
	s.themeDir = t.Dir
	s.colorsPath = t.ColorsPath
	s.isWritable = t.IsWritable
	s.isOmarchyTheme = t.IsOmarchyTheme
	s.mode = t.Mode
	s.diskMode = t.Mode
	s.diskColors = cloneStringMap(t.Colors)
	s.baseColors = cloneStringMap(t.Colors)
	s.colors = cloneStringMap(t.Colors)
	s.explicitKeys = make(map[string]bool, len(t.ExplicitKeys))
	for _, k := range t.ExplicitKeys {
		s.explicitKeys[k] = true
	}
	s.nativeColors = cloneStringMap(t.NativeColors)
	s.shifts = map[string]color.GroupShift{}
	s.lockedKeys = map[string]bool{}
	s.wallpapers = append([]string(nil), t.Wallpapers...)
	s.activeWallpaper = t.ActiveWallpaper
	s.variants = []Variant{
		{
			Name:        "Original",
			Description: "Loaded from colors.toml",
			Mode:        t.Mode,
			Colors:      cloneStringMap(t.Colors),
		},
	}
	s.activeVariant = "Original"
	s.appOverrides = cloneOverrides(t.AppOverrides)
	s.diskOverrides = cloneOverrides(t.AppOverrides)
	s.handWrittenApps = append([]string{}, t.HandWrittenApps...)
	return s.snapshotLocked()
}

func cloneOverrides(in map[string]map[string]string) map[string]map[string]string {
	out := make(map[string]map[string]string, len(in))
	for app, keys := range in {
		if len(keys) > 0 {
			out[app] = cloneStringMap(keys)
		}
	}
	return out
}

func overridesEqual(a, b map[string]map[string]string) bool {
	a, b = cloneOverrides(a), cloneOverrides(b)
	if len(a) != len(b) {
		return false
	}
	for app, keys := range a {
		if !mapsEqual(keys, b[app]) {
			return false
		}
	}
	return true
}

func (s *editorState) snapshot() EditorSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked()
}

func (s *editorState) snapshotLocked() EditorSnapshot {
	explicit := make([]string, 0, len(s.explicitKeys))
	for k, v := range s.explicitKeys {
		if v {
			explicit = append(explicit, k)
		}
	}
	sort.Strings(explicit)

	shifts := make(map[string]color.GroupShift, len(s.shifts))
	for k, v := range s.shifts {
		if !v.IsZero() {
			shifts[k] = v
		}
	}

	locked := make(map[string]bool, len(s.lockedKeys))
	for k, v := range s.lockedKeys {
		if v {
			locked[k] = true
		}
	}

	variants := make([]Variant, len(s.variants))
	for i, v := range s.variants {
		variants[i] = Variant{
			Name:        v.Name,
			Description: v.Description,
			Mode:        v.Mode,
			Colors:      cloneStringMap(v.Colors),
		}
	}

	dirty := s.mode != s.diskMode || !mapsEqual(s.colors, s.diskColors) || !overridesEqual(s.appOverrides, s.diskOverrides)

	return EditorSnapshot{
		ThemeName:       s.themeName,
		ThemeDir:        s.themeDir,
		ColorsPath:      s.colorsPath,
		IsWritable:      s.isWritable,
		IsOmarchyTheme:  s.isOmarchyTheme,
		Mode:            s.mode,
		BaseColors:      cloneStringMap(s.baseColors),
		Colors:          cloneStringMap(s.colors),
		ExplicitKeys:    explicit,
		NativeColors:    cloneStringMap(s.nativeColors),
		Shifts:          shifts,
		LockedKeys:      locked,
		Wallpapers:      append([]string(nil), s.wallpapers...),
		ActiveWallpaper: s.activeWallpaper,
		Variants:        variants,
		ActiveVariant:   s.activeVariant,
		AppOverrides:    cloneOverrides(s.appOverrides),
		HandWrittenApps: append([]string{}, s.handWrittenApps...),
		Dirty:           dirty,
		Audit:           color.AuditPalette(s.colors, color.DefaultAuditOptions()),
	}
}

func (s *editorState) recomputeLocked() {
	s.colors = color.ApplyGroupShifts(s.baseColors, s.shifts, s.lockedKeys)
}

func (s *editorState) bakeLocked() {
	s.baseColors = cloneStringMap(s.colors)
	s.shifts = map[string]color.GroupShift{}
}

func (s *editorState) setColors(updates map[string]string, mode string, native map[string]string) (EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if mode != "" {
		if mode != "light" && mode != "dark" {
			return EditorSnapshot{}, fmt.Errorf("mode must be \"light\" or \"dark\"")
		}
		s.mode = mode
	}

	if len(updates) > 0 {
		s.bakeLocked()
		for k, v := range updates {
			val := strings.ToLower(strings.TrimSpace(v))
			if !color.IsHexColor(val) {
				return EditorSnapshot{}, fmt.Errorf("invalid hex color for %q: %q", k, v)
			}
			s.baseColors[k] = val
			s.colors[k] = val
			s.explicitKeys[k] = true
		}
		s.activeVariant = ""
	}

	for k, v := range native {
		if strings.TrimSpace(v) == "" {
			delete(s.nativeColors, k)
		} else {
			s.nativeColors[k] = v
		}
	}

	return s.snapshotLocked(), nil
}

func (s *editorState) shift(
	group string,
	keys []string,
	shift color.GroupShift,
	bake bool,
	enforceContrast bool,
	opts color.AuditOptions,
) (EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(keys) > 0 {
		s.bakeLocked()
		s.colors = color.ShiftKeys(s.baseColors, keys, shift, s.lockedKeys)
		s.baseColors = cloneStringMap(s.colors)
	} else {
		g := strings.ToLower(strings.TrimSpace(group))
		if g == "" {
			g = color.GroupAll
		}
		if color.KeysForGroup(g) == nil {
			return EditorSnapshot{}, fmt.Errorf("unknown group %q (expected all, surfaces, text, ui, ansi)", group)
		}
		if shift.IsZero() {
			delete(s.shifts, g)
		} else {
			s.shifts[g] = shift
		}
		s.recomputeLocked()
		if bake {
			s.bakeLocked()
		}
	}

	if enforceContrast {
		fixed, _ := color.FixContrast(s.colors, s.lockedKeys, opts)
		s.colors = fixed
		if bake || len(keys) > 0 {
			s.baseColors = cloneStringMap(s.colors)
		}
	}
	s.activeVariant = ""
	return s.snapshotLocked(), nil
}

func (s *editorState) resetShifts(group string) EditorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	g := strings.ToLower(strings.TrimSpace(group))
	if g == "" || g == "all_groups" {
		s.shifts = map[string]color.GroupShift{}
	} else {
		delete(s.shifts, g)
	}
	s.recomputeLocked()
	return s.snapshotLocked()
}

func (s *editorState) pushVariants(incoming []Variant, selectName string, replace bool) (EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if replace {
		kept := make([]Variant, 0, len(incoming)+1)
		for _, v := range s.variants {
			if v.Name == "Original" {
				kept = append(kept, v)
				break
			}
		}
		s.variants = kept
	}

	for _, raw := range incoming {
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			return EditorSnapshot{}, fmt.Errorf("variant name is required")
		}
		merged := cloneStringMap(s.colors)
		for k, v := range raw.Colors {
			hex := strings.ToLower(strings.TrimSpace(v))
			if !color.IsHexColor(hex) {
				return EditorSnapshot{}, fmt.Errorf("variant %q has invalid hex for %q: %q", name, k, v)
			}
			merged[k] = hex
		}
		mode := raw.Mode
		if mode != "light" && mode != "dark" {
			mode = s.mode
		}
		item := Variant{
			Name:        name,
			Description: raw.Description,
			Mode:        mode,
			Colors:      merged,
		}
		updated := false
		for i := range s.variants {
			if strings.EqualFold(s.variants[i].Name, name) {
				s.variants[i] = item
				updated = true
				break
			}
		}
		if !updated {
			s.variants = append(s.variants, item)
		}
	}

	if selectName != "" {
		if err := s.selectVariantLocked(selectName); err != nil {
			return EditorSnapshot{}, err
		}
	}

	return s.snapshotLocked(), nil
}

func (s *editorState) selectVariant(name string) (EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.selectVariantLocked(name); err != nil {
		return EditorSnapshot{}, err
	}
	return s.snapshotLocked(), nil
}

func (s *editorState) selectVariantLocked(name string) error {
	for _, v := range s.variants {
		if strings.EqualFold(v.Name, name) {
			s.baseColors = cloneStringMap(v.Colors)
			s.colors = cloneStringMap(v.Colors)
			s.shifts = map[string]color.GroupShift{}
			if v.Mode == "light" || v.Mode == "dark" {
				s.mode = v.Mode
			}
			s.activeVariant = v.Name
			return nil
		}
	}
	return fmt.Errorf("variant %q not found", name)
}

func (s *editorState) fixContrast(opts color.AuditOptions) (EditorSnapshot, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bakeLocked()
	fixed, changed := color.FixContrast(s.colors, s.lockedKeys, opts)
	s.baseColors = cloneStringMap(fixed)
	s.colors = cloneStringMap(fixed)
	if len(changed) > 0 {
		s.activeVariant = ""
	}
	return s.snapshotLocked(), changed
}

func (s *editorState) setLocked(locks map[string]bool) EditorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range locks {
		if v {
			s.lockedKeys[k] = true
		} else {
			delete(s.lockedKeys, k)
		}
	}
	s.recomputeLocked()
	return s.snapshotLocked()
}

func (s *editorState) setWallpaper(path string) EditorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activeWallpaper = path
	if path != "" {
		found := false
		for _, wp := range s.wallpapers {
			if wp == path {
				found = true
				break
			}
		}
		if !found {
			s.wallpapers = append(s.wallpapers, path)
		}
	}
	return s.snapshotLocked()
}

func (s *editorState) setAppOverrides(app string, colors map[string]string, clear bool) (EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := cloneOverrides(s.appOverrides)
	keys := map[string]string{}
	if !clear {
		keys = cloneStringMap(next[app])
	}
	for k, v := range colors {
		keys[k] = v
	}
	next[app] = keys
	clean, err := omarchy.CleanAppOverrides(next)
	if err != nil {
		return EditorSnapshot{}, err
	}
	if len(clean[app]) > 0 {
		for _, hand := range s.handWrittenApps {
			if hand == app {
				return EditorSnapshot{}, fmt.Errorf("this theme ships a hand-written %s file; edit it directly", app)
			}
		}
	}
	s.appOverrides = clean
	return s.snapshotLocked(), nil
}

func (s *editorState) markSaved() EditorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.diskMode = s.mode
	s.diskColors = cloneStringMap(s.colors)
	for i := range s.variants {
		if s.variants[i].Name == "Original" {
			s.variants[i].Mode = s.mode
			s.variants[i].Colors = cloneStringMap(s.colors)
		}
	}
	return s.snapshotLocked()
}

func cloneStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
