# Omarchy Shell Plugins

Open Aether's wallpaper and blueprint selectors inside the native Omarchy 4.5 shell. The plugins inherit Omarchy colors, focus handling, and registry lifecycle while the `aether` CLI provides palettes and theme generation.

## Install

Package installs include the installer script:

```bash
aether-install-omarchy-plugins
```

From a source checkout:

```bash
make install-omarchy-plugins
```

The installer validates both plugin manifests, writes them to `~/.config/omarchy/plugins/`, and enables them when `omarchy-shell` is running. It refuses to overwrite a plugin folder that lacks Aether's ownership marker.

## Open

```bash
omarchy-shell shell toggle aether.wallpapers '{}'
omarchy-shell shell toggle aether.blueprints '{}'
```

Example Hyprland keybinds in `~/.config/hypr/bindings.conf`:

```conf
bind = SUPER ALT, W, exec, omarchy-shell shell toggle aether.wallpapers '{}'
bind = SUPER ALT, B, exec, omarchy-shell shell toggle aether.blueprints '{}'
```

## Wallpaper Selector

Browse local wallpapers, preview a Material palette, and apply a generated theme directly from the shell overlay.

| Key | Action |
| --- | --- |
| Left, Right, Tab, Shift+Tab | Navigate wallpapers |
| Enter | Generate and apply theme from the selected wallpaper |
| Ctrl+L | Toggle light extraction mode |
| Type | Filter by filename |
| Backspace | Edit filter |
| Esc, q | Close |

The plugin invokes:

```text
aether --list-wallpapers --json --with-previews
aether --extract-palette <path> --extract-mode material [--light-mode] --json
aether --generate <path> --extract-mode material [--light-mode]
```

## Blueprint Selector

Browse saved blueprints and apply one without opening the Aether window.

| Key | Action |
| --- | --- |
| Up, Down | Navigate blueprints |
| Page Up, Page Down | Jump 8 rows |
| Home, End | First or last blueprint |
| Enter | Apply selected blueprint |
| Type | Filter by name |
| Backspace | Edit filter |
| Esc, q | Close |

The plugin invokes `aether --list-blueprints --json` and `aether --apply-blueprint <name>`.

## Plugin Files

```text
~/.config/omarchy/plugins/
├── aether.wallpapers/
│   ├── manifest.json
│   ├── shell.qml
│   └── WallpaperSlider.qml
└── aether.blueprints/
    ├── manifest.json
    ├── shell.qml
    └── Blueprints.qml
```

To rescan and enable plugins manually:

```bash
omarchy-shell shell rescanPlugins
omarchy plugin enable aether.wallpapers
omarchy plugin enable aether.blueprints
```

## Troubleshooting

```bash
omarchy plugin list
omarchy plugin validate ~/.config/omarchy/plugins/aether.wallpapers
omarchy plugin validate ~/.config/omarchy/plugins/aether.blueprints
```

If a selector reports a failed command, confirm `aether --version` resolves to your installed build on `PATH`.
