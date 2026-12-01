import {STORAGE_KEYS} from '$lib/constants/storage';

// Reactive copy of `aether-saved-theme-folders`: wallpaper path to the name of
// the theme folder that the last save used. The key and the format match the
// value that the apply actions wrote before this store existed.
function read(): Record<string, string> {
    try {
        const parsed = JSON.parse(
            localStorage.getItem(STORAGE_KEYS.savedThemeFolders) ?? '{}'
        );
        return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
            ? (parsed as Record<string, string>)
            : {};
    } catch {
        return {};
    }
}

let folders = $state<Record<string, string>>(read());

export function getSavedThemeFolders(): Record<string, string> {
    return folders;
}

export function getSavedThemeFolder(wallpaper: string): string {
    if (!wallpaper) return '';
    const name = folders[wallpaper];
    return typeof name === 'string' ? name : '';
}

// Reads the stored value, not the reactive copy. Actions use it so they act on
// what is on disk when another writer changed the key.
export function readSavedThemeFolder(wallpaper: string): string {
    if (!wallpaper) return '';
    const name = read()[wallpaper];
    return typeof name === 'string' ? name : '';
}

export function setSavedThemeFolder(wallpaper: string, name: string): void {
    if (!wallpaper) return;
    // Merge into the stored value, so another writer's entries stay.
    const next = {...read(), [wallpaper]: name};
    folders = next;
    try {
        localStorage.setItem(
            STORAGE_KEYS.savedThemeFolders,
            JSON.stringify(next)
        );
    } catch {}
}

// Tests clear localStorage between cases. This reloads the store from it.
export function reloadSavedThemeFolders(): void {
    folders = read();
}
