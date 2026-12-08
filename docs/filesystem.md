# File System Layout

Aether stores its runtime files in standard XDG directories and edits Omarchy theme folders surgically in place.

## State (`$XDG_STATE_HOME/aether/`, default `~/.local/state/aether/`)

Temporary unsaved editor work and UI session memory, written atomically (`0600`) by a debounced background worker and flushed on quit:

```text
~/.local/state/aether/
├── session.json             # Last opened theme, view preferences, zoom, recent colors
└── drafts/
    └── <sha256>.json        # Per-theme unsaved draft keyed by canonical colors.toml path
```

- Opening a theme automatically restores its draft if `colors.toml` has not changed on disk.
- If `colors.toml` changed externally on disk, Aether loads the fresh disk palette and preserves your previous draft as an **Unsaved draft** variant so nothing is lost.
- Saving or reverting removes the theme's draft once no extra unbaked state remains.

## Configuration (`$XDG_CONFIG_HOME/aether/`, default `~/.config/aether/`)

IPC socket and live-preview rollback state:

```text
~/.config/aether/
├── editor.sock              # Active GUI IPC socket (mode 0600)
├── editor.sock.pid          # PID lock file for the running GUI instance
└── previous-omarchy-theme   # Last non-Aether Omarchy theme used when reverting Live Preview
```

## Cache (`$XDG_CACHE_HOME/aether/`, default `~/.cache/aether/`)

Regeneratable caches (safe to delete at any time):

```text
~/.cache/aether/
├── extraction/              # Cached extracted palettes keyed by image path, size, mtime, and mode
└── thumbnails/              # Disk-cached downscaled RGBA wallpaper thumbnails
```

## Data (`$XDG_DATA_HOME/aether/`, default `~/.local/share/aether/`)

```text
~/.local/share/aether/
└── background-recovery/     # Temporary snapshots used if theme activation fails
```

## Omarchy Integration

- **Editing user themes**: Aether writes surgically to the opened theme's `colors.toml` (following symlinks to git repos without replacing the symlink) and optional `archive/palettes/colors-*.toml` backups.
- **Per-app overrides**: Managed overrides are stored in `aether-overrides.json` inside the theme folder and rendered with Omarchy's templates. Hand-written app config files are never overwritten.
- **Live Preview**: Temporarily writes a `.aether-managed` preview bundle to `~/.config/omarchy/themes/aether/` and activates it via `omarchy theme set aether` with `OMARCHY_THEME_SKIP_BACKGROUND=1`. Turning Live off restores `previous-omarchy-theme`.
