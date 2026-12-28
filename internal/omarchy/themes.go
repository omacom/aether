package omarchy

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// slugInvalid matches anything that isn't a lowercase letter, digit, hyphen,
// or underscore. Anything matching is replaced with a single hyphen.
var slugInvalid = regexp.MustCompile(`[^a-z0-9_-]+`)

// slugCollapse collapses multiple consecutive hyphens into one.
var slugCollapse = regexp.MustCompile(`-+`)

// SlugifyThemeName normalises a user-typed theme name into a value that's
// safe to use as a directory/symlink name and that omarchy's menu can
// select without quoting issues. Spaces and punctuation become hyphens;
// the result is lowercase. Returns "" if the input has no usable
// characters, so callers can reject empty slugs.
func SlugifyThemeName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugInvalid.ReplaceAllString(s, "-")
	s = slugCollapse.ReplaceAllString(s, "-")
	return strings.Trim(s, "-_")
}

// Theme represents a discovered Omarchy theme.
type Theme struct {
	Name              string            `json:"name"`
	Path              string            `json:"path"`
	Sources           []string          `json:"sources"`
	Colors            []string          `json:"colors"`
	ExtendedColors    map[string]string `json:"extendedColors"`
	NativeColors      map[string]string `json:"nativeColors"`
	Background        string            `json:"background"`
	Foreground        string            `json:"foreground"`
	Mode              string            `json:"mode"`
	Preview           string            `json:"preview"`
	Wallpapers        []string          `json:"wallpapers"`
	IsSymlink         bool              `json:"isSymlink"`
	IsOverlay         bool              `json:"isOverlay"`
	IsUserTheme       bool              `json:"isUserTheme"`
	CanApply          bool              `json:"canApply"`
	IsCurrentTheme    bool              `json:"isCurrentTheme"`
	IsAetherGenerated bool              `json:"isAetherGenerated"`
	Modes             []string          `json:"modes,omitempty"`
	HasThemeToml      bool              `json:"hasThemeToml,omitempty"`
	Problem           *ThemeFileError   `json:"problem,omitempty"` // damaged theme.toml
	// ApplyBlockedReason says why CanApply is false, when the UI has a text for it.
	ApplyBlockedReason string `json:"applyBlockedReason,omitempty"`
}

// AETHER_EXTRA_THEME_DIRS is a colon-separated list of additional
// directories to scan for system themes, prepended to the omarchy
// defaults. Empty entries are ignored.
const extraThemeDirsEnv = "AETHER_EXTRA_THEME_DIRS"

// themeSearchDirs returns theme roots in overlay precedence order. Aether
// extension roots come first, followed by Omarchy user themes, stock themes,
// and the shared `~/.config/themes` root.
func themeSearchDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var dirs []string
	for _, d := range filepath.SplitList(os.Getenv(extraThemeDirsEnv)) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	dirs = append(dirs,
		UserThemesDir(),
		stockThemesDir(),
		filepath.Join(home, ".config", "themes"),
	)

	seen := make(map[string]bool, len(dirs))
	unique := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		if dir == "." || seen[dir] {
			continue
		}
		seen[dir] = true
		unique = append(unique, dir)
	}
	return unique
}

func stockThemesDir() string {
	root := os.Getenv("OMARCHY_PATH")
	if root == "" {
		root = "/usr/share/omarchy"
	}
	return filepath.Join(root, "themes")
}

// packagedThemesDir is where Omarchy's packages add wallpapers to a stock
// theme, also when OMARCHY_PATH points at another checkout.
func packagedThemesDir() string {
	if root := os.Getenv("OMARCHY_PACKAGED_THEMES_PATH"); root != "" {
		return root
	}
	return "/usr/share/omarchy/themes"
}

func isImageFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	}
	return false
}

