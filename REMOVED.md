# Removed from upstream `omacom/aether`

This fork strips Aether down to a focused Omarchy palette editor with direct `colors.toml` editing, OKLab/OKLCH directional group shifting, live palette auditing, variant comparison, and an MCP server (`aether mcp`).

## Screens & navigation
- Left navigation rail (`Rail.svelte`)
- Wallpapers screen (`WallpapersScreen.svelte`)
- Library screen (`LibraryScreen.svelte`)
- Settings & About screens (`SettingsScreen.svelte`, `SettingsView.svelte`, `AboutView.svelte`)
- First-launch onboarding & empty-state wizard (`HeroEmptyState.svelte`)
- Command palette (`CommandPalette.svelte`, `commands.svelte.ts`)
- Release update indicator & auto-upgrade launcher (`ReleaseIndicator.svelte`, `internal/update/`)

## Wallpaper sources & image editing
- Wallhaven search, API client, tag lookup, thumbnail cache, and downloads (`internal/wallhaven/`, `components/wallhaven/`, `stores/wallhaven*.ts`)
- GitHub wallpaper repository browser (`internal/githubsource/`, `components/github/`, `stores/github.svelte.ts`)
- Local wallpaper directory browser, hue filter, card sizing, and tagging (`components/local/`, `components/wallpapers/`, `stores/local.svelte.ts`, `stores/huefilter.svelte.ts`, `stores/cardsize.svelte.ts`, `stores/tags.svelte.ts`, `stores/wallpapers.svelte.ts`)
- Favorites library and ZIP archive exporter (`internal/favorites/`, `internal/favexport/`, `components/favorites/`, `stores/favorites*.ts`)
- Full-page Image Editor (19 looks, custom looks, RGB/per-channel tone curves, palette grading, crop ratios, zoom, Save as copy) (`components/wallpaper-editor/`, `stores/looks.svelte.ts`, `utils/canvas-filters.ts`)
- Wallpaper blur toggle, thumbnail/preview cache, and wallpaper downloader (`internal/wallpaper/`, `internal/theme/wallpaper_variant.go`)
- Giant `WallpaperHero` banner, `WallpaperPicker`, and multi-image `AdditionalImages` blending
- Bundled default wallpapers and SVG sources (`default_wallpapers.go`, `assets/default-wallpapers/`, `assets/wallpaper-source/`)
- Batch wallpaper extraction processor (`internal/batch/`)

## Extraction, presets & blueprints
- 23-mode OKLab median-cut wallpaper color extraction & extraction cache (`internal/extraction/`, `ExtractTab.svelte`, `ExtractionModeSelect.svelte`, `FoundInWallpaper.svelte`)
- 40 built-in editor color presets, palette-from-color generator, and gradient generator (`PresetsTab.svelte`, `PresetsSection.svelte`, `PaletteFromColor.svelte`, `GradientGenerator.svelte`)
- 374 bundled Base16 YAML presets (`internal/base16/`, `Base16Presets.svelte`)
- Blueprints save/load/delete/import system (`internal/blueprint/`, `components/blueprints/`, `SaveDialog.svelte`, `blueprintActions.ts`)
- External `aether://` protocol handler, web one-click import, and import dialogs (`external_import.go`, `internal/pending/`, `internal/platform/protocol.go`, `ExternalImportDialog.svelte`, `li.oever.aether.url-handler.desktop`)

## Editor clutter replaced or consolidated
- Redundant 16-slot ANSI grid (`ColorPaletteGrid.svelte`, `ColorSwatch.svelte`, `ColorDragGhost.svelte`) merged into a single semantic Omarchy `colors.toml` palette grouped by role (`Surfaces`, `Text`, `UI`, `ANSI`)
- Per-app template override drag-and-drop grid & Neovim preset picker (`AppColorOverrides.svelte`, `NeovimThemes.svelte`, `constants/apps.ts`, `constants/neovim-presets.ts`)
- 12-slider HSL Fine-Tune drawer & luminance tone curve (`ColorAdjustments.svelte`, `AdjustTab.svelte`) replaced with perceptually uniform OKLab/OKLCH 2D Drift Pad + per-group scope shifting (`All`, `Surfaces`, `Text`, `UI`, `ANSI`) + core sliders (`Lightness`, `Chroma`, `Hue`, `Surface spread`)
- Save-as-new / Export theme multi-step dialogs (`ApplySaveDialog.svelte`, `ExportThemeDialog.svelte`) replaced with direct in-place `colors.toml` save (preserving comments & native keys) and one-click preview/apply
- Color Inspector extras (`Harmony`, `Recent colors`, native `<input type="color">` picker) trimmed to keep Hex, OKLCH/HSL/RGB sliders, contrast readout, lock, and shades clean

## Extra CLI, plugins & docs
- Legacy CLI subcommands for Wallhaven, blueprints, favorites, extraction, URL handling, and upgrades (`cli/`, replaced by `aether mcp` and lean GUI/IPC flags)
- Omarchy Quickshell contrib plugins (`contrib/quickshell/`)
- Custom app example folders (`examples/`)
- Outdated feature docs (`docs/wallhaven.md`, `docs/github-source.md`, `docs/favorites.md`, `docs/blueprints.md`, `docs/base16.md`, `docs/wallpaper-editor.md`, `docs/color-extraction.md`, `docs/custom-apps.md`, `docs/custom-templates.md`, `docs/protocol-handler.md`, `docs/web-handler.md`, `docs/quickshell.md`, `docs/cli.md`)
