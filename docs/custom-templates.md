# Custom Templates

Override supported Aether templates or add templates for extra applications in `~/.config/aether/custom/`.

## Quick Start

```bash
mkdir -p ~/.config/aether/custom
```

Aether checks `~/.config/aether/custom/` before using its embedded templates. On Omarchy, custom template overrides affect the bundle only for the filenames listed in [Template overrides on Omarchy](custom-apps.md#template-overrides-on-omarchy). Omarchy ignores app files in a theme that has a [theme.toml](theme-toml.md).

## Template Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `{background}`, `{bg}` | Primary background color | `#1e1e2e` |
| `{foreground}`, `{fg}` | Primary text color | `#cdd6f4` |
| `{color0}` to `{color15}` | ANSI 16-color slots | `#45475a` |
| `{black}`, `{red}`, `{green}`, `{yellow}`, `{blue}`, `{magenta}`, `{cyan}`, `{white}` | Normal ANSI names | `#f38ba8` |
| `{bright_black}` to `{bright_white}` | Bright ANSI names | `#ff6b8f` |
| `{accent}` | Accent color | `#89b4fa` |
| `{cursor}` | Cursor color | `#cdd6f4` |
| `{selection}` | Selection fill surface | `#353543` |
| `{selection_foreground}` | Selected text color | `#e3e6f4` |
| `{selection_background}` | Selection background | `#353543` |
| `{selection_tint}` | Selection color to use with transparency | `#cdd6f4` |
| `{editor_selection_foreground}` | Selected text over `{selection_tint}60` on the editor background | `#e3e6f4` |
| `{muted}` | Dimmed text, defaults to `bright_black` | `#585b70` |
| `{dark_bg}`, `{darker_bg}`, `{lighter_bg}` | Derived background shades | `#161622` |
| `{dark_fg}`, `{light_fg}`, `{bright_fg}` | Derived foreground shades | `#e3e6f4` |
| `{orange}`, `{brown}` | Derived warm accents | `#f59eb6` |
| `{mode}`, `{theme_type}` | Active theme mode | `dark` or `light` |

## Format Modifiers

| Modifier | Output | Example |
|----------|--------|---------|
| `{color.strip}` | Hex without `#` | `1e1e2e` |
| `{color.rgb}` | Comma-separated decimal RGB | `30,30,46` |
| `{color.rgbs}` | Space-separated decimal RGB | `30 30 46` |
| `{color.rgba}` | CSS `rgba` with alpha `1.0` | `rgba(30, 30, 46, 1.0)` |
| `{color.rgba:0.5}` | CSS `rgba` with custom alpha | `rgba(30, 30, 46, 0.5)` |
| `{color.yaru}` | Closest Ubuntu Yaru color name | `Yaru-blue` |

## Custom App with Symlinking

For apps that Omarchy does not theme directly, create a folder in `~/.config/aether/custom/`:

```text
~/.config/aether/custom/myapp/
├── config.json      # Required
├── theme.conf       # Template file
└── post-apply.sh    # Optional script
```

### `config.json`

```json
{
  "template": "theme.conf",
  "destination": "~/.config/myapp/colors.conf"
}
```

Aether writes the rendered template to `~/.config/aether/theme/<app>-<template>` and creates the `destination` symlink pointing to that file. Aether never overwrites an existing regular file at `destination`.

### `post-apply.sh`

Optional. Aether starts `post-apply.sh` with `bash` after `omarchy theme set` exits with code `0`. It does not run when the Omarchy apply fails.

```bash
#!/bin/bash
pkill -USR1 myapp
```

## Example: Cava

See [examples/custom/apps/cava/](../examples/custom/apps/cava/) for a complete example, and [Custom Apps](custom-apps.md) for the full reference.
