package blueprint

import (
	"fmt"

	"aether/internal/color"
	"aether/internal/omarchy"
)

func validateBlueprint(bp *Blueprint) error {
	if bp == nil {
		return fmt.Errorf("blueprint is empty")
	}
	if bp.Palette.WallpaperBlur && bp.Palette.Wallpaper == "" && bp.Palette.WallpaperURL == "" {
		return fmt.Errorf("wallpaper blur requires a source image")
	}
	if len(bp.Palette.Colors) < 16 {
		return fmt.Errorf("palette has %d colors; want at least 16", len(bp.Palette.Colors))
	}
	for i, value := range bp.Palette.Colors {
		if !color.IsHexColor(value) {
			return fmt.Errorf("palette color %d is not a hex color", i)
		}
	}
	for key, value := range bp.Palette.ExtendedColors {
		if value != "" && !color.IsHexColor(value) {
			return fmt.Errorf("extended color %q is not a hex color", key)
		}
	}
	if err := omarchy.ValidateNativeColors(bp.Palette.NativeColors); err != nil {
		return err
	}
	if err := validateOtherMode(bp); err != nil {
		return err
	}
	for app, overrides := range bp.AppOverrides {
		for key, value := range overrides {
			if value != "" && !color.IsHexColor(value) {
				return fmt.Errorf("%s override %q is not a hex color", app, key)
			}
		}
	}
	for _, index := range bp.Palette.LockedColors {
		if index < 0 || index >= 16 {
			return fmt.Errorf("locked color index %d is out of range", index)
		}
	}
	return nil
}

func validateOtherMode(bp *Blueprint) error {
	other := bp.OtherMode
	if other == nil {
		return nil
	}
	if len(other.Palette) != 16 {
		return fmt.Errorf("other palette has %d colors; want 16", len(other.Palette))
	}
	for _, colors := range [][]string{other.Palette, other.BasePalette} {
		for i, value := range colors {
			if !color.IsHexColor(value) {
				return fmt.Errorf("other palette color %d is not a hex color", i)
			}
		}
	}
	for key, value := range other.ExtendedColors {
		if value != "" && !color.IsHexColor(value) {
			return fmt.Errorf("other extended color %q is not a hex color", key)
		}
	}
	return omarchy.ValidateNativeColors(other.NativeColors)
}
