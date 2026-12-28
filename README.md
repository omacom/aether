<p align="center">
  <img src="icon.png" alt="Aether Icon" width="256" height="256">
</p>

# Aether

Aether is a desktop theming application for [Omarchy](https://omarchy.org). Extract 16-color palettes from wallpapers, preview them on an Omarchy desktop, and apply cohesive themes across your system.

> **Requirement:** Aether requires Omarchy 4.5 or later. On any other system, Aether shows a blocking message and performs no action. To update Omarchy, run `omarchy-update`.

[![Aether 5 launch video: Create an Omarchy theme from a wallpaper](docs/screenshots/aether-launch.jpg)][launch-video]

**[Download the Aether 5 launch video][launch-video]** · 32 seconds · MP4 · 19 MB

[launch-video]: https://github.com/omacom/aether/releases/download/v5.0.0/aether-launch.mp4

## Screenshots

[![Aether editor with the Bright palette, theme colors, color inspector, and desktop preview](docs/screenshots/editor.png)](docs/screenshots/editor.png)

| Wallpapers | Image editor | Neovim in light mode |
| --- | --- | --- |
| [![Local wallpapers and a palette preview for the selected image](docs/screenshots/wallpapers.png)](docs/screenshots/wallpapers.png) | [![Split view of a wallpaper before and after the Dramatic preset](docs/screenshots/image-editor.png)](docs/screenshots/image-editor.png) | [![Neovim preview, colorscheme chooser, and app color overrides](docs/screenshots/neovim.png)](docs/screenshots/neovim.png) |

## Features

### Editor and Color Extraction

- First-launch onboarding with starter wallpapers, starter presets, and a `Skip` button
- Pure Go OKLab median-cut extraction with 23 extraction modes across Auto, Style, Color Theory, Mood, and Practical groups
- Dark and light base modes with automatic anchor swapping and readable dark selection defaults
- `Found in wallpaper` dominant-color strip and multi-image palette blending
- 16 ANSI colors and 14 theme colors, including the selection fill, selected text, and muted text
- Color inspector with OKLCH, HSL, and RGB sliders, a shade ramp, WCAG contrast checks, color locks, and a wallpaper eyedropper
- 12 non-destructive palette adjustment sliders, palette tone curve, 50-step undo and redo history, and live `Desktop`, `Terminal`, and `Neovim` previews styled after Omarchy

### Wallpapers and Image Editor

- Unified **Wallpapers** screen with `All`, `Wallhaven`, `GitHub`, `Local`, and `Favorites` sources
- Shared wallpaper cards with 16-color palette strips, hue filters, Wallhaven tags, and a details panel with a palette preview
- Full-page **Edit image** workspace with 19 built-in looks, custom looks, grouped sliders, RGB and per-channel tone curves, palette grading, crop ratios with `Match my monitor`, zoom controls, live `Palette impact`, and `Save as copy`
- Heavy-blur wallpaper toggle that keeps color extraction on the original image
- Export filtered favorites as a `.zip` archive with a `favorites.json` manifest

### Library and Omarchy Integration

- **Library** screen with `My blueprints`, `System themes`, and 374 bundled Base16 presets, plus search, direct `Apply` and `Edit`, and last-applied sorting
- 40 built-in color presets in the `Presets` tab of the Editor
- Native Omarchy theme bundles in `~/.config/omarchy/themes/` activated through `omarchy theme set`
- Per-app color overrides for supported Omarchy theme files, custom template overrides in `~/.config/aether/custom/`, and custom app folders with `post-apply.sh` scripts
- Export themes as Omarchy theme folders with optional direct install
- Headless CLI, Unix socket IPC remote control, `aether://` web links, and native Omarchy shell plugins

## Quick Start

### Install from AUR

```bash
yay -S aether
```

### Build from Source

```bash
sudo pacman -S go nodejs npm gtk4 webkitgtk-6.0

git clone https://github.com/omacom/aether.git
cd aether && make build
```

### Package-managed Installs

When `pacman` owns the `aether` binary, Aether disables self-updates. Running `aether upgrade` prints `omarchy-update` instead.

To set a custom package update command at build time, pass it with `-ldflags`:

```bash
make build LDFLAGS="-X 'aether/internal/update.packageUpdateCommand=omarchy-update'"
```

### Basic Usage

1. Choose a starter wallpaper or preset on first launch. To use the default palette, choose **Skip**.
2. To replace the wallpaper and palette, select an image in **Wallpapers**. Choose **Use and extract palette**.
3. Select a swatch in **Palette** or **Theme colors**. In compact windows, the **Color** tab opens automatically.
4. Check the result in **Preview**.
5. To save a copy in the Library, choose **Save blueprint** or press `Ctrl+S`.
6. To save a theme folder and update the desktop, choose **Apply theme**. For **Apply only**, press `Ctrl+Enter`.

When you drop an image on the open editor, Aether keeps the current palette. To replace it, choose **Extract from wallpaper** in **Extract**.

To choose a Neovim colorscheme, open **Editor → App color overrides → Neovim**. Custom Neovim colors take priority. To use a colorscheme again, choose **Reset Neovim**.

Aether does not set the icon theme. Omarchy 4.5.x sets `Yaru-blue`, and Omarchy 4.6 and later set `Adwaita`.

## CLI

```bash
aether --generate ~/wallpaper.jpg
aether --apply-blueprint "My Theme"
aether --list-blueprints
```

Run `aether --help` to list all commands and flags.

## Local Development

```bash
git clone https://github.com/omacom/aether.git
cd aether

cd frontend && npm ci && cd ..
make dev
make build
```

Prerequisites: Go 1.26+, Node.js 22.22.2+ or 24.15+ LTS, `gtk4`, and `webkitgtk-6.0`. The Makefile runs the pinned [Wails v3](https://v3.wails.io) CLI through `go run`, so you do not install it.

After you change an exported method of `App`, run `make bindings` and commit `frontend/bindings`.

### Verification

- Run `make test` for Go package tests.
- Run `go test -race ./...` to include root entry-point and golden bundle tests with the race detector.
- From `frontend/`, run `npm run check`, `npm test`, and `npm run build`. The frontend test suite uses mocked Wails calls and does not change your desktop.

## Documentation

| Guide | Description |
|-------|-------------|
| [Installation](docs/installation.md) | Requirements, AUR install, and building from source |
| [CLI Reference](docs/cli.md) | Headless commands, flags, and scripting examples |
| [Color Extraction](docs/color-extraction.md) | OKLab median-cut pipeline, 23 modes, and adjustments |
| [Base16 Schemes](docs/base16.md) | Bundled Base16 presets, YAML format, and color mapping |
| [Wallpaper Editor](docs/wallpaper-editor.md) | Full-page image editor, 19 looks, curves, and crop tools |
| [Wallhaven](docs/wallhaven.md) | Wallhaven search, resolution filters, tags, and API keys |
| [GitHub Source](docs/github-source.md) | Browse public GitHub repositories for wallpapers |
| [Favorites](docs/favorites.md) | Favorite wallpapers across sources and `.zip` archive export |
| [Blueprints](docs/blueprints.md) | Save, load, sort, and share full theme snapshots |
| [Custom Templates](docs/custom-templates.md) | Template syntax, variables, and format modifiers |
| [Custom Apps](docs/custom-apps.md) | Custom app folders, template overrides, and `post-apply.sh` |
| [theme.toml](docs/theme-toml.md) | Light and dark palettes, window settings, and what each Omarchy version gets |
| [File System](docs/filesystem.md) | XDG paths, caches, and Omarchy bundle layout |
| [Remote Control](docs/remote-control.md) | Unix socket IPC commands and AI tool integration |
| [Protocol Handler](docs/protocol-handler.md) | Register the `aether://` URL handler |
| [Web Handler](docs/web-handler.md) | `aether://apply` link parameters and security rules |
| [Omarchy Shell Plugins](docs/quickshell.md) | Native Omarchy wallpaper and blueprint selectors |
| [Translations](docs/translations.md) | The 50 Omarchy languages, catalogs, and how to fix a translation |
| [Troubleshooting](docs/troubleshooting.md) | Common setup and runtime fixes |

## Complementary Projects

- [omarchy-theme-hook](https://github.com/OldJobobo/thpm) extends Omarchy themes to extra applications.
- [waybar-themes](https://github.com/HANCORE-linux/waybar-themes) provides Waybar theme collections.

## Contributing

See [CLAUDE.md](CLAUDE.md) for codebase layout, conventions, and verification commands.

## License

MIT - Created by [Bjarne Overli](https://x.com/iamdothash)
