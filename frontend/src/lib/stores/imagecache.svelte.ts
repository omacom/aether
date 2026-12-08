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
