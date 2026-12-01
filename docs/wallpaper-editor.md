# Wallpaper Editor

Edit, crop, grade, and save copies of your wallpaper in the full-page **Edit image** workspace before extracting colors.

## Opening the Editor

1. Load a wallpaper in the **Editor** screen.
2. Click **Edit image** on the wallpaper hero.
3. Click **Editor** in the top-left corner or press `Esc` to return.

## Source-preserving Blur

Use the water-drop **Heavy blur wallpaper** button on the wallpaper hero to apply a blurred desktop background while color extraction and **Edit image** continue using the original file. Click it again to remove the blur.

Blueprints store the original path and blur flag. Saved theme folders keep both the original image and the blurred copy.

## Wallpaper-only Changes

To change only the desktop background without altering your active Omarchy colors, select a wallpaper on the **Wallpapers** screen and click **Set as wallpaper only** in the details panel.

## Workspace Layout

- **Left panel (`Looks`):** Browse 19 built-in looks plus your own saved custom looks. Import, export, or save looks from the panel header menu.
- **Center canvas:** Preview edits live with zoom controls (`-`, `Fit` or percentage, `+`), `Edited`, `Split`, and `Original` view buttons in the top bar, and a live **Palette impact** before-and-after strip below the canvas.
- **Right panel (`Adjust` and `Crop`):** Auto enhance, overall `Strength`, RGB and per-channel tone curves, 4 slider groups, `Palette grade`, and crop or resize tools.

## Looks

Select any look in the `Looks` panel to apply its filter stack in one click. Select `Original` or click **Reset all** to clear every filter.

Built-in looks:

| Look | Character |
|------|-----------|
| Original | No filters applied |
| Muted | Reduced saturation and slightly darker exposure |
| Dramatic | High contrast with boosted saturation |
| Soft | Slightly lifted brightness and softer contrast |
| Vintage | Warm sepia tint with reduced saturation |
| Vibrant | Boosted saturation, contrast, and brightness |
| Faded | Lifted exposure with lower contrast and saturation |
| Cool | Cool hue shift with slight contrast boost |
| Warm | Warm hue shift with slight contrast boost |
| Cinematic | Higher contrast, lifted shadows, softer highlights, vignette |
| Film | Subtle grain, sepia, and vignette |
| Crisp | Sharpened detail with higher contrast |
| Portrait | Gentle lifted shadows, softened contrast, vignette |
| Golden Hour | Warm temperature, lifted brightness, slight fade |
| Nordic | Cool temperature, crisp clarity, muted saturation, fade |
| Retro | Strong fade, film grain, sepia, higher contrast |
| Poster | Posterized color bands with strong contrast and saturation |
| Dreamy | Soft blur, lifted brightness, fade |
| Noir | Monochrome high contrast with grain and vignette |

## Auto Enhance, Strength, and Curves

- **Auto enhance:** Click `Levels`, `Contrast`, or `White Bal.` for one-click tonal or color balance adjustments. Each click is one undo step.
- **Strength:** Scales all tonal and color adjustments from `0` to `100`.
- **Curve:** Switch between `RGB`, `R`, `G`, and `B` channels. Click the curve to add a point, drag to move it, or use arrow keys to nudge the selected point.

## Adjust Groups

`Light` and `Color` start open. `Detail` and `Effects` open automatically when any slider in them changes. Click a slider value to reset that slider to default.

### Light

| Control | Range |
|---------|-------|
| Exposure | -100 to 100 |
| Brightness | 0 to 200 |
| Contrast | 0 to 200 |
| Highlights | -100 to 100 |
| Shadows | -100 to 100 |

### Color

| Control | Range |
|---------|-------|
| Saturation | 0 to 200 |
| Temperature | -100 to 100 |
| Tint | -100 to 100 |
| Hue Shift | 0 to 360 |
| Fade | 0 to 100 |

### Detail

| Control | Range |
|---------|-------|
| Blur | 0 to 100 |
| Sharpen | 0 to 100 |
| Clarity | 0 to 100 |
| Grain | 0 to 10 |
| Vignette | 0 to 100 |
| Color Noise | 0 to 100 |

### Effects

| Control | Range |
|---------|-------|
| Sepia | 0 to 100 |
| Posterize | 0 to 10 |
| Pixelate | 0 to 100 |
| Oil Paint | 0 to 10 |
| Invert | 0 to 100 |

### Palette Grade

Pick up to 4 colors from the active theme palette to build a luminance tone ramp from shadows to highlights, then set `Strength` from `0` to `100`. Values up to 50 tint the image; values from 60 upward grade the image strongly into the palette while preserving luminance.

## Crop and Transform

Switch the right panel to `Crop` to crop, rotate, flip, or resize:

- Aspect ratios: `Free`, `1:1`, `16:9`, `21:9`, `4:3`, `3:2`, `9:16`, `3:4`, `2:3`, and `Match my monitor` when Omarchy reports your display size.
- Rotate left or right, flip horizontally or vertically, and set target output dimensions.

## Compare and Save

- Hold `\` to peek at the unedited image, or switch between `Edited`, `Split`, and `Original` in the top bar.
- Click **Save as copy** to export the edited image through the native save dialog without changing the current wallpaper or leaving the page.
- Click **Apply and re-extract** or press `Ctrl+Enter` to save the edited image to `~/.cache/aether/filtered/`, return to **Editor**, and re-extract the palette from the edited image.
