# Base16 Color Schemes

Aether bundles 374 community [Base16](https://github.com/tinted-theming/schemes) schemes and also imports `.yaml` and `.yml` Base16 files from disk or from a public HTTPS URL.

## Bundled Base16 Presets

1. Open the **Library** screen from the navigation rail.
2. Select the `Base16 presets` tab.
3. Search by scheme name.
4. Click **Edit** to load the 16 colors into **Editor** without changing your desktop, or click **Apply** to load and apply them at once.

Using a bundled preset writes no blueprint file until you save one explicitly. A preset from **Library** starts a new theme with one palette and no window settings.

## Importing a Base16 File

### From the GUI

1. Open **Library** and click **Import** in the top bar, or open `More actions` in **Editor** and choose **Import**.
2. Select **Base16 (.yaml)**.
3. Choose a `.yaml` or `.yml` file.

Importing a file changes the colors of the palette on screen. A second palette and window settings stay. See [theme.toml](theme-toml.md).

### From the CLI

```bash
# Import and apply a Base16 file
aether --import-base16 /path/to/scheme.yaml

# Import from a URL with a wallpaper and light mode
aether --import-base16 https://raw.githubusercontent.com/tinted-theming/schemes/spec-0.11/base16/nord.yaml \
  --wallpaper ~/wallpaper.jpg --light-mode
```

## File Format

Base16 YAML files define 16 hex colors from `base00` through `base0F`:

```yaml
scheme: "Dracula"
author: "Mike Barkmin"
base00: "282a36"
base01: "3a3c4e"
base02: "4d4f68"
base03: "626483"
base04: "62d6e8"
base05: "e9e9f4"
base06: "f1f2f8"
base07: "f7f7fb"
base08: "ea51b2"
base09: "b45bcf"
base0A: "00f769"
base0B: "ebff87"
base0C: "a1efe4"
base0D: "62d6e8"
base0E: "b45bcf"
base0F: "00f769"
```

The parser accepts values with or without a `#` prefix, single or double quotes, full-line comments, and inline comments.

A `variant: "light"` or `variant: "dark"` line sets the mode of the theme. Without it, a scheme with a bright `base00` becomes a light theme.

## ANSI Color Mapping

Aether maps Base16 keys to the 16 ANSI slots following `base16-shell`:

| ANSI Slot | Base16 Key |
|-----------|------------|
| 0 Background | `base00` |
| 1 Red | `base08` |
| 2 Green | `base0B` |
| 3 Yellow | `base0A` |
| 4 Blue | `base0D` |
| 5 Magenta | `base0E` |
| 6 Cyan | `base0C` |
| 7 Foreground | `base05` |
| 8 Bright Black | `base03` |
| 9 Bright Red | `base08` |
| 10 Bright Green | `base0B` |
| 11 Bright Yellow | `base0A` |
| 12 Bright Blue | `base0D` |
| 13 Bright Magenta | `base0E` |
| 14 Bright Cyan | `base0C` |
| 15 Bright White | `base07` |

## Derived Extended Roles

When generating Omarchy `colors.toml` from a Base16 scheme:

| Role | Default Value |
|------|---------------|
| `accent` | Slot 4 Blue |
| `cursor` | Slot 7 Foreground |
| `selection` | Lightened background in dark mode, darkened background in light mode |
| `selection_foreground` | Derived `bright_foreground` in dark mode, `foreground` in light mode |

To pin a shade, edit its value in **Theme colors**. To restore the automatic value, choose **Reset to auto**.

## Troubleshooting

- **Not enough colors found:** Confirm the file includes at least 8 valid `base00` to `base0F` hex keys.
- **Invalid hex color:** All palette entries must be 3-digit or 6-digit hex colors.
