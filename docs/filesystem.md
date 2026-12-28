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
└── aether.sock              # Active GUI IPC socket, mode 0600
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
├── background-recovery/     # Temporary snapshots used if theme activation fails
├── theme-records/           # What Aether wrote into each theme folder
└── theme-recovery/          # Copies of your files that a theme write replaced or removed
```

## Omarchy Integration

Aether writes managed theme bundles into `~/.config/omarchy/themes/`:

```text
~/.config/omarchy/themes/aether/
├── .aether-managed
├── theme.toml               # On an Omarchy that supports it
├── colors.toml
├── backgrounds/
├── preview.png
└── supported per-app override files
```

See [theme.toml](theme-toml.md) for when Aether writes that file. A theme with two palettes can also have `backgrounds/light/` and `backgrounds/dark/`.

Named themes saved with **Save as new folder…** or `aether://apply?as_omarchy_theme=<name>` use the same bundle structure at `~/.config/omarchy/themes/<name>/`.

### Your own files in a theme folder

You can add files to a theme that Aether manages, such as cursors, icons, fonts or sounds. When you save over a named theme, Aether replaces and removes only the files that it wrote itself, and keeps yours. A file that Aether wrote and that you then changed counts as yours. If the new theme needs the same file name, the new file goes into the theme and your version goes to the recovery folder.

A `theme.toml` that you add yourself is different on an Omarchy that reads it, because Omarchy would use it instead of the saved colors. A save replaces it, or removes it when the new theme has none, and your version goes to the recovery folder.

The `aether` folder is different, because nothing of one theme may carry over to the next. Aether moves your files from it to `~/.local/share/aether/theme-recovery/aether/`. Wallpaper subfolders that Omarchy does not read stay in place. Save a theme under its own name if you want to add files to it.

Folders saved by an earlier version of Aether have no record of what Aether wrote. On the first save, Aether treats a file as its own only if it has a name that Aether uses and was written at the same time as the theme. It copies each such file to the recovery folder before it replaces or removes it.

The recovery folder holds up to 1 GB. A copy is never overwritten or deleted by Aether. When the folder is full, a save or apply that needs a new copy stops with an error and changes nothing.

Theme activation runs through `omarchy theme set`. Omarchy owns `~/.local/state/omarchy/current/`, generates app configs, switches the background, reloads apps, and runs Omarchy theme hooks.

Optional shell plugins install into:

```text
~/.config/omarchy/plugins/aether.wallpapers/
~/.config/omarchy/plugins/aether.blueprints/
```

Aether replaces only theme and plugin folders that contain its ownership marker.

## Cleaning Up

- **Safe to delete:** `~/.cache/aether/`
- **Safe to empty after a look:** `~/.local/share/aether/theme-recovery/`
- **Keep:** `~/.config/aether/blueprints/`, `~/.config/aether/custom/`, and `~/.local/share/aether/wallpapers/`

To reset all Aether configuration and cache:

```bash
rm -rf ~/.config/aether ~/.cache/aether ~/.local/share/aether
```
