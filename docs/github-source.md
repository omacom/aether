# GitHub Source

Browse public GitHub repositories for wallpapers directly from the **Wallpapers** screen. The browser supports the same still-image formats as `Local`.

## Browse a Repository

1. Open the **Wallpapers** screen and select `GitHub`.
2. Enter a repository URL and click `Fetch`, or pick a repository from the `Saved repos` chip.
3. Open subfolders or use the parent-directory button to navigate.
4. Click a wallpaper card to inspect its palette preview in the right details panel.
5. Click **Use and extract palette** to download it and open **Editor**, or click **Set as wallpaper only** to change only your Omarchy background.

Additional controls:

- Use the search box in the top bar to filter loaded results by filename, or filter by hue on loaded thumbnails.
- Click the heart icon to save a wallpaper in **Favorites**.
- Click the plus icon in the details panel to add the image to additional images for blended extraction.
- Open the command palette with `Ctrl+P` and choose `Go to GitHub` to jump straight to this source.
- Saved repositories persist between sessions.

## Supported URL Formats

| Source | Example |
|---|---|
| Repository | `https://github.com/owner/repo` |
| Branch | `https://github.com/owner/repo/tree/main` |
| Directory | `https://github.com/owner/repo/tree/main/wallpapers` |
| Image | `https://github.com/owner/repo/blob/main/image.png` |
| Raw image | `https://raw.githubusercontent.com/owner/repo/main/image.png` |

Use the source repository URL rather than a GitHub Pages URL. Encode a slash inside a branch name as `%2F`.

## Downloads and Limits

Aether loads thumbnails lazily as cards approach the viewport and caches metadata responses for 5 minutes up to 32 entries. GitHub limits anonymous API requests; if you hit the rate limit, wait before retrying.
