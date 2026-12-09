# Remote Control & CLI

Aether exposes a live Unix domain socket at `~/.config/aether/editor.sock` (override with `AETHER_SOCKET`) and a CLI covering every editor capability. Agents use the CLI with the [`aether` skill](../skills/aether/SKILL.md) (`make install-skill`).

## CLI

All commands support `--json` for scripting and `--help` for detailed flags:

```bash
aether themes [--own]
aether launch [theme|path]
aether open <theme|path>
aether status
aether set <key=#rrggbb>... [--mode light|dark] [--native key=value]...
aether shift [--group all|surfaces|text|ui|ansi] [--keys k1,k2] [--lightness F] [--chroma-scale F] [--hue-shift F] [--surface-spread F] [--bake] [--enforce-contrast]
aether reset [--group <name>] [--reload]
aether variants
aether variant select <name>
aether variant pin <name> [--desc text]
aether variant push --name <name> [key=#rrggbb]... [--select] [--replace]
aether variant push --file <variants.json|-> [--select <name>] [--replace]
aether lock <key>... / aether unlock <key>...
aether wallpaper <image-path>
aether audit [theme|path] [--fix] [--min-de F] [--min-fg-contrast F] [--min-ansi-contrast F]
aether override-apps
aether override <app> [key=#rrggbb|key=]... [--clear]
aether extract [image-path] [--mode <style>] [--light|--dark] [--name <variant>] [--headless]
aether save [--path <colors.toml|dir>] [--backup] [--apply]
aether preview [--revert]
```

Headless commands (`themes`, `override-apps`, `audit <theme>`, `extract <path> --headless`) work even when the GUI is closed; `launch` and `open` automatically start the GUI if needed.

## Socket Protocol

Newline-delimited JSON over `~/.config/aether/editor.sock` (permissions `0600`, max message size 4 MiB):

```json
{"cmd": "ping"}
{"cmd": "get_state"}
{"cmd": "list_themes"}
{"cmd": "open_theme", "params": {"theme": "heavy-cream"}}
{"cmd": "shift_colors", "params": {"group": "surfaces", "lightness": 0.04}}
{"cmd": "push_variants", "params": {"variants": [{"name": "Warm", "colors": {"accent": "#cc5500"}}], "select": "Warm"}}
{"cmd": "save_theme", "params": {"apply": true}}
```

Responses follow:

```json
{"ok": true, "data": { ... }}
{"ok": false, "error": "reason"}
```

## Lifecycle

- Created when the GUI starts (skipped in headless `--scene` / `--snap` modes) and removed cleanly on exit.
- Guarded by `editor.sock.pid` using `flock` + `O_NOFOLLOW`; stale sockets from crashed instances are cleaned up automatically on the next launch.
