// The inputs of the preview extractions. Decision 008. A local item uses its
// file. A Wallhaven item uses a cached thumbnail. A GitHub item uses its
// thumbnail as a data URL. The queue in `stores/previews.svelte.ts` runs the
// jobs that these functions build.
import {
    getCachedThumbnail,
    loadGitHubThumbnail,
} from '$lib/stores/imagecache.svelte';
import type {WallpaperItem} from './wallpaper-items';
import type {DominantColor} from './hue-filter';

export function paletteKey(
    item: WallpaperItem,
    lightMode: boolean,
    mode: string
): string {
    return `palette:${item.key}:${lightMode ? 'L' : 'D'}:${mode}`;
}

export function dominantKey(item: WallpaperItem): string {
    return `dominant:${item.key}`;
}

type PreviewSource =
    | {kind: 'path'; path: string}
    | {kind: 'data'; dataURL: string};

async function resolveSource(item: WallpaperItem): Promise<PreviewSource> {
    const thumb = item.thumb;
    if (thumb.kind === 'local') return {kind: 'path', path: thumb.path};
    const App = await import('../../../bindings/aether/app');
    if (thumb.kind === 'wallhaven') {
        return {
            kind: 'path',
            path: await App.CacheWallhavenThumbnail(thumb.url),
        };
    }
    // The card loads the thumbnail for its image. The preview reuses it.
    await loadGitHubThumbnail(thumb.url);
    const cached = getCachedThumbnail(thumb.url);
    if (!cached) throw new Error('thumbnail unavailable');
    return {kind: 'data', dataURL: cached};
}

// The 16 preview colors of an item.
export async function loadPalette(
    item: WallpaperItem,
    lightMode: boolean,
    mode: string
): Promise<string[]> {
    const source = await resolveSource(item);
    const App = await import('../../../bindings/aether/app');
    const palette =
        source.kind === 'path'
            ? await App.PreviewExtractColors(source.path, lightMode, mode)
            : await App.PreviewExtractColorsFromData(
                  source.dataURL,
                  lightMode,
                  mode
              );
    return [...palette];
}

// The 6 or fewer dominant colors of an item, with their weights.
export async function loadDominant(
    item: WallpaperItem
): Promise<DominantColor[]> {
    const source = await resolveSource(item);
    const App = await import('../../../bindings/aether/app');
    const colors = await App.GetDominantColors(
        source.kind === 'path' ? source.path : source.dataURL
    );
    return (colors ?? []).map(c => ({hex: c.hex, weight: c.weight}));
}
