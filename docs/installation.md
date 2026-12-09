# Installation

## Requirements

- **Omarchy** 4.5 or later (`omarchy version` is checked at startup).
- **Rust** toolchain (`cargo`, Rust edition 2024) when building from source.
- Vulkan or OpenGL GPU driver (software CPU fallback is also supported by Rune).

## Build from Source

```bash
git clone https://github.com/omacom/aether.git
cd aether
make build
```

`make build` builds the release binary and atomically installs it to `build/bin/aether`.

To install system-wide (`/usr/local/bin/aether`, desktop entry, and icon):

```bash
make install
```

## Verify Installation

```bash
./build/bin/aether --version
./build/bin/aether --help
./build/bin/aether
```

## Agent Setup

Install the `aether` skill so agents know the CLI:

```bash
make install-skill   # copies skills/aether/SKILL.md to ~/.claude/skills/aether/
```

For other agents, copy `skills/aether/SKILL.md` into their skills folder.
