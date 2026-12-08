# Aether

A theme studio for [Omarchy](https://omarchy.org) 4.5 or later. Open any Omarchy theme, tune its colors while you watch them on a live desktop and in each app, and save straight back to the theme's `colors.toml`. AI agents can drive the same editor through the CLI or MCP.

Aether is a native Rust app rendered on the GPU with [Rune](https://github.com/anomalyco/rune).

![The Aether studio editing Heavy Cream](docs/images/studio.png)

## The studio

- **Live preview**: a desktop mock (Hyprland borders, Waybar, terminal, Neovim, btop, a notification) on the theme's wallpaper. The tiles under it switch the preview to one app: Alacritty, btop, Chromium, Foot, Ghostty, Kitty, Neovim or VS Code. Each app has its own preview, built from Omarchy's template for that app.
- **Colors**: every key in the theme, grouped as Surfaces, UI, Text and ANSI. Text colors show their contrast on the background. Colors the selected app doesn't use are dimmed.
- **Selected color**:
  - a full-spectrum RGB picker (the default), plus HSV and OKLCH;
  - 4.5:1 and 3:1 contrast lines drawn on the picker;
  - HEX, OKLCH and RGB fields;
  - Contrast, Shades, Harmony and Recent sections.
- **Shift**: moves a whole group (All, Surfaces, Text, UI or ANSI) in OKLab.
  - Drag the Tone (lightness × chroma) or Tint (hue) pad, or use the Lightness, Chroma, Hue and Surface spread sliders.
  - Locked colors stay put.
  - Bake makes the shift part of the palette; Reset undoes it.
- **From wallpaper**:
  - pick a theme wallpaper or browse for any image;
  - click one of its dominant colors to set the selected key;
  - or build a whole palette in one of 23 styles (Balanced, Harmony and Mood families).
- **Only {App}**: with an app tile selected, this switch under the colors sends every edit, Shift and From wallpaper to that app's own overrides instead of the theme. Apps the theme ships its own hand-written config for are left alone.
- **Variants**: the row above the preview holds the original palette, pinned snapshots, wallpaper palettes and palettes pushed by agents. Hold one, or hold `Space`, to compare it with the current palette. Each variant shows how far it drifts from the original (mean ΔE).
- **Audit**: the bottom-left card counts low-contrast, too-similar and bluish colors, and Fix repairs them.
- **Studio colors**: the studio itself follows your active Omarchy theme's colors and light/dark mode. The sun/moon toggle sets the mode of the theme you're editing, not the studio's.

### Saving

- **Save** writes only the keys you changed to `colors.toml`, keeping its comments and key order, plus any per-app overrides.
- **Save & Apply** also switches Omarchy to the theme.
- **Live** applies edits to your desktop as you make them, and puts it back when you turn Live off.
- Hand-written app config files are never overwritten.

Unsaved edits, shifts, locks, variants and overrides are kept as you go in `~/.local/state/aether/`, so closing Aether loses nothing. If `colors.toml` changes on disk, Aether loads the new file and keeps your edits as an `Unsaved draft` variant.

## Install

Aether needs Omarchy 4.5 or later, a Vulkan-capable GPU, and a stable Rust toolchain to build.

```bash
make build      # release build in build/bin/aether
make install    # binary, desktop entry and icon under /usr/local
```

See [docs/installation.md](docs/installation.md) for details and [docs/troubleshooting.md](docs/troubleshooting.md) if it doesn't start.

## Run

```bash
aether                          # open the last or active Omarchy theme
aether --theme heavy-cream      # open a theme by name or path
aether --help                   # every command
```

## CLI

Everything the studio does can also be done from the command line, against the running editor or, for `audit` and `extract`, headlessly. Every command takes `--json`.

```bash
aether themes --own                    # list your own Omarchy themes
aether open heavy-cream                # open a theme (launches the studio if needed)
aether status                          # live palette, shifts, variants and audit
aether set accent=#cc5500              # set colors, --mode, or --native keys
aether shift --group surfaces --lightness 0.04
aether variant push --name Warm accent=#aa4400 --select
aether variant select Original
aether lock accent && aether unlock accent
aether wallpaper ~/Wallpapers/bg.jpg
aether audit heavy-cream --fix
aether override-apps                   # apps that take per-theme overrides
aether override kitty background=#0a0a0c
aether extract ~/Wallpapers/bg.jpg --mode sunset --light --headless
aether save --backup --apply
aether preview --revert
```

## MCP server

`aether mcp` runs a stdio MCP server with 17 tools. It talks to the running studio over `~/.config/aether/editor.sock`, so an agent's edits show up live and can be compared as variants.

| Tool | Purpose |
|---|---|
| `launch_editor` | Launch the studio, optionally opening a theme |
| `list_themes` | List installed Omarchy themes with paths, taglines and own/stock flags |
| `open_theme` | Open a theme by name, folder or `colors.toml` path |
| `get_state` | Read the live palette, shifts, locks, variants, overrides and audit |
| `set_colors` | Set colors, `mode` or native keys |
| `shift_colors` | Shift a group or a list of keys in OKLab/OKLCH |
| `reset_shifts` | Reset one or all group shifts, or reload from disk |
| `push_variants` | Push named candidate palettes into the variants row |
| `select_variant` | Switch to a named variant |
| `set_locked` | Lock or unlock keys against shifts and contrast fixes |
| `set_wallpaper` | Switch the preview wallpaper |
| `audit_palette` | Audit contrast, ΔE, bluish keys and surface steps, optionally fixing them |
| `list_override_apps` | List apps that take per-theme overrides and the keys they use |
| `set_app_overrides` | Override colors for one app |
| `extract_from_wallpaper` | Build a palette from a wallpaper in one of 23 styles and add it as a variant |
| `save_theme` | Save `colors.toml` and overrides, with optional backup and apply |
| `apply_preview` | Preview on the Omarchy desktop, or revert |

Setup for agents is in [docs/remote-control.md](docs/remote-control.md). Files Aether reads and writes are listed in [docs/filesystem.md](docs/filesystem.md).

## Development

```text
crates/aether-core   backend with no GUI: color math, extraction, Omarchy themes, editor state, IPC, MCP
crates/aether-app    the Rune studio and the `aether` binary
assets/apps          app logos embedded at build time
```

```bash
make dev        # run a debug build
make test       # cargo test + clippy with warnings denied
```

The studio renders headlessly from built-in scenes, which is how UI changes are checked:

```bash
./target/debug/aether --list-scenes
./target/debug/aether --scene heavy-cream --snap /tmp/heavy-cream.png --size 1280x820 --scale 2 --settle
```

## License

MIT
