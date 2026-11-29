# Installation

## Requirements

- **Omarchy** 4.5 or later. On any other system, Aether shows a blocking message and does nothing else. To update Omarchy, run `omarchy-update`.
- **Go** 1.25+
- **webkit2gtk** (GUI runtime)
- **Node.js** 18+ (build only)

## Arch Linux (AUR)

```bash
yay -S aether
# or
paru -S aether
```

## Omarchy Shell Selectors

Install the native wallpaper and blueprint selectors after installing Aether:

```bash
aether-install-omarchy-plugins
```

Source builds install them automatically with `make install`, or separately with `make install-omarchy-plugins`. See [Omarchy shell plugins](quickshell.md) for keybinds and controls.

## Build from Source

```bash
sudo pacman -S go webkit2gtk
```

### Build

```bash
git clone https://github.com/omacom/aether.git
cd aether && make build
```

This builds `aether` to `build/bin/`.

## Desktop Entry (Optional)

```bash
cp li.oever.aether.desktop ~/.local/share/applications/
```

## Verify Installation

```bash
./build/bin/aether
```
