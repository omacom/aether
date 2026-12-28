package theme

// The one place that decides what a theme.toml source is and what a copy of it
// may hold (C8). Everything is read from the folders on disk each time: a
// request can name folders, but it cannot make them trusted, and it cannot name
// a folder that is not one of its theme.

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"aether/internal/omarchy"
	"aether/internal/platform"

	toml "github.com/pelletier/go-toml/v2"
)

const themeTomlName = "theme.toml"

// themeLayer is one folder that makes up a theme.
type themeLayer struct {
	dir             string
	backgroundsOnly bool // Omarchy's packaged backgrounds
}

func packagedThemesDir() string {
	if dir := os.Getenv("OMARCHY_PACKAGED_THEMES_PATH"); dir != "" {
		return dir
	}
	return "/usr/share/omarchy/themes"
}

// themeRoots are the folders the Library reads themes from, the lowest layer
// first. They mirror omarchy.LoadAllThemes.
func themeRoots() []string {
	home, _ := os.UserHomeDir()
	stock := os.Getenv("OMARCHY_PATH")
	if stock == "" {
		stock = "/usr/share/omarchy"
	}
	roots := []string{
		filepath.Join(home, ".config", "themes"),
		filepath.Join(stock, "themes"),
		omarchy.UserThemesDir(),
	}
	extra := filepath.SplitList(os.Getenv("AETHER_EXTRA_THEME_DIRS"))
	slices.Reverse(extra)
	for _, root := range extra {
		if root != "" {
			roots = append(roots, root)
		}
	}
	for i, root := range roots {
		roots[i] = filepath.Clean(root)
	}
	return roots
}

func validLayerName(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && filepath.Base(name) == name
}

// themeLayers lists the folders of the theme called name, the lowest first.
func themeLayers(name string) []themeLayer {
	if !validLayerName(name) {
		return nil
	}
	var layers []themeLayer
	seen := map[string]bool{}
	add := func(root string, backgroundsOnly bool) {
		dir := filepath.Join(root, name)
		if seen[dir] {
			return
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return
		}
		seen[dir] = true
		layers = append(layers, themeLayer{dir: dir, backgroundsOnly: backgroundsOnly})
	}
	roots := themeRoots()
	// Omarchy adds these below the stock theme when OMARCHY_PATH is elsewhere.
	if packaged := filepath.Clean(packagedThemesDir()); !slices.Contains(roots, packaged) {
		add(packaged, true)
	}
	for _, root := range roots {
		add(root, false)
	}
	return layers
}

// layersTrusted reports whether every folder of a theme is the user's own or
// Omarchy's: no symlinked theme folder and no git clone.
func layersTrusted(layers []themeLayer) bool {
	for _, layer := range layers {
		if layer.backgroundsOnly {
			continue
		}
		if isSymlink(layer.dir) {
			return false
		}
		if _, err := os.Lstat(filepath.Join(layer.dir, ".git")); !os.IsNotExist(err) {
			return false
		}
	}
	return len(layers) > 0
}

// winningFile is the name of the highest layer's file called name, or "".
func winningFile(layers []themeLayer, name string) string {
	for i := len(layers) - 1; i >= 0; i-- {
		if layers[i].backgroundsOnly {
			continue
		}
		file := filepath.Join(layers[i].dir, name)
		if info, err := os.Stat(file); err == nil && info.Mode().IsRegular() {
			return file
		}
	}
	return ""
}

// readWinning is the content of the winning file, for a copy. A link that
// leads out of the theme gives none.
func readWinning(layers []themeLayer, name string) string {
	if file := winningFile(layers, name); file != "" {
		if target, err := filepath.EvalSymlinks(file); err != nil || !insideAny(realRoots(layers), target) {
			return ""
		}
	}
	return readShown(layers, name)
}

