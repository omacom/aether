package theme

import (
	"context"
	"log"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"aether/internal/events"
	"aether/internal/omarchy"
)

// Duplicated from template.semanticOrder; importing template here would
// create a cycle via internal/theme -> internal/template -> internal/color.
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

type themeFileState struct {
	path         string
	info         os.FileInfo
	modTime      time.Time
	size         int64
	hasThemeToml bool
}

func (a themeFileState) sameAs(b themeFileState) bool {
	return a.path == b.path &&
		a.info != nil && b.info != nil &&
		os.SameFile(a.info, b.info) &&
		a.modTime.Equal(b.modTime) &&
		a.size == b.size &&
		a.hasThemeToml == b.hasThemeToml
}

// ThemeWatcher polls colors.toml and emits an event on change.
// It reads only the active Omarchy theme.
type ThemeWatcher struct {
	paths    []string
	last     themeFileState
	stop     chan struct{}
	stopOnce sync.Once
}

func NewThemeWatcher() *ThemeWatcher {
	return &ThemeWatcher{
		paths: candidatePaths(),
		stop:  make(chan struct{}),
	}
}

func candidatePaths() []string {
	return []string{omarchy.CurrentThemeColorsPath()}
}

func hasSiblingThemeToml(path string) bool {
	info, err := os.Stat(filepath.Join(filepath.Dir(path), "theme.toml"))
	return err == nil && !info.IsDir()
}

// resolveAndStat returns the first candidate path that exists along
// with its file identity, mtime, size, and sibling theme.toml state.
func (w *ThemeWatcher) resolveAndStat() (themeFileState, bool) {
	for _, p := range w.paths {
		if info, err := os.Stat(p); err == nil {
			return themeFileState{
				path:         p,
				info:         info,
				modTime:      info.ModTime(),
				size:         info.Size(),
				hasThemeToml: hasSiblingThemeToml(p),
			}, true
		}
	}
	return themeFileState{}, false
}

// CurrentColors returns the current parsed color map. Returns nil if no
// colors.toml is readable.
func (w *ThemeWatcher) CurrentColors() map[string]string {
	state, ok := w.resolveAndStat()
	if !ok {
		return nil
	}
	return parseColorsTOML(state.path, state.hasThemeToml)
}

// Start begins polling the file for changes. Call from app.startup.
func (w *ThemeWatcher) Start(ctx context.Context) {
	if colors := w.changedColors(); colors != nil {
		events.Emit("theme-colors-changed", colors)
	}

	go w.poll(ctx)
}

func (w *ThemeWatcher) poll(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	var ctxDone <-chan struct{}
	if ctx != nil {
		ctxDone = ctx.Done()
	}

	for {
		select {
		case <-w.stop:
			return
		case <-ctxDone:
			return
		case <-ticker.C:
			if colors := w.changedColors(); colors != nil {
				events.Emit("theme-colors-changed", colors)
			}
		}
	}
}

// changedColors returns the colors when the file changed since the last call,
// else nil. A theme switch can replace colors.toml with a file or symlink whose
// mtime is older or equal to the previous one, so identity, mtime equality,
// size, and sibling theme.toml presence are all checked.
func (w *ThemeWatcher) changedColors() map[string]string {
	state, ok := w.resolveAndStat()
	if !ok || state.sameAs(w.last) {
		return nil
	}
	colors := parseColorsTOML(state.path, state.hasThemeToml)
	if colors == nil {
		return nil
	}
	w.last = state
	return colors
}

func (w *ThemeWatcher) Stop() {
	w.stopOnce.Do(func() {
		close(w.stop)
	})
}

// parseColorsTOML reads a colors.toml and returns a map keyed by both
// color0-15 and semantic names (blue, red, …) so downstream consumers
// can use either form.
func parseColorsTOML(path string, hasThemeToml bool) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	colors := omarchy.ParseColorsKV(string(data))
	if len(colors) == 0 {
		return nil
	}

	// A theme.toml may leave keys out, which Omarchy's apps get as fallbacks.
	if hasThemeToml {
		colors = omarchy.ResolveColors(string(data))
		maps.DeleteFunc(colors, func(_, value string) bool { return value == "" })
	}

	// Bridge naming conventions so consumers can read either form regardless
	// of how the source colors.toml was written: new omarchy themes use
	// semantic names only (no colorN), Aether/legacy themes use colorN.
	alias := func(a, b string) {
		if colors[a] == "" && colors[b] != "" {
			colors[a] = colors[b]
		} else if colors[b] == "" && colors[a] != "" {
			colors[b] = colors[a]
		}
	}

	for i, name := range semanticOrder {
		alias(name, "color"+strconv.Itoa(i))
	}
	alias("bg", "background")
	alias("fg", "foreground")

	log.Printf("[theme-watcher] Parsed %d colors from %s", len(colors), path)
	return colors
}
