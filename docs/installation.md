# Installation

## Requirements

- **Omarchy** 4.5 or later. Aether checks `omarchy version` at startup and accepts releases from `4.5.0`, patch release candidates from `4.5.1`, release candidates from `4.6`, and `omarchy-dev` builds from `r7474`. On any other system, Aether shows a blocking message and performs no action. To update Omarchy, run `omarchy-update`.
- Window settings and themes with both a light and a dark palette need an Omarchy that supports `theme.toml`. See [theme.toml](theme-toml.md).
- **gtk4** and **webkitgtk-6.0** for the GUI runtime.
- **Go** 1.26+ and **Node.js** 22.22.2+ or 24.15+ LTS when building from source.

## Upgrade from Aether 4

**Aether 5 requires Omarchy 4.5 or later.** To check your version, run `omarchy version`. If your version is older, run `omarchy-update` before you upgrade Aether.

For standalone Linux or Debian packages, use [Aether v4.33.0](https://github.com/omacom/aether/releases/tag/v4.33.0). This is the last release with standalone support and `.deb` files.

Omarchy now controls the desktop icon theme. Remove `--icon-theme` from your scripts. You can still load existing blueprints. Aether ignores their icon theme setting.

`aether --current-theme` now reads the active Omarchy theme from `~/.local/state/omarchy/current/theme/colors.toml`.

## Arch Linux AUR

```bash
yay -S aether
```

Or with `paru`:

```bash
paru -S aether
```

## Pre-built Binary

Download the Linux binary for your architecture from the [GitHub Releases](https://github.com/omacom/aether/releases) page:

```bash
wget https://github.com/omacom/aether/releases/latest/download/aether-linux-amd64
chmod +x aether-linux-amd64
sudo mv aether-linux-amd64 /usr/local/bin/aether
```

For `arm64`, download `aether-linux-arm64` instead.

## Build from Source

Install the build dependencies:

```bash
sudo pacman -S go nodejs npm gtk4 webkitgtk-6.0
```

Clone and build Aether:

```bash
git clone https://github.com/omacom/aether.git
cd aether
make build
```

`make build` writes the binary to `build/bin/aether`.

To install the binary, desktop entry, `aether://` URL handler, icon, and Omarchy shell plugins system-wide, run:

```bash
make install
```

## Omarchy Shell Selectors

Install the native Omarchy wallpaper and blueprint selectors after installing a package:

```bash
aether-install-omarchy-plugins
```

Source installs run this automatically during `make install`, or you can run `make install-omarchy-plugins`. See [Omarchy Shell Plugins](quickshell.md) for keybinds and controls.

## Verify Installation

```bash
aether --version
aether
```
