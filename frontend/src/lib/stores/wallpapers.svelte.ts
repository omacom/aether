// Selection of the Wallpapers screen. The source components keep their data.
// They publish the list that the grid shows, and the details panel reads the
// selected item from here. Decision 006.
import type {WallpaperItem} from '$lib/utils/wallpaper-items';

let visible = $state.raw<WallpaperItem[]>([]);
let selectedKey = $state('');
let busy = $state(false);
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
