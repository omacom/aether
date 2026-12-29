package cli

import (
	"embed"
	"fmt"
	"os"
	"slices"
	"sort"

	"aether/internal/blueprint"
	"aether/internal/platform"
	"aether/internal/theme"
	"aether/internal/wallhaven"
)

func runListBlueprints(args []string) int {
	jsonOut, _ := stripJSON(args)

	svc := blueprint.NewService()
	blueprints, err := svc.LoadAll()
	if err != nil {
		msg := fmt.Sprintf("Error listing blueprints: %v", err)
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, plainText(msg))
		return 1
	}

	// Sort by timestamp (newest first)
	sort.Slice(blueprints, func(i, j int) bool {
		return blueprints[i].Timestamp > blueprints[j].Timestamp
	})

	if jsonOut {
		type entry struct {
			Name          string   `json:"name"`
			Colors        []string `json:"colors"`
			LightMode     bool     `json:"lightMode"`
			Wallpaper     string   `json:"wallpaper,omitempty"`
			WallpaperBlur bool     `json:"wallpaperBlur,omitempty"`
			Timestamp     int64    `json:"timestamp"`
		}
		out := make([]entry, len(blueprints))
		for i, bp := range blueprints {
			out[i] = entry{
				Name:          bp.Name,
				Colors:        bp.Palette.Colors,
				LightMode:     bp.Palette.LightMode,
				Wallpaper:     bp.Palette.Wallpaper,
				WallpaperBlur: bp.Palette.WallpaperBlur,
				Timestamp:     bp.Timestamp,
			}
		}
		return printJSON(map[string]interface{}{
			"blueprints": out,
			"count":      len(out),
		})
	}

	if len(blueprints) == 0 {
		fmt.Println("No blueprints found.")
		return 0
	}

	for _, bp := range blueprints {
		fmt.Println(plainName(bp.Name))
	}
	return 0
}

func runApplyBlueprint(args []string, templatesFS embed.FS) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: Blueprint name is required")
		fmt.Fprintln(os.Stderr, "Usage: aether --apply-blueprint <name>")
		return 1
	}

	name := args[0]
	svc := blueprint.NewService()

	bp, err := svc.FindByName(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", plainText(err.Error()))
		return 1
	}

	if bp == nil {
		fmt.Fprintf(os.Stderr, "Error: Blueprint %q not found\n", name)
		fmt.Fprintln(os.Stderr, "\nAvailable blueprints:")
		blueprints, _ := svc.LoadAll()
		if len(blueprints) == 0 {
			fmt.Fprintln(os.Stderr, "  (none)")
		} else {
			for _, b := range blueprints {
				fmt.Fprintf(os.Stderr, "  - %s\n", plainName(b.Name))
			}
		}
		return 1
	}

	if !svc.Validate(bp) {
		fmt.Fprintln(os.Stderr, "Error: Blueprint has invalid structure")
		return 1
	}

	// Build palette array
	var palette [16]string
	for i := 0; i < 16 && i < len(bp.Palette.Colors); i++ {
		palette[i] = bp.Palette.Colors[i]
	}

	colorRoles := MapColorsToRoles(palette)

	if v := bp.Palette.ExtendedColors["accent"]; v != "" {
		colorRoles.Accent = v
	}
	if v := bp.Palette.ExtendedColors["cursor"]; v != "" {
		colorRoles.Cursor = v
	}
	if v := bp.Palette.ExtendedColors["selection_foreground"]; v != "" {
		colorRoles.SelectionForeground = v
	}
	if v := bp.Palette.ExtendedColors["selection_background"]; v != "" {
		colorRoles.SelectionBackground = v
	}

	lightMode := bp.Palette.LightMode
	wallpaperPath := resolveWallpaperCLI(bp.Palette)

	writer := theme.NewWriter(templatesFS, "templates")
	state := &theme.ThemeState{
		Palette:          palette,
		WallpaperPath:    wallpaperPath,
		WallpaperBlur:    bp.Palette.WallpaperBlur,
		LightMode:        lightMode,
		ColorRoles:       colorRoles,
		ExtendedColors:   bp.Palette.ExtendedColors,
		NativeColors:     bp.Palette.NativeColors,
		AppOverrides:     bp.AppOverrides,
		AdditionalImages: bp.Palette.AdditionalImages,
		Source:           bp.Source,
		OtherMode:        bp.OtherMode,
		Look:             bp.Look,
	}

	settings := ApplySettings(bp.Source)
	fmt.Printf("Applying blueprint: %s\n", plainName(bp.Name))
	printBlueprintNotices(bp)
	// A wallpaper that was downloaded again is not gone.
	gone := slices.DeleteFunc(bp.MissingFiles(), func(path string) bool {
		return path == bp.Palette.Wallpaper && wallpaperPath != ""
	})
	if bp.Source != nil || bp.OtherMode != nil {
		DropGoneImages(state)
	}
	printPlanNotices(state, settings, applyThemeName, false, gone...)
	result, err := writer.ApplyTheme(state, settings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to apply blueprint: %s\n", plainText(err.Error()))
		return 1
	}

	printLines(ResultNotices(result))
	if result.Success {
		fmt.Printf("Applied blueprint: %s\n", plainName(bp.Name))
	}
	return 0
}

// DropGoneImages applies a blueprint without the pictures that are gone. The
// caller names them.
func DropGoneImages(state *theme.ThemeState) {
	gone := func(path string) bool { return !platform.FileExists(path) }
	state.AdditionalImages = slices.DeleteFunc(slices.Clone(state.AdditionalImages), gone)
	if other := state.OtherMode; other != nil {
		copied := *other
		copied.AdditionalImages = slices.DeleteFunc(slices.Clone(other.AdditionalImages), gone)
		if copied.WallpaperPath != "" && gone(copied.WallpaperPath) {
			copied.WallpaperPath, copied.WallpaperBlur = "", false
		}
		state.OtherMode = &copied
	}
}

// resolveWallpaperCLI returns a local wallpaper path from palette data. If the
// local path exists it is returned directly. Otherwise, if a URL is available,
// the wallpaper is downloaded.
func resolveWallpaperCLI(palette blueprint.PaletteData) string {
	if palette.Wallpaper != "" && platform.FileExists(palette.Wallpaper) {
		return palette.Wallpaper
	}
	if palette.WallpaperURL != "" {
		client := wallhaven.NewClient()
		localPath, err := client.DownloadFromURL(palette.WallpaperURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not download wallpaper from %s: %s\n", plainName(palette.WallpaperURL), plainText(err.Error()))
			return ""
		}
		fmt.Printf("Downloaded wallpaper: %s\n", plainName(localPath))
		return localPath
	}
	return ""
}
