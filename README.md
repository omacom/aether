# Aether — Omarchy Theme Studio & MCP Server

A native GPU-rendered Rust theme studio built with [Rune](https://github.com/anomalyco/rune) for crafting live Omarchy themes and collaborating with AI coding agents over MCP.

## What's here

- **Native Rune studio**: Achromatic Light and Dark studio rooms (`OKLCH C = 0`) that follow the active theme's mode so color judgment stays true. Theme color stays bounded to the live preview stage, swatch deck mat, DNA strips, instrument fields/tracks, and indicator lights.
- **Simultaneous live previews**: Desktop (real Hyprland border gradients, Waybar, Terminal, Neovim, btop, notifications), Terminal, and Neovim previews stay visible together with matched-geometry vitrine-to-hero switching, linked swatch hover, and click-to-select.
- **Perceptual OKLab/OKLCH instruments**:
  - **Drift Lab**: Constellation map on Tone (`L × C`) or Tint (`a × b`) planes with tethers, base ghosts, locked rings, relative flock drag, and live gradient sliders (`Lightness`, `Chroma`, `Hue`, `Surface spread`).
  - **Color Inspector**: GPU-shaded OKLCH `L × C` plane with sRGB gamut boundary and `4.5:1` / `3.0:1` iso-contrast contours (plus `HSV` mode), live hue strip, HEX/OKLCH/RGB inputs, 7 OKLCH harmony rotations, and recent colors.
- **Wallpaper Studio**: Frosted HUD and expandable tray with wallpaper switcher, proportional dominant-color bar, and 23 live extraction styles computed off the UI thread.
- **Variants A·B rail**: Pin snapshots locally or let AI agents push candidate palettes straight into the editor, compare with press-and-hold or `Space` hold-to-peek, and track mean `ΔE` drift.
- **Automatic draft persistence**: Unsaved palette edits, per-group shifts, locks, pinned variants, wallpaper selection, and app overrides are saved atomically in `$XDG_STATE_HOME/aether/` (`~/.local/state/aether/` by default) so restarting Aether restores your work. If `colors.toml` changes externally on disk, the fresh theme loads and your previous edits are preserved as an `Unsaved draft` variant.
- **Surgical `colors.toml` editing & per-app overrides**: Preserves comments, key ordering, native keys (`hyprland_active_border`), and hand-written app files while rendering managed overrides via Omarchy's templates.
- **Stdio MCP server (`aether mcp`)**: 17 tools over `~/.config/aether/editor.sock`.

## Build & Run

```bash
make build
./build/bin/aether                     # opens last/active Omarchy theme
./build/bin/aether --theme heavy-cream # opens a specific theme name or path
./build/bin/aether mcp                 # runs stdio MCP server
./build/bin/aether --help              # full CLI subcommand reference
```

## CLI

Every MCP capability is also available directly as a CLI subcommand (all support `--json`):

```bash
aether themes --own                    # list your symlinked Omarchy themes
aether open heavy-cream                # open theme in GUI (launches if closed)
aether status                          # live editor state, variants, and audit summary
aether set accent=#cc5500              # set semantic colors, --mode, or --native keys
aether shift --group surfaces -l 0.04  # shift a group or --keys in OKLab/OKLCH
aether variant push --name Warm accent=#aa4400 --select
aether variant select Original
aether lock accent && aether unlock accent
aether wallpaper ~/Wallpapers/bg.jpg
aether audit heavy-cream               # works headlessly on disk or live with --fix
aether override-apps                   # list supported per-app override templates
aether override kitty background=#0a0a0c
aether extract ~/Wallpapers/bg.jpg --mode sunset --light --headless --json
aether save --backup --apply           # surgical colors.toml save + Omarchy apply
aether preview                         # temporary desktop preview (--revert to restore)
aether reset --reload                  # reset shifts or reload from disk
```

## MCP Tools

| Tool | Purpose |
|---|---|
| `launch_editor` | Launch the GUI (optionally opening a theme) |
| `list_themes` | List installed Omarchy themes with resolved repo paths, taglines, and own/stock flags |
| `open_theme` | Open a theme by name, directory, or `colors.toml` path |
| `get_state` | Read live palette, per-group shifts, locks, variants, overrides, and audit |
| `set_colors` | Set specific semantic keys, `mode`, or `native_colors` |
| `shift_colors` | Perceptually shift a group or key list in OKLab/OKLCH |
| `reset_shifts` | Reset one/all group shifts or reload from disk |
| `push_variants` | Push named candidate palettes into the live Variants rail |
| `select_variant` | Switch the editor to a named variant |
| `set_locked` | Lock or unlock semantic keys against shifts/auto-fix |
| `set_wallpaper` | Switch the Desktop Preview background |
| `audit_palette` | Run contrast / dE / bluish / luminance audit (and optional `fix`) |
| `list_override_apps` | List apps supporting per-theme overrides and their template keys |
| `set_app_overrides` | Override specific palette keys for a single app |
| `extract_from_wallpaper` | Extract a full palette in one of 23 styles and add as a variant |
| `save_theme` | Surgically save `colors.toml` and managed overrides (optional archive backup & live apply) |
| `apply_preview` | Temporarily preview on Omarchy desktop or revert |

## Tests

```bash
make test
```
