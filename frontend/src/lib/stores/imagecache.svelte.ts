import {ReadImageAsDataURL} from '../../../wailsjs/go/main/App';

let cache = $state<Record<string, string>>({});
const pending = new Set<string>();

export function getCachedImage(path: string): string | undefined {
    return cache[path];
}

export async function loadImage(path: string): Promise<string> {
    if (!path) return '';
    if (cache[path]) return cache[path];
    if (pending.has(path)) return '';
    pending.add(path);
    try {
        const url = await ReadImageAsDataURL(path);
        cache = {...cache, [path]: url};
        return url;
    } catch {
        return '';
    } finally {
        pending.delete(path);
    }
}

let thumbs = $state<Record<string, string>>({});
const pendingThumbs = new Set<string>();

export function getThumb(path: string): string | undefined {
    return thumbs[path];
}

export async function loadThumb(path: string): Promise<void> {
    if (!path || thumbs[path] || pendingThumbs.has(path)) return;
    pendingThumbs.add(path);
    try {
        const {GetThumbnail} = await import('../../../wailsjs/go/main/App');
        const url = await GetThumbnail(path);
        thumbs = {...thumbs, [path]: url};
    } catch {
    } finally {
        pendingThumbs.delete(path);
    }
}
