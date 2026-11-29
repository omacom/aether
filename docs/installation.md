# Installation

## Requirements

- **Go** 1.25+
- **webkit2gtk** (GUI runtime)
- **Node.js** 18+ (build only)

## Arch Linux (AUR)

```bash
yay -S aether
# or
paru -S aether
```

## Debian / Ubuntu

Download the `.deb` package from the [latest release](https://github.com/omacom/aether/releases/latest):

```bash
sudo dpkg -i aether_*.deb
sudo apt-get install -f
```

The `.deb` package includes the `aether` binary and pulls in required runtime dependencies automatically.

## Omarchy Shell Selectors

On Omarchy, install the native wallpaper and blueprint selectors after installing Aether:

```bash
aether-install-omarchy-plugins
```

Source builds install them automatically with `make install`, or separately with `make install-omarchy-plugins`. See [Omarchy shell plugins](quickshell.md) for keybinds and controls.

## Build from Source

### Arch Linux

```bash
sudo pacman -S go webkit2gtk
```

### Debian / Ubuntu

```bash
sudo apt install golang libgtk-3-dev libwebkit2gtk-4.1-dev nodejs npm pkg-config
```

> **Note:** Debian Bookworm and Ubuntu 22.04+ ship only `webkit2gtk-4.1`. The build system handles this automatically via the `-tags webkit2_41` flag, so no manual workaround is needed.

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
