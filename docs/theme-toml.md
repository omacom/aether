# theme.toml

An Omarchy that supports `theme.toml` reads a theme's colors and window settings from that one file. It can hold a dark and a light palette. Aether edits, saves, applies and exports such themes. On an Omarchy without that support, see [Older Omarchy Versions](#older-omarchy-versions).

## When Aether Writes theme.toml

On an Omarchy that supports `theme.toml`, a save, apply or export writes `theme.toml` and a `colors.toml` with the same colors as the palette on screen. There are two exceptions: [app colors](#app-colors-and-neovim) that only `colors.toml` output can keep, and a new theme that Omarchy does not read as written. Aether then writes `colors.toml` without a `theme.toml`, and says so. `aether --generate --no-apply` writes app files only, not a `theme.toml`.

Aether converts no theme by itself. A theme changes format only when you save or apply it.

## Light and Dark Palettes

A new theme has one palette. To add the other, click **Add light palette** or **Add dark palette** above the editor. The new palette is a converted copy with the same wallpapers. Undo removes it.

With two palettes, the **Editing** switch above the editor picks the one on screen. Each palette keeps its own colors, and a save writes both. A label on a wallpaper shows whether it belongs to one mode or both.

Applying such a theme sets Omarchy to the mode on screen. That choice holds for every theme that has both modes. To switch later, run:

```bash
omarchy theme mode light
omarchy theme mode dark
omarchy theme mode toggle
```

Extraction, adjustments and color imports change only the palette on screen. A blueprint or a card in **Library** replaces the whole theme.

## Window Settings

Open the **Windows** tab above the editor.

| Setting | Values |
| --- | --- |
| Gaps between windows | 0 to 200 |
| Gaps at screen edges | 0 to 200 |
| Border width | 0 to 20 |
| Corner size | 0 to 40 |
| Active border, Inactive border | 1 to 10 colors, with an optional angle |
| Window blur | On or off |
| Blur size | 0 to 64 |
| Window shadow | On or off |
| Shadow size | 0 to 100 |
| Terminal opacity | 0% to 100% |

**Not set** means that the theme has no value for this setting, and Aether writes none. Omarchy's default or your own config applies. An unset active border uses the accent color, and an unset inactive border is gray. To unset a value, use its clear button or press `Delete`. Your own Hyprland config and Omarchy's toggles win over the theme.

With two palettes, a change applies to both modes, unless a mode has its own value in the theme. The setting then says so, such as `Dark only`, and a change affects only that mode.

A value that Omarchy does not accept, or that Aether cannot edit, stays in the file and is shown as it is written.

## App Colors and Neovim

With a `theme.toml`, Omarchy makes the app themes itself. Only these picks fit in the file:

- Chromium colors
- A Neovim colorscheme whose setup is only a plugin, its options and a colorscheme name

Colors for other apps, custom Neovim colors and other colorschemes do not fit. What happens then depends on the theme:

- **One palette, no window settings, and nothing else that needs `theme.toml`:** Aether writes `colors.toml` output without a `theme.toml`, so your picks work. A note under **App color overrides** gives the reason.
- **Two palettes, window settings, or other settings in the file:** Aether writes `theme.toml` and first names the picks that Omarchy will ignore. They stay in the editor and in blueprints. If only the window settings are the reason, you can clear them to keep your app colors. With live apply on, **Cancel** turns live apply off.

A theme's own Neovim settings stay unless you change the colorscheme while the theme is open. Exports never add your Neovim colorscheme.

## Settings Aether Keeps but Cannot Edit

A theme can also style the bar, dock, desktop, cursor, titlebars, window frames, menus and more. Aether keeps these, along with comments and settings it does not know. The info button above the editor lists what the open theme has. A saved copy of the theme changes only what you changed, and brings the theme's other files with it, such as cursors, icons, fonts and sounds.

If Aether cannot change a value in the file safely, it shows **Nothing was saved**, leaves the theme folder as it was and keeps your edits.

Aether never writes to a theme folder that it does not manage, so save under a new name. If a folder that Aether manages holds a different `theme.toml`, Aether says that its settings will be replaced before you update it.

## Copies of Downloaded Themes

A theme installed from git, a symlinked theme folder, or a `theme.toml` from a shared blueprint comes from someone else. A copy of it leaves out what Omarchy does not take from such themes:

- The `neovim` and `vscode` sections of `theme.toml`
- Symlinks
- `alacritty.toml`, `foot.ini`, `ghostty.conf`, `kitty.conf`, `vscode.json` and `.lua` files

Aether names what it left out. A save to the theme's own folder keeps its files and links where they are, so it names only the sections it removes from `theme.toml`.

## Links in a Theme

No copy, export or save takes the content of a file outside the theme's own folder, whoever made the theme. A theme with a layer of yours on top of a system theme counts both folders. Links that stay inside the theme work as before. A link that points outside is left out, and Aether names it before it writes.

Wallpapers are the one exception. In a theme that is your own, a wallpaper in `backgrounds/`, `backgrounds/light/` or `backgrounds/dark/` can be a link to a picture elsewhere, such as `~/Pictures`, and the folder itself can be a link too. The copy gets the picture when its content is a supported image. Hidden files and folders inside a linked folder are not taken.

A save to the theme's own folder keeps your links as links. If you add a wallpaper to a theme whose `backgrounds` folder is a link, the folder becomes a real folder that holds the new file and links to the earlier ones, so Aether writes nothing into the folder you linked to.

Aether cannot edit a theme whose `theme.toml` is a link to a file outside the theme.

## Older Omarchy Versions

On an Omarchy without `theme.toml` support:

- New themes are written as before, with no `theme.toml`, and you cannot add a second palette.
- The **Windows** tab shows only for a theme that has window settings, and its values are read-only.
- You can edit a theme that has a `theme.toml`. A save keeps the file and its settings, and puts your colors in `theme.toml` and `colors.toml`. The other settings need a newer Omarchy.
- In **Library**, a theme with only a `theme.toml` cannot be applied.
- A blueprint without a `theme.toml` of its own loses its window settings and second palette in the output. Aether names both before it writes.
