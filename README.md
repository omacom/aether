# Aether Editor

A stripped-down fork of [`omacom/aether`](https://github.com/omacom/aether) focused purely on live Omarchy theme palette editing and AI-agent collaboration over MCP.

Everything outside the editor has been removed — see [REMOVED.md](REMOVED.md) for the full list.

## What's here

- **Direct `colors.toml` editing**: Open any Omarchy theme by name (including symlinked git repos like `~/.config/omarchy/themes/heavy-cream`) or folder path, edit live, and save surgically back to `colors.toml` without touching comments, native keys (`hyprland_active_border`), `DESIGN.md`, or custom app files.
- **2D OKLab/OKLCH Drift Pad & group shifts**: Target `All`, `Surfaces`, `Text`, `UI`, or `ANSI` independently. Drag on the `Tone` (`L × C`) or `Tint` (`a × b`) plane, adjust `Lightness`, `Chroma`, `Hue`, or `Surface spread`, and bake or reset per group.
- **Variants / A·B compare strip**: Pin snapshots locally or have an agent push candidate palettes (`W1`, `W2`, `+50%`) straight into the editor so you can compare them in the live layered Desktop/Terminal/Neovim preview and drag from whichever one feels closest.
- **Live palette audit**: WCAG contrast ratios against `background`, foreground luminance %, CIELAB `dE76` close-pair warnings, bluish channel flags, surface layer deltas, and one-click contrast repair.
- **Stdio MCP server (`aether mcp`)**: Lets AI agents inspect live state, open themes, shift color groups, push candidate variants, audit/fix contrast, preview on the desktop, and save `colors.toml` over `~/.config/aether/editor.sock`.

## Build & Run

```bash
make build
./build/bin/aether                     # opens active Omarchy theme
./build/bin/aether --theme heavy-cream # opens a specific theme or path
./build/bin/aether mcp                 # runs stdio MCP server
```

## MCP Tools

| Tool | Purpose |
|---|---|
| `launch_editor` | Launch the GUI (optionally opening a theme) |
| `list_themes` | List installed Omarchy themes with resolved repo paths |
| `open_theme` | Open a theme by name, directory, or `colors.toml` path |
| `get_state` | Read live palette, per-group shifts, locks, variants, and audit |
| `set_colors` | Set specific semantic keys, `mode`, or `native_colors` |
| `shift_colors` | Perceptually shift a group or key list in OKLab/OKLCH |
| `reset_shifts` | Reset one/all group shifts or reload from disk |
| `push_variants` | Push named candidate palettes into the live Variants strip |
| `select_variant` | Switch the editor to a named variant |
| `set_locked` | Lock or unlock semantic keys against shifts/auto-fix |
| `set_wallpaper` | Switch the Desktop Preview background |
| `audit_palette` | Run contrast / dE / bluish / luminance audit (and optional `fix`) |
| `save_theme` | Surgically save `colors.toml` (optional archive backup & live apply) |
| `apply_preview` | Temporarily preview on Omarchy desktop or revert |

## Tests

```bash
make test
```