// listBackgrounds returns absolute paths of image files in dir, sorted
// by name (os.ReadDir's default).
func listBackgrounds(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var paths []string
	for _, e := range entries {
		if isImageFile(e.Name()) {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	return paths
}

// ModeWallpaper is one wallpaper a theme shows in a mode.
type ModeWallpaper struct {
	Path   string `json:"path"`
	Shared bool   `json:"shared"` // the other mode shows the same file
}

// ModeWallpapers returns what a theme shows in mode, ModeLight or ModeDark,
// sorted by name. sources are Theme.Sources, highest precedence first. As in
// Omarchy, the layers merge first, then backgrounds/<mode>/ wins over the
// shared files on equal names, and the user's own folder for the theme joins
// them.
func ModeWallpapers(name string, sources []string, mode string) []ModeWallpaper {
	other := ModeLight
	if mode == ModeLight {
		other = ModeDark
	}
	untrusted := untrustedRoots(sources)
	shown := backgroundsByName(backgroundDirs(name, sources, mode), untrusted)
	others := backgroundsByName(backgroundDirs(name, sources, other), untrusted)

	var wallpapers []ModeWallpaper
	for _, filename := range sortedKeys(shown) {
		info, err := os.Stat(shown[filename])
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		otherInfo, err := os.Stat(others[filename])
		wallpapers = append(wallpapers, ModeWallpaper{
			Path:   shown[filename],
			Shared: err == nil && os.SameFile(info, otherInfo),
		})
	}
	return wallpapers
}

// backgroundDirs lists a theme's wallpaper folders, the winning one last. An
// empty mode leaves the mode folders out. The user's folder has none.
func backgroundDirs(name string, sources []string, mode string) []string {
	// Lowest layer first.
	layers := slices.Clone(sources)
	slices.Reverse(layers)
	if packaged := filepath.Join(packagedThemesDir(), name); !slices.Contains(sources, packaged) {
		layers = append([]string{packaged}, layers...)
	}
	var dirs []string
	for _, layer := range layers {
		dirs = append(dirs, filepath.Join(layer, "backgrounds"))
	}
	if mode != "" {
		for _, layer := range layers {
			dirs = append(dirs, filepath.Join(layer, "backgrounds", mode))
		}
	}
	home, _ := os.UserHomeDir()
	return append(dirs, filepath.Join(home, ".config", "omarchy", "backgrounds", name))
}

// untrustedRoots returns the theme folders that someone else made: a git
// clone, or a link (C8). The stock themes are Omarchy's own.
func untrustedRoots(sources []string) []string {
	stock := filepath.Clean(stockThemesDir())
	var roots []string
	for _, source := range sources {
		if filepath.Dir(source) == stock {
			continue
		}
		info, err := os.Lstat(source)
		linked := err == nil && info.Mode()&os.ModeSymlink != 0
		if _, err := os.Lstat(filepath.Join(source, ".git")); err == nil || linked {
			roots = append(roots, source)
		}
	}
	return roots
}

// leavesTheme reports whether a file of an untrusted theme is one Omarchy
// would not copy from it: hidden, or reached through a link.
func leavesTheme(path string, untrusted []string) bool {
	for _, root := range untrusted {
		rel, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		at := root
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			at = filepath.Join(at, part)
			info, err := os.Lstat(at)
			if err != nil || info.Mode()&os.ModeSymlink != 0 || strings.HasPrefix(part, ".") {
				return true
			}
		}
	}
	return false
}

func backgroundsByName(dirs, untrusted []string) map[string]string {
	byName := make(map[string]string)
	for _, dir := range dirs {
		for _, image := range listBackgrounds(dir) {
			if !leavesTheme(image, untrusted) {
				byName[filepath.Base(image)] = image
			}
		}
	}
	return byName
}

func sortedKeys(byName map[string]string) []string {
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func mergedBackgrounds(name string, sources []string) []string {
	byName := backgroundsByName(backgroundDirs(name, sources, ""), nil)
	paths := make([]string, 0, len(byName))
	for _, filename := range sortedKeys(byName) {
		paths = append(paths, byName[filename])
	}
	return paths
}

func firstThemeFile(sources []string, names ...string) string {
	for _, source := range sources {
		for _, name := range names {
			path := filepath.Join(source, name)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	return ""
}

// ResolveColors returns every color Omarchy's apps get from a colors.toml, its
// fallbacks for missing keys included.
func ResolveColors(content string) map[string]string {
	_, raw := readColorsToml(content)
	return resolvePalette(raw).colors
}

// maxThemeFile bounds what a scan reads for one theme.
const maxThemeFile = 1 << 20

// themeTomlPath returns the theme.toml that wins for a theme, or "". As in
// Omarchy, one in any layer it merges, the user's or the stock folder, beats
// every colors.toml. A theme from other folders only is read from those.
func themeTomlPath(sources []string, userRoot, stockRoot string) string {
	var layers []string
	for _, source := range sources {
		if parent := filepath.Dir(source); parent == userRoot || parent == stockRoot {
			layers = append(layers, source)
		}
	}
	if len(layers) == 0 {
		layers = sources
	}
	for _, layer := range layers {
		path := filepath.Join(layer, "theme.toml")
		// Omarchy takes no link from a theme that was cloned.
		if filepath.Dir(layer) == userRoot && isCloned(layer) {
			if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
				continue
			}
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

// isCloned is themeCameFromARepo of omarchy theme set.
func isCloned(dir string) bool {
	if info, err := os.Lstat(dir); err != nil || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && info.IsDir()
}

func readThemeFile(path, chosenMode string) (*ThemeFile, *ThemeFileError) {
	damaged := &ThemeFileError{Code: ErrDamaged}
	info, err := os.Stat(path)
	if err != nil || info.Size() > maxThemeFile {
		return nil, damaged
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, damaged
	}
	file, err := ParseThemeFile(string(data), chosenMode)
	if err != nil {
		errors.As(err, &damaged)
		return nil, damaged
	}
	return file, nil
}

func (t *Theme) loadColorsFile() {
	if colorsPath := firstThemeFile(t.Sources, "colors.toml"); colorsPath != "" {
		if data, err := os.ReadFile(colorsPath); err == nil {
			colors, bg, fg, mode, extended := ParseColorsTomlFull(string(data))
			t.Colors = colors[:]
			t.ExtendedColors = extended
			t.NativeColors = ParseNativeColors(string(data))
			t.Background = bg
			t.Foreground = fg
			t.Mode = mode
		}
	} else if kittyPath := firstThemeFile(t.Sources, "kitty.conf"); kittyPath != "" {
		if data, err := os.ReadFile(kittyPath); err == nil {
			colors, bg, fg := ParseKittyConf(string(data))
			t.Colors = colors[:]
			t.Background = bg
			t.Foreground = fg
		}
	}
}

// loadThemeFile fills the card from a theme.toml: the shown mode's palette and
// wallpapers. A damaged file leaves the card without a palette.
func (t *Theme) loadThemeFile(path, chosenMode string) {
	file, problem := readThemeFile(path, chosenMode)
	if problem != nil {
		t.Problem = problem
		return
	}
	palette := file.Palettes[file.Mode]
	t.Colors = slices.Clone(palette.Colors[:])
	t.ExtendedColors = palette.Extended
	t.NativeColors = palette.Native
	t.Background = palette.Colors[0]
	t.Foreground = palette.Colors[7]
	t.Mode = file.Mode
	t.Modes = file.Modes
	t.Wallpapers = nil
	for _, wallpaper := range ModeWallpapers(t.Name, t.Sources, file.Mode) {
		t.Wallpapers = append(t.Wallpapers, wallpaper.Path)
	}
}

// LoadAllThemes discovers themes from user and system directories.
func LoadAllThemes() ([]Theme, error) {
	dirs := themeSearchDirs()
	if dirs == nil {
		return nil, os.ErrNotExist
	}
	currentName := GetCurrentThemeName()

	sourcesByName := make(map[string][]string)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			themePath := filepath.Join(dir, name)
			info, err := os.Stat(themePath)
			if err != nil || !info.IsDir() {
				continue
			}
			sourcesByName[name] = append(sourcesByName[name], themePath)
		}
	}

	names := make([]string, 0, len(sourcesByName))
	for name := range sourcesByName {
		names = append(names, name)
	}
	sort.Strings(names)
	themes := make([]Theme, 0, len(names))
	userRoot := filepath.Clean(UserThemesDir())
	stockRoot := filepath.Clean(stockThemesDir())
	readsThemeToml := ReadsThemeToml()
	chosenMode := ChosenThemeMode()
	for _, name := range names {
		sources := sourcesByName[name]
		primary := sources[0]
		theme := Theme{
			Name:              name,
			Path:              primary,
			Sources:           sources,
			Wallpapers:        mergedBackgrounds(name, sources),
			Preview:           firstThemeFile(sources, "preview.png", "preview.jpg", "preview.jpeg", "preview.webp", "preview.gif", "preview.bmp"),
			IsOverlay:         len(sources) > 1,
			IsUserTheme:       filepath.Clean(filepath.Dir(primary)) == userRoot,
			IsCurrentTheme:    name == currentName,
			IsAetherGenerated: IsManagedThemeDir(primary),
		}
		theme.CanApply = len(sources) > 0
		for _, source := range sources {
			parent := filepath.Clean(filepath.Dir(source))
			if parent != userRoot && parent != stockRoot {
				theme.CanApply = false
				break
			}
		}
		if info, err := os.Lstat(primary); err == nil {
			theme.IsSymlink = info.Mode()&os.ModeSymlink != 0
		}

		tomlPath := themeTomlPath(sources, userRoot, stockRoot)
		theme.HasThemeToml = tomlPath != ""
		// An Omarchy without theme.toml support uses colors.toml if there is one.
		onlyToml := tomlPath != "" && firstThemeFile(sources, "colors.toml") == ""
		if tomlPath != "" && (readsThemeToml || onlyToml) {
			theme.loadThemeFile(tomlPath, chosenMode)
		} else {
			theme.loadColorsFile()
		}
		if theme.Problem != nil && readsThemeToml {
			theme.CanApply = false
		}
		if onlyToml && !readsThemeToml && theme.CanApply {
			theme.CanApply = false
			theme.ApplyBlockedReason = ApplyBlockedNeedsNewer
		}
		themes = append(themes, theme)
	}

	return themes, nil
}

// TokyoNightDefaults loads the tokyo-night palette and its first
// wallpaper (the "0-" file, by omarchy's naming convention) from a
// local omarchy install. Returns ok=false when the theme is not present.
func TokyoNightDefaults() (palette [16]string, wallpaper string, ok bool) {
	themes, err := LoadAllThemes()
	if err != nil {
		return palette, "", false
	}
	for _, theme := range themes {
		if theme.Name != "tokyo-night" || len(theme.Colors) < 16 {
			continue
		}
		copy(palette[:], theme.Colors[:16])
		if len(theme.Wallpapers) > 0 {
			wallpaper = theme.Wallpapers[0]
		}
		return palette, wallpaper, true
	}
	return
}
