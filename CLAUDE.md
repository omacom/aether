# Aether — agent notes

Native GPU-rendered Rust theme studio for Omarchy (4.5 or later), built with **Rune** (`anomalyco/rune`, cloned in `.repos/rune` as an offline reference and gitignored).

## Workspace layout

```text
Cargo.toml
crates/
├── aether-core/        # Pure Rust backend (zero GUI dependencies)
│   ├── src/
│   │   ├── color/      # OKLab/OKLCH, HSV, group shifts, WCAG/dE76/bluish audit, harmonies
│   │   ├── extraction/ # OKLab median-cut dominant colors, 23 palette modes, disk-cached thumbnails
│   │   ├── omarchy/    # Theme discovery (is_own symlinks, taglines), surgical colors.toml save,
│   │   │               # Omarchy template overrides, live preview & revert, version check
│   │   ├── session.rs  # XDG state persistence (session.json + per-theme drafts/<sha256>.json)
│   │   ├── state.rs    # EditorCore, SharedEditor, undo/redo with gesture coalescing, IPC dispatch
│   │   ├── ipc.rs      # Unix socket server/client (~/.config/aether/editor.sock, 0600, PID flock)
│   │   └── client.rs   # EditorClient: CLI commands over IPC, launches the editor window
│   └── tests/          # Go parity fixtures (go-shift-audit.json, go-extraction.jsonl) + editor tests
└── aether-app/         # Rune GPU frontend + CLI binary (`aether`)
    ├── fixtures/       # Downscaled theme fixtures for offline headless verification scenes
    └── src/            # Studio tokens, Live<Color> bus, WGSL shaders, widgets, views, scenes
skills/aether/          # Agent skill for driving the `aether` CLI
assets/apps/            # Multi-color app SVG logos embedded at compile time
```

## Commands

- `make build` — release build installed atomically to `build/bin/aether`
- `make dev` — `cargo run -p aether-app`
- `make test` — `cargo test --workspace && cargo clippy --workspace --all-targets -- -D warnings`
- `make install` — install binary, icon, and desktop entry

### Headless UI verification

```bash
./target/debug/aether --list-scenes
./target/debug/aether --scene heavy-cream --snap /tmp/heavy-cream.png --size 1280x820 --scale 2 --settle
./target/debug/aether --scene heavy-cream --tree /tmp/heavy-cream.json --settle
RUNE_CPU_FIRST=1 ./target/debug/aether --scene color-inspector --snap /tmp/cpu.png --size 1280x820 --scale 2 --settle
```

## Architecture rules

- **Studio chrome follows the active Omarchy theme** (`~/.local/state/omarchy/current/theme/colors.toml`, polled by `watch::spawn_chrome`): its mode picks Light or Dark, and `Studio::from_theme` dresses surfaces, text and the primary button in its background, foreground and accent. The edited theme's own `mode` (the top-bar moon/sun toggle) never changes the chrome. Headless scenes use plain grey chrome unless `AETHER_CHROME=path/to/colors.toml` is set. Never dim/brighten palette swatch fills on hover/press.
- **`Live<Color>` zero-commit bus**: Bind palette-colored elements through the live bus; use `Live::snap` + `Tx::live_only()` during pointer drags and `Live::set` + `COLOR` spring on discrete updates.
- **No blocking I/O on the UI thread**: Draft persistence runs through `DebouncedSessionSaver` (flushed synchronously on quit/save/revert). Wallpaper decoding, thumbnails, and 23-style extraction run off the UI thread.
- **Atomic binary updates**: If a `build/bin/aether` process is running, always copy to a temp file in `build/bin/` and atomically `mv` over `build/bin/aether` (handled by `make build`).

## Commit convention

- Never add `Co-Authored-By: Claude` trailers. Use short imperative subjects (`Add ...`, `Fix ...`, `Rewrite ...`).
