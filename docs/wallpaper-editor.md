# Wallpaper Editor

Edit your wallpaper with professional filters before extracting colors.

## Opening the Editor

1. Load a wallpaper in the **Editor** screen
2. Click **Edit image** in the wallpaper preview
3. The full-page image editor opens
4. Click the back button or press Esc to return to the **Editor** screen

## Source-preserving blur

Use `Heavy blur wallpaper` in the main wallpaper preview to select a blurred desktop variant.
The wallpaper editor and color extraction continue to use the original image.
Use `Remove blur` to select the original image again.

Blueprints store the source path and the blur choice.
Aether recreates the cached variant when needed.
Saved theme folders contain both the original image and the blurred variant.

## Wallpaper-only changes

On Omarchy, use `Set as wallpaper only` in the details panel of the **Wallpapers** screen to change the background.
This action preserves the active theme and its colors.
It requires Omarchy's public background command.

## Filter Categories

### Basic Adjustments

| Filter | Range | Description |
|--------|-------|-------------|
| Blur | 0-5px | Gaussian blur |
| Brightness | 50-150% | Overall lightness |
| Contrast | 50-150% | Color difference |
| Saturation | 0-150% | Color intensity |
| Hue Shift | 0-360° | Rotate color wheel |

### Effects

| Filter | Range | Description |
|--------|-------|-------------|
| Sepia | 0-100% | Vintage brown tone |
| Invert | 0-100% | Negative colors |

### Advanced

| Filter | Range | Description |
|--------|-------|-------------|
| Exposure | -100 to 100 | Camera exposure simulation |
| Sharpen | 0-100 | Edge enhancement |
| Vignette | 0-100% | Darken edges |
| Grain | 0-10 | Film grain overlay |
| Shadows | -100 to 100 | Shadow detail |
| Highlights | -100 to 100 | Highlight recovery |

### Color Tone

Add a color cast to your image:

1. Choose a preset color (Blue, Cyan, Green, etc.)
2. Or pick a custom color
3. Adjust intensity with the slider

## Looks

Select a look in the `Looks` panel to apply a set of filters in 1 click. `Original` removes all filters. This table describes 12 of the built-in looks:

| Look | Effect |
|--------|--------|
| Muted | Reduced saturation, slight blur |
| Dramatic | High contrast, deep shadows |
| Soft | Gentle blur, reduced contrast |
| Vintage | Sepia, faded look |
| Vibrant | Boosted saturation |
| Faded | Low contrast, lifted blacks |
| Cool | Blue tone, high contrast |
| Warm | Orange tone, soft glow |
| Cinematic | Teal shadows, warm highlights |
| Film | Grain, muted colors |
| Crisp | Sharpened, high contrast |
| Portrait | Soft skin tones, vignette |

## Preview

- **Real-time preview**: See changes as you adjust
- **Original and Split**: Select `Original` in the top bar to see the unedited image. Select `Split` to see the original and the edit side by side.
- **Hold the backslash key**: Hold `\` to see the original image. B or Space switches between the original and the edit.
- **Debounced updates**: 75ms delay for smooth performance

## Workflow

1. Adjust filters to your liking in the `Adjust` tab, or select a look in `Looks`
2. Click **Apply and re-extract** to save the edited wallpaper
3. Edited image saves to `~/.cache/aether/`
4. Color extraction runs on the edited version
5. Click the back button to discard changes
6. Click `Save as copy` to save the edited image as a new file

## Tips

- Start with a look, then fine-tune
- Use vignette to draw focus to center
- Grain adds texture to flat images
- Desaturate busy wallpapers for cleaner palettes
