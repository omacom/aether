// The Local scan list. It lives in a store so that more than one view can
// read it. The search text of the Local source lives here too.
import type * as wallpaper from '../../../bindings/aether/internal/wallpaper/models';
import {N_, t} from '$lib/i18n/i18n.svelte';

let wallpapers = $state.raw<wallpaper.WallpaperInfo[]>([]);
let isLoading = $state(true);
let loadError = $state('');
let query = $state('');
// True after a scan finished without an error.
let loaded = $state(false);

export function getLocalWallpapers(): wallpaper.WallpaperInfo[] {
    return wallpapers;
}
export function getLocalIsLoading(): boolean {
    return isLoading;
}
export function getLocalLoaded(): boolean {
    return loaded;
}
// The error is a Go message, shown as it is, or a marked English string that
// shows in the active language.
export function getLocalError(): string {
    return loadError && t(loadError);
}
export function getLocalQuery(): string {
    return query;
}
export function setLocalQuery(value: string): void {
    query = value;
}

export async function loadLocalWallpapers(): Promise<void> {
    isLoading = true;
    loadError = '';
    try {
        const {ScanLocalWallpapers} = await import(
            '../../../bindings/aether/app'
        );
        const result = await ScanLocalWallpapers();
        wallpapers = Array.isArray(result) ? result : [];
        loaded = true;
    } catch (err) {
        wallpapers = [];
        loadError =
            err instanceof Error
                ? err.message
                : N_('Wallpaper folder unavailable');
    } finally {
        isLoading = false;
    }
}
