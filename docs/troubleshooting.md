# Troubleshooting

## Blocking Window: Aether Needs Omarchy 4.5 or Later

Aether runs `omarchy version` once at startup and requires Omarchy 4.5.0 or later, patch release candidates from 4.5.1, release candidates from 4.6, or `omarchy-dev` builds from `r7474`.

1. Check what Omarchy reports:

```bash
omarchy version
```

2. Update Omarchy and restart Aether:

```bash
omarchy-update
```

## App Does Not Start

```bash
# Confirm GTK 4 and WebKitGTK 6.0 are installed
sudo pacman -S gtk4 webkitgtk-6.0

# Run from a terminal to inspect errors
aether
```

If Aether reports that an instance is already running after a crash, check `~/.config/aether/aether.sock` and remove stale socket files if no `aether` process exists.

## Wallhaven Does Not Load

- Check your network connection.
- Anonymous requests are limited to 45 requests per minute.
- Add your API key in **Wallpapers** under `Wallhaven` inside the `Purity` filter chip.
- Clear cached Wallhaven thumbnails:

```bash
rm -rf ~/.cache/aether/wallhaven-thumbs
```

## Theme Does Not Apply

1. Check `~/.config/omarchy/themes/aether/` for `.aether-managed` and `colors.toml`.
2. Check the active Omarchy theme with `cat ~/.local/state/omarchy/current/theme.name`.
3. Run `omarchy theme set aether` directly in a terminal and inspect any error output.

## Custom App Symlink Error

Aether refuses to replace an existing regular file at a custom app `destination` path. Move or back up the existing file at that path, then apply again so Aether can create the symlink.

## Shell Selector Does Not Open

```bash
omarchy plugin list
omarchy-shell shell rescanPlugins
omarchy plugin enable aether.wallpapers
omarchy plugin enable aether.blueprints
```

Reinstall missing plugins with `aether-install-omarchy-plugins`.

## Extracted Colors Look Off

- Try another mode in the `Extract` tab or run `aether --generate wallpaper.jpg --extract-mode material`.
- Switch `Base` between `Dark` and `Light` in the `Extract` tab.
- Fine-tune the palette in the `Adjust` tab or edit individual slots in the right inspector.
