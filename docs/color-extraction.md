# Color Extraction

Aether uses a pure Go OKLab median-cut pipeline to extract a 16-color ANSI palette from any supported still image.

## How Extraction Works

1. **Decode and resample:** Aether checks the image dimensions and scales the image with Catmull-Rom interpolation to preserve small vivid highlights. Transparent pixels with alpha below 128 are skipped.
2. **OKLab median-cut:** Sampled pixels convert to OKLab, chromatic pixels receive a salience boost, and median-cut splits clusters along the longest axis to find dominant colors.
3. **Palette mode:** Aether passes the dominant colors and pixel coverage weights to the selected extraction mode.
4. **Readability pass:** `NormalizeBrightness` adjusts foreground and accent slots for legibility against the background.
5. **Caching:** Results cache in `~/.cache/aether/color-cache/` keyed by image path, modification time, light or dark mode, and extraction mode.

## Extraction Modes

The `Extract` tab in the left panel shows 8 quick cards. Click **All 23** to browse all 23 modes grouped by purpose:

| Group | Modes |
|-------|-------|
| Auto | `normal` |
| Style | `pastel`, `muted`, `bright`, `colorful`, `material` |
| Color Theory | `monochromatic`, `analogous`, `complementary`, `triadic`, `split-complementary`, `tetradic` |
| Mood | `fire`, `ocean`, `forest`, `earthtone`, `neon`, `sunset`, `vaporwave`, `midnight`, `aurora` |
| Practical | `high-contrast`, `duotone` |

In `normal` mode, Aether detects whether the wallpaper is monochrome or chromatic and picks the matching generator automatically.

## Base Mode and ANSI Slots

Select `Dark` or `Light` under **Base** in the `Extract` tab to swap light and dark anchors:

| Slot | Role | Omarchy `colors.toml` Key |
|------|------|---------------------------|
| 0 | Background | `background` |
| 1 to 6 | Red, Green, Yellow, Blue, Magenta, Cyan | `red` to `cyan` |
| 7 | Foreground | `foreground` |
| 8 | Dimmed text and comments | `muted` |
| 9 to 14 | Bright Red to Bright Cyan | `bright_red` to `bright_cyan` |
| 15 | Bright White | Derived `bright_foreground` is written to `colors.toml` |

On untouched themes, Aether derives a surface shade for `selection` and pairs `selection_foreground` with `bright_foreground` on dark themes and `foreground` on light themes, so selected text stays readable in terminals.

## Found in Wallpaper and Multi-Image Blending

- **Found in wallpaper:** The `Extract` tab shows up to 6 dominant colors from the active image with their real pixel coverage weights.
- **Additional images:** Add extra images in the **Editor** or from **Wallpapers**, then click **Extract all** on the wallpaper hero to sample pixels across all selected images together.

## Adjustments and Locking

Open the `Adjust` tab in the left panel to tune all 16 colors non-destructively. Primary sliders show directly, and extra controls live under **Fine-tune**:

| Slider | Range | Effect |
|--------|-------|--------|
| Vibrance | -50 to +50 | Boosts muted colors without clipping vivid ones |
| Saturation | -100 to +100 | Scales chroma across the palette |
| Contrast | -30 to +30 | Expands or compresses lightness contrast |
| Brightness | -30 to +30 | Shifts overall lightness |
| Shadows | -50 to +50 | Shifts dark tones |
| Highlights | -50 to +50 | Shifts bright tones |
| Gamma | 0.5 to 2.0 | Applies a non-linear tonal curve |
| Black point | -30 to +30 | Raises or lowers the black floor |
| White point | -30 to +30 | Raises or lowers the white ceiling |
| Hue shift | -180 to +180 | Rotates hues around the color wheel |
| Temperature | -50 to +50 | Shifts warm or cool |
| Tint | -50 to +50 | Shifts green or magenta |

Additional editing controls:

- To keep a color during adjustments and extraction, select its swatch and choose **Lock** in the inspector.
- Shift-click swatches to limit adjustments to selected colors only.
- Use **Accessibility** in **Adjust** to check the seven text colors against the background.
- The inspector checks the background against the foreground. It checks selected text against the selection fill.
- Click **Reset adjustments** to return all sliders to defaults.
