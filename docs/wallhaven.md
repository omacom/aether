# Wallhaven Integration

Aether integrates with [wallhaven.cc](https://wallhaven.cc) in the **Wallpapers** screen so you can search, preview palettes, and download wallpapers directly inside the app.

## Features

- Search by keywords, `#tags`, `@uploader`, or `id:123456`
- Color swatch filter and live filter chips with automatic search updates
- Resolution filter with both **Minimum** and **Exact** presets, including ultrawide sizes and your detected display resolution as the default first-launch minimum
- Category filter for General, Anime, and People
- Purity filter for SFW, Sketchy, and NSFW
- Sort by Latest, Relevance, Random, Views, Favorites, or Top List in ascending or descending order
- 7-color palette strips on every card and a 16-color palette preview plus Wallhaven tags in the right details panel

## Setup

1. Open the **Wallpapers** screen from the navigation rail.
2. Select `Wallhaven` or browse combined results in `All`.
3. To add an API key, open the `Purity` filter chip and enter your key in the **API key** field.

## API Key

An API key is optional. Adding one unlocks NSFW purity results and higher API rate limits.

Get your key from [wallhaven.cc/settings/account](https://wallhaven.cc/settings/account). Aether saves it locally in `~/.config/aether/wallhaven.json`.

## Search Syntax

| Query | Matches |
|-------|---------|
| `mountain sunset` | Keywords |
| `#nature` | Tag |
| `@username` | Uploader |
| `id:123456` | Specific wallpaper ID |

## Workflow

1. Browse or filter Wallhaven cards. Each card shows a 7-color palette strip computed from the cached thumbnail.
2. Click a card to inspect its resolution, tags, and 16-color palette preview in the details panel.
3. Click **Use and extract palette** to download the full image to `~/.local/share/aether/wallpapers/`, open **Editor**, and extract colors.
4. Click **Set as wallpaper only** to download and change only the Omarchy desktop background.
5. Click the heart icon on a card to save it in **Favorites**, or click **Open source page** in the details panel to open the wallpaper on wallhaven.cc.
