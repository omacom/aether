---
name: aether
description: Drive the Aether Omarchy theme editor from the shell with the `aether` command. Use whenever a task opens, edits, shifts, audits, locks, saves, previews or makes variants of an Omarchy theme.
---

# Aether CLI

`aether <command> [--json]` talks to the running editor window, which shows every change live. Each editing command prints a short state summary. Add `--json` when you need exact values. `aether <command> --help` documents every flag.

## Start

```bash
aether open <theme|path>     # starts the editor window if needed
aether reset --reload        # discard drafts, shifts and variants; reload colors.toml from disk
aether status --json         # colors, mode, lockedKeys, shifts, variants, activeVariant, dirty, audit
aether themes                # installed themes; [ro] = read-only stock theme
```

Run `open` then `reset --reload` whenever the user says reload, start from the saved palette, or discard drafts.

## Colors and mode

```bash
aether set background=#303744 foreground=#dce4ee --mode dark
aether set --native hyprland_active_border="rgb(ff8800)"
```

Keys by group:
- surfaces: `darker_background dark_background background lighter_background`
- text: `foreground bright_foreground light_foreground dark_foreground muted`
- ui: `accent selection selection_foreground cursor`
- ansi: `red orange yellow green cyan blue magenta brown bright_red bright_yellow bright_green bright_cyan bright_blue bright_magenta`

## Shifts

`aether shift --group <all|surfaces|text|ui|ansi> [flags]` or `--keys k1,k2`. Every value is a **delta from zero**, not a target:

| flag | meaning | range |
|---|---|---|
| `--lightness F` | additive OKLab lightness. + lighter, - darker | -0.35..0.35 |
| `--chroma-scale F` | **relative** chroma change. `0.5` = 50% more vivid, `-0.35` = 35% softer. `0.65` means +65%, not "65% of original" | -1..1 |
| `--chroma-shift F` | additive chroma nudge | -0.12..0.12 |
| `--hue-shift F` | hue rotation in degrees | -180..180 |
| `--shift-a F` / `--shift-b F` | OKLab green(-)/red(+) and blue(-)/yellow(+) tint | -0.15..0.15 |
| `--toward #hex --toward-amount F` | blend toward a color | 0..1 |
| `--surface-spread F` | widen (+) or narrow (-) the surface layer steps | -0.8..1 |
| `--bake` | commit the shift into the palette and zero the sliders ("apply" or "commit" the adjustment) | |
| `--enforce-contrast [--min-fg-contrast F] [--min-ansi-contrast F]` | lift unlocked failing keys to the minimums | |

Without `--bake` the shift stays live and editable. Each group holds one shift, and a new `shift` on the same group **replaces all of its sliders** (unspecified ones return to 0), so pass every component for a group in one command. `aether reset --group <g>` zeroes one group; `aether reset` zeroes all. Locked keys never move.

## Locks

```bash
aether lock background foreground
aether unlock accent
```

## Audit

```bash
aether audit --json                                              # live editor
aether audit <theme> --json                                      # a theme on disk, read-only
aether audit --min-fg-contrast 7 --min-ansi-contrast 3 --fix --json   # fix unlocked failures live
```

`audit --json` returns `foregroundContrast` and `checks[]` with `key`, `hex`, `ratio` (against background), `threshold` and `pass`. Read these numbers instead of computing contrast yourself. Locked keys that fail keep failing after `--fix`.

## Variants

```bash
aether variants                                                    # names; selected = activeVariant in status --json
aether variant push --name Dusk accent=#c59be8 selection=#544661   # omitted keys inherit the CURRENT palette
aether variant push --name Night --mode dark background=#101010 --select
aether variant select Dusk
aether variant pin "My Pick" --desc "current palette"
```

To push several from the same base, use a file: `aether variant push --file v.json --select Dusk [--replace]` with `[{"name":"A","mode":"dark","colors":{"accent":"#..."}}, ...]`. Selecting a variant changes the palette later pushes inherit from, so push everything first, then select. `--replace` drops existing variants other than Original.

## Wallpaper extraction

```bash
aether wallpaper /path/to/image.jpg
aether extract /path/to/image.jpg --mode muted --dark --name "Photo Night"
```

Each extract adds a new selected variant and saves nothing. `--light`/`--dark` pick the palette mode. `aether extract --help` lists the 23 styles.

## Per-app overrides

```bash
aether override-apps                                  # apps and the file each writes
aether override kitty background=#101010 foreground=#eceff4
aether override kitty background=                     # remove one key
aether override kitty --clear                         # drop the app's overrides
```

Override files are written into the theme folder on `save`.

## Save and preview

```bash
aether save [--backup] [--apply]   # write colors.toml + override files for the open theme; --apply also sets it on the desktop
aether preview                     # temporary desktop preview of the draft; colors.toml untouched
aether preview --revert            # restore the previous desktop theme
```

`save` writes the live palette, so select the right variant first. Stock themes are read-only; use `--path` to save elsewhere.

## Finish

End with `aether status --json` (or `audit --json`) and check the exact values the user asked for: `colors`, `lockedKeys`, `shifts`, `activeVariant`, `dirty`.
