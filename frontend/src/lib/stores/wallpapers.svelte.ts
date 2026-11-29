// Selection of the Wallpapers screen. The source components keep their data.
// They publish the list that the grid shows, and the details panel reads the
// selected item from here. Decision 006.
import {
    fromFavorite,
    fromGitHub,
    fromLocal,
    fromWallhaven,
    mergeAllSources,
    type WallpaperItem,
} from '$lib/utils/wallpaper-items';
import {getResults as getWallhavenResults} from '$lib/stores/wallhaven.svelte';
import {getResults as getGitHubResults} from '$lib/stores/github.svelte';
import {getLocalWallpapers} from '$lib/stores/local.svelte';
import {getFavorites} from '$lib/stores/favorites.svelte';

let visible = $state.raw<WallpaperItem[]>([]);
let selectedKey = $state('');
let busy = $state(false);
// The search text of the `All` source.
let allQuery = $state('');
let previewHandler: ((item: WallpaperItem) => void) | null = null;

export function setVisibleItems(items: WallpaperItem[]): void {
    visible = items;
}

export function getVisibleItems(): WallpaperItem[] {
    return visible;
}

export function selectItem(key: string): void {
    selectedKey = key;
}

export function clearSelection(): void {
    selectedKey = '';
}

// When the visible list has no selected key, the 1st item is selected.
export function getSelectedKey(): string {
    if (visible.some(item => item.key === selectedKey)) return selectedKey;
    return visible[0]?.key ?? '';
}

export function getSelectedItem(): WallpaperItem | null {
    const key = getSelectedKey();
    return visible.find(item => item.key === key) ?? null;
}

// `Use and extract palette` runs. The button shows its busy label.
export function getUseBusy(): boolean {
    return busy;
}

export function setUseBusy(value: boolean): void {
    busy = value;
}

// The source component that owns the full-size preview registers a handler.
// The details panel calls it for the selected item.
export function setPreviewHandler(
    handler: ((item: WallpaperItem) => void) | null
): () => void {
    previewHandler = handler;
    return () => {
        if (previewHandler === handler) previewHandler = null;
    };
}

export function previewItem(item: WallpaperItem): void {
    previewHandler?.(item);
}

export function getAllQuery(): string {
    return allQuery;
}

export function setAllQuery(value: string): void {
    allQuery = value;
}

// The items of the `All` source before the name filter. Wallhaven and GitHub
// have items only after the user opened that source in this session.
export function getAllItems(): WallpaperItem[] {
    return mergeAllSources({
        wallhaven: getWallhavenResults().map(fromWallhaven),
        github: getGitHubResults().map(fromGitHub),
        local: getLocalWallpapers().map(fromLocal),
        favorites: getFavorites().map(fromFavorite),
    });
}
