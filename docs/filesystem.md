# File System Layout

Aether stores its files in standard XDG directories and writes native theme bundles into Omarchy's user themes directory.

## Configuration (`~/.config/aether/`)

Persistent user settings, blueprints, custom templates, and IPC state:

```text
~/.config/aether/
├── blueprints/              # Saved theme blueprint JSON files
├── custom/                  # Template overrides and custom app folders
│   ├── colors.v4.toml       # Optional template override
│   └── appname/             # Custom app with config.json, template, post-apply.sh
├── theme/                   # Rendered custom app outputs and --generate --no-apply output
├── favorites.json           # Favorited wallpaper paths and URLs
├── settings.json            # Wallpaper folder and Neovim theme
├── tags.json                # User labels assigned to wallpapers
├── wallhaven.json           # Wallhaven API key and search filter settings
├── previous-omarchy-theme   # Last non-Aether Omarchy theme for Revert
├── aether.sock              # Active GUI IPC socket, mode 0600
└── aether.sock.pid          # PID of the running GUI instance
```

### Key Files

| File | Purpose |
|------|---------|
| `blueprints/*.json` | Saved themes with palette, wallpaper, adjustments, and overrides |
| `settings.json` | Wallpaper folder and Neovim theme |
| `wallhaven.json` | Wallhaven API key and filter preferences |
| `favorites.json` | Favorited local and remote wallpapers |
| `tags.json` | Custom wallpaper labels |

## Cache (`~/.cache/aether/`)

Temporary and regeneratable files:

```text
~/.cache/aether/
├── thumbnails/              # Local wallpaper thumbnails
├── previews/                # 800 px previews for the shell wallpaper selector
├── wallhaven-thumbs/        # Cached Wallhaven thumbnails
├── color-cache/             # Cached extracted palettes
├── blur/                    # Cached heavy-blur wallpaper variants
├── filtered/                # Wallpapers edited in Edit image
└── web-imports/             # Files downloaded by aether:// links and URL imports
```

You can delete `~/.cache/aether/` safely to free disk space.

## Data (`~/.local/share/aether/`)

Permanent user data and background rollback copies:

```text
~/.local/share/aether/
├── wallpapers/              # Downloaded Wallhaven and GitHub wallpapers
└── background-recovery/     # Temporary snapshots used if theme activation fails
```

## Omarchy Integration

Aether writes managed theme bundles into `~/.config/omarchy/themes/`:

```text
~/.config/omarchy/themes/aether/
├── .aether-managed
├── colors.toml
├── backgrounds/
├── preview.png
└── supported per-app override files
```

Named themes saved with **Save as new folder…** or `aether://apply?as_omarchy_theme=<name>` use the same bundle structure at `~/.config/omarchy/themes/<name>/`.

Theme activation runs through `omarchy theme set`. Omarchy owns `~/.local/state/omarchy/current/`, generates app configs, switches the background, reloads apps, and runs Omarchy theme hooks.

Optional shell plugins install into:

```text
~/.config/omarchy/plugins/aether.wallpapers/
~/.config/omarchy/plugins/aether.blueprints/
```

Aether replaces only theme and plugin folders that contain its ownership marker.

## Cleaning Up

- **Safe to delete:** `~/.cache/aether/`
- **Keep:** `~/.config/aether/blueprints/`, `~/.config/aether/custom/`, and `~/.local/share/aether/wallpapers/`

To reset all Aether configuration and cache:

```bash
rm -rf ~/.config/aether ~/.cache/aether ~/.local/share/aether
```
