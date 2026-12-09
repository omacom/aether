# Troubleshooting

## Aether Needs Omarchy 4.5 or Later

Aether runs `omarchy version` at startup and requires Omarchy 4.5.0+ (or `omarchy-dev` from `r7474`).

```bash
omarchy version
omarchy-update
```

## Unsaved Draft Recovery

Unsaved changes are stored in `~/.local/state/aether/drafts/`.

- To discard unsaved changes for the open theme, open the top bar **State pill** and click **Revert to disk** (`Ctrl+Shift+R`), which is undoable with `Ctrl+Z`.
- To clear all temporary session state and drafts manually:

```bash
rm -rf ~/.local/state/aether
```

## Stale Socket or MCP Connection Issues

If MCP reports that Aether is not running or a stale socket remains after a hard crash:

```bash
ls -la ~/.config/aether/editor.sock*
```

Remove stale `editor.sock` and `editor.sock.pid` only if no `aether` GUI process is running (`pgrep -a aether`).

## Editor Window Fails to Start From the CLI

When `aether open` or `aether launch` starts the editor window, the window's error output goes to `~/.local/state/aether/editor.log`, which is overwritten on each launch:

```bash
cat ~/.local/state/aether/editor.log
```

## GPU / Rendering Fallback

Aether renders via Rune on Vulkan/OpenGL. To test or run with Rune's CPU software renderer:

```bash
RUNE_CPU_FIRST=1 ./build/bin/aether
```

## Clearing Caches

Wallpaper thumbnails and extracted palette caches are safely regeneratable:

```bash
rm -rf ~/.cache/aether
```