// readShown is the content of the winning file, to take colors from.
func readShown(layers []themeLayer, name string) string {
	file := winningFile(layers, name)
	if file == "" {
		return ""
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return string(data)
}

// copyFileEntry is one file of a source theme that a copy carries.
type copyFileEntry struct {
	path  string // the file to copy
	link  string // non-empty: copy as this relative symlink
	image bool   // a linked wallpaper: copy only while it is an image
}

// sourceFolders is a source theme as the folders on disk have it now.
type sourceFolders struct {
	layers  []themeLayer // those the source names, lowest first
	trusted bool
	toml    string // the source's text, without what an untrusted theme may not hold
	removed []string
}

// sourceLayers keeps the folders of src that really are folders of its theme,
// and decides from the disk whether they are trusted.
func sourceLayers(src *ThemeSource) sourceFolders {
	var found sourceFolders
	name := ""
	named := map[string]bool{}
	ok := len(src.Dirs) > 0
	for _, dir := range src.Dirs {
		dir = filepath.Clean(dir)
		if name == "" && validLayerName(filepath.Base(dir)) {
			name = filepath.Base(dir)
		}
		named[dir] = true
	}
	all := themeLayers(name)
	for _, layer := range all {
		if !named[layer.dir] {
			continue
		}
		delete(named, layer.dir)
		// The "aether" folder holds whatever was applied last.
		if layer.dir == filepath.Clean(platform.OmarchyThemeDir()) {
			data, err := os.ReadFile(filepath.Join(layer.dir, themeTomlName))
			if err != nil || string(data) != src.Toml {
				continue
			}
		}
		found.layers = append(found.layers, layer)
	}
	found.trusted = ok && len(named) == 0 && len(found.layers) > 0 && layersTrusted(all)
	return found
}

// resolveSource is sourceLayers with the theme.toml that a copy may hold.
func resolveSource(src *ThemeSource) (sourceFolders, error) {
	found := sourceLayers(src)
	found.toml = src.Toml
	if src.Toml == "" {
		return found, nil
	}
	clean, removed, err := omarchy.Sanitize(src.Toml)
	if err != nil {
		return found, err
	}
	// Plugins are kept only where the folder itself has the same ones: a
	// request cannot add one by naming a trusted folder.
	if len(removed) > 0 && found.trusted &&
		len(sameSections(src.Toml, readWinning(found.layers, themeTomlName), removed)) != len(removed) {
		found.trusted = false
	}
	if !found.trusted {
		found.toml, found.removed = clean, removed
	}
	return found, nil
}

// sameSections returns those of the named tables, such as "dark.neovim", that
// two theme.toml texts both have with the same content.
func sameSections(text, installed string, names []string) []string {
	var a, b map[string]any
	if toml.Unmarshal([]byte(text), &a) != nil || toml.Unmarshal([]byte(installed), &b) != nil {
		return nil
	}
	var same []string
	for _, name := range names {
		have, ok := lookupSection(b, name)
		want, _ := lookupSection(a, name)
		if ok && reflect.DeepEqual(want, have) {
			same = append(same, name)
		}
	}
	return same
}

func lookupSection(values map[string]any, name string) (any, bool) {
	var value any = values
	for _, part := range strings.Split(name, ".") {
		table, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		if value, ok = table[part]; !ok {
			return nil, false
		}
	}
	return value, true
}

// withSections appends the named tables of from to text, which lacks them.
func withSections(text, from string, names []string) (string, error) {
	var values map[string]any
	if err := toml.Unmarshal([]byte(from), &values); err != nil {
		return "", err
	}
	for _, name := range names {
		section, _ := lookupSection(values, name)
		parts := strings.Split(name, ".")
		for i := len(parts) - 1; i >= 0; i-- {
			section = map[string]any{parts[i]: section}
		}
		data, err := toml.Marshal(section)
		if err != nil {
			return "", err
		}
		// The text may define the light or dark table already.
		added := string(data)
		if len(parts) > 1 {
			added = strings.TrimPrefix(added, "["+parts[0]+"]\n")
		}
		text = strings.TrimRight(text, "\n") + "\n\n" + added
	}
	var check map[string]any
	return text, toml.Unmarshal([]byte(text), &check)
}

// RestoreSource finds the folders of a stored source again by its theme's name
// (C13), and decides trust from those folders: nothing the store says about
// folders or trust counts. src.Toml holds nothing an untrusted theme may not.
// stored is the text as it was saved: a [neovim] or [vscode] of it comes back
// only when the installed, trusted theme has the same one now. It returns the
// theme files that are gone.
func RestoreSource(src *ThemeSource, stored string) []string {
	src.Dirs, src.Trusted = []string{}, false
	probe := &ThemeSource{Toml: stored}
	for _, layer := range themeLayers(src.Name) {
		probe.Dirs = append(probe.Dirs, layer.dir)
	}
	folders := sourceLayers(probe)
	var files map[string]copyFileEntry
	if slices.ContainsFunc(folders.layers, func(l themeLayer) bool { return !l.backgroundsOnly }) {
		for _, layer := range folders.layers {
			src.Dirs = append(src.Dirs, layer.dir)
		}
		src.Trusted = folders.trusted
		files, _, _, _ = folders.sourceFiles()
	}
	if src.Trusted && stored != "" {
		_, removed, err := omarchy.Sanitize(stored)
		if err == nil && len(removed) > 0 {
			same := sameSections(stored, readWinning(folders.layers, themeTomlName), removed)
			if len(same) == len(removed) {
				src.Toml = stored
			} else if len(same) > 0 {
				if text, err := withSections(src.Toml, stored, same); err == nil {
					src.Toml = text
				}
			}
		}
	}
	gone := []string{}
	for _, file := range src.Files {
		if _, ok := files[file]; !ok && !isWallpaperPath(file) {
			gone = append(gone, file)
		}
	}
	return gone
}

// refusedFromClones are the files Omarchy takes from no cloned theme.
func refusedFromClones(name string) bool {
	switch name {
	case "alacritty.toml", "foot.ini", "ghostty.conf", "kitty.conf", "vscode.json":
		return true
	}
	return strings.HasSuffix(name, ".lua")
}

// isWallpaperPath is a picture the editor holds as a wallpaper. A save writes
// those from the editor state.
func isWallpaperPath(rel string) bool {
	switch path.Dir(rel) {
	case "backgrounds", "backgrounds/light", "backgrounds/dark":
		switch strings.ToLower(path.Ext(rel)) {
		case ".jpg", ".jpeg", ".png", ".webp":
			return true
		}
	}
	return false
}

const maxSourceDepth = 16

// sourceFiles lists the files a copy of the theme carries, by slash path, and
// names those it must leave out. linksOut are the links of a trusted theme that
// point outside it; an untrusted theme names them in leftOut with the rest.
// theme.toml, colors.toml and wallpapers are not among the files.
func (s sourceFolders) sourceFiles() (files map[string]copyFileEntry, leftOut, linksOut []string, err error) {
	files = map[string]copyFileEntry{}
	refused := map[string]bool{}
	outside := map[string]bool{}
	var roots []string
	if len(s.layers) > 0 {
		roots = realRoots(themeLayers(filepath.Base(s.layers[0].dir)))
	}
	leaves := func(sub string) {
		if s.trusted {
			outside[sub] = true
		} else {
			refused[sub] = true
		}
	}
	add := func(sub string, entry copyFileEntry) {
		delete(outside, sub)
		files[sub] = entry
	}
	// A linked wallpaper folder of a trusted theme: its own images only.
	images := func(dir, sub string) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			target, err := filepath.EvalSymlinks(filepath.Join(dir, name))
			if err != nil {
				continue // broken
			}
			rel := path.Join(sub, name)
			switch {
			case !IsImageFile(name) || !isImage(target):
				outside[rel] = true
			case !isWallpaperPath(rel):
				add(rel, copyFileEntry{path: target, image: true})
			}
		}
		return nil
	}
	for _, layer := range s.layers {
		root, err := filepath.EvalSymlinks(layer.dir)
		if err != nil {
			return nil, nil, nil, err
		}
		var walk func(dir, rel string, depth int) error
		walk = func(dir, rel string, depth int) error {
			entries, err := os.ReadDir(dir)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				name := entry.Name()
				file, sub := filepath.Join(dir, name), path.Join(rel, name)
				if rel == "" {
					if name == themeTomlName || name == "colors.toml" {
						if target, err := filepath.EvalSymlinks(file); err == nil && !insideAny(roots, target) {
							leaves(sub)
						}
						continue
					}
					if strings.HasPrefix(name, ".") || name == "unpacked" {
						continue
					}
					if layer.backgroundsOnly && name != "backgrounds" {
						continue
					}
				} else if !s.trusted && strings.HasPrefix(name, ".") {
					continue
				}
				kind := entry.Type()
				link := ""
				if kind&fs.ModeSymlink != 0 {
					if !s.trusted {
						refused[sub] = true
						continue
					}
					target, err := filepath.EvalSymlinks(file)
					if err != nil {
						continue // broken
					}
					info, err := os.Stat(target)
					if err != nil {
						continue
					}
					if !insideAny(roots, target) {
						switch {
						case info.IsDir() && isWallpaperFolder(sub):
							if err := images(target, sub); err != nil {
								return err
							}
						case info.Mode().IsRegular() && isWallpaperFolder(path.Dir(sub)) &&
							!strings.HasPrefix(name, ".") && IsImageFile(name) && isImage(target):
							if !isWallpaperPath(sub) {
								add(sub, copyFileEntry{path: target, image: true})
							}
						default:
							outside[sub] = true
						}
						continue
					}
					pointsTo, err := os.Readlink(file)
					if err != nil {
						return err
					}
					inside, err := filepath.Rel(root, target)
					if err == nil && filepath.IsLocal(inside) && !filepath.IsAbs(pointsTo) &&
						filepath.IsLocal(filepath.Join(filepath.FromSlash(rel), pointsTo)) {
						link = pointsTo // stays inside the copy
					} else {
						// A link to a folder it is in would never end.
						if info.IsDir() && within(target, dir) {
							continue
						}
						file = target
					}
					kind = info.Mode().Type()
				}
				switch {
				case kind.IsDir() && link == "":
					if depth < maxSourceDepth {
						if err := walk(file, sub, depth+1); err != nil {
							return err
						}
					}
				case !s.trusted && refusedFromClones(name):
					refused[sub] = true
				case (kind.IsRegular() || link != "") && !isWallpaperPath(sub):
					add(sub, copyFileEntry{path: file, link: link})
				}
			}
			return nil
		}
		if err := walk(root, "", 0); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, nil, err
		}
	}
	leftOut = slices.AppendSeq(make([]string, 0, len(refused)+len(s.removed)), maps.Keys(refused))
	for _, section := range s.removed {
		leftOut = append(leftOut, "["+section+"]")
	}
	linksOut = slices.AppendSeq([]string{}, maps.Keys(outside))
	slices.Sort(leftOut)
	slices.Sort(linksOut)
	return files, leftOut, linksOut, nil
}
