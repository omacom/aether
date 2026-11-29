import {untrack} from 'svelte';
import {
    cancelPreviews,
    getPreview,
    requestPreview,
} from '$lib/stores/previews.svelte';
import {
    matchesHue,
    type DominantColor,
    type HueId,
} from '$lib/utils/hue-filter';
import {dominantKey, loadDominant} from '$lib/utils/preview-inputs';
import type {WallpaperItem} from '$lib/utils/wallpaper-items';

// The hue filter of the GitHub, Local, Favorites and `All` sources. 1 hue is
// on at a time. A source change turns it off.
let hue = $state<HueId | ''>('');

export function getHue(): HueId | '' {
    return hue;
}

export function setHue(value: HueId | ''): void {
    hue = value;
}

export function toggleHue(value: HueId): void {
    hue = hue === value ? '' : value;
}

// True when the item key has no active hue, or a dominant color of the item
// matches the active hue. An item with no result yet does not match.
export function matchesActiveHue(itemKey: string): boolean {
    if (!hue) return true;
    return matchesHue(getPreview<DominantColor[]>(`dominant:${itemKey}`), hue);
}

// Asks for the dominant colors of each item with no result, 1 at a time, with
// `normal` priority. The returned function cancels the jobs that still wait.
export function startHueScan(items: WallpaperItem[]): () => void {
    return untrack(() => {
        const keys: string[] = [];
        for (const item of items) {
            const key = dominantKey(item);
            if (getPreview(key) !== undefined) continue;
            keys.push(key);
            requestPreview(key, () => loadDominant(item));
        }
        return () => cancelPreviews(keys);
    });
}

// How many of the items have a finished result. A failed item counts as done.
export function countScanned(items: WallpaperItem[]): number {
    let done = 0;
    for (const item of items)
        if (getPreview(dominantKey(item)) !== undefined) done++;
    return done;
}
