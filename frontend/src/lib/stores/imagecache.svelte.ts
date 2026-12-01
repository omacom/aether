// Global image cache — persists across tab switches
// Thumbnails keyed as "thumb:{path}", full images as raw path

let cache = $state<Record<string, string>>({});
let pending = $state<Record<string, boolean>>({});
// Remote GitHub thumbnails: the size of the full image, and a failed load.
let remoteSize = $state<Record<string, {width: number; height: number}>>({});
let remoteFailed = $state<Record<string, boolean>>({});

// --- Thumbnail cache (for grids/cards) ---

export function getCachedThumbnail(path: string): string | undefined {
    return cache['thumb:' + path];
}

export function isThumbnailCached(path: string): boolean {
    return 'thumb:' + path in cache;
}

// --- Full image cache (for editor/hero) ---

export function getCachedFullImage(path: string): string | undefined {
    return cache[path];
}

// --- Generic ---

export function isPending(key: string): boolean {
    return pending[key] || false;
}

export function setCachedImage(key: string, dataUrl: string): void {
    cache = {...cache, [key]: dataUrl};
    const p = {...pending};
    delete p[key];
    pending = p;
}

// --- Loaders ---

// Load full-res image (for editor hero / preview)
export async function loadFullImage(path: string): Promise<string> {
    if (cache[path]) return cache[path];
    if (pending[path]) return '';

    pending = {...pending, [path]: true};
    try {
        const {ReadImageAsDataURL} = await import(
            '../../../wailsjs/go/main/App'
        );
        const dataUrl = await ReadImageAsDataURL(path);
        setCachedImage(path, dataUrl);
        return dataUrl;
    } catch {
        const p = {...pending};
        delete p[path];
        pending = p;
        return '';
    }
}

// Load thumbnail (for grids/cards)
export async function loadThumbnail(path: string): Promise<string> {
    const key = 'thumb:' + path;
    if (cache[key]) return cache[key];
    if (pending[key]) return '';

    pending = {...pending, [key]: true};
    try {
        const {GetThumbnail, ReadImageAsDataURL} = await import(
            '../../../wailsjs/go/main/App'
        );
        const thumbPath = await GetThumbnail(path);
        const dataUrl = await ReadImageAsDataURL(thumbPath);
        setCachedImage(key, dataUrl);
        return dataUrl;
    } catch {
        try {
            const {ReadImageAsDataURL} = await import(
                '../../../wailsjs/go/main/App'
            );
            const dataUrl = await ReadImageAsDataURL(path);
            setCachedImage(key, dataUrl);
            return dataUrl;
        } catch {
            const p = {...pending};
            delete p[key];
            pending = p;
            return '';
        }
    }
}

// --- GitHub thumbnails (remote images) ---

export function getRemoteImageSize(
    url: string
): {width: number; height: number} | undefined {
    return remoteSize[url];
}

export function hasThumbnailFailed(url: string): boolean {
    return remoteFailed[url] || false;
}

// Load the thumbnail of a GitHub image. The data URL goes to the cache under
// `thumb:<url>`, the same key that the Favorites source uses.
export function loadGitHubThumbnail(url: string): Promise<void> {
    const key = 'thumb:' + url;
    if (cache[key]) return Promise.resolve();
    // A second caller waits for the load that runs. The preview palette of a
    // card uses this, so the card and its strip share 1 download.
    const running = githubLoads.get(url);
    if (running) return running;
    const load = fetchGitHubThumbnail(url).finally(() =>
        githubLoads.delete(url)
    );
    githubLoads.set(url, load);
    return load;
}

const githubLoads = new Map<string, Promise<void>>();

async function fetchGitHubThumbnail(url: string): Promise<void> {
    const key = 'thumb:' + url;
    if (cache[key] || pending[key]) return;
    pending = {...pending, [key]: true};
    if (remoteFailed[url]) remoteFailed = {...remoteFailed, [url]: false};
    try {
        const {GetGitHubThumbnail} = await import(
            '../../../wailsjs/go/main/App'
        );
        const result = await GetGitHubThumbnail(url);
        if (result?.dataURL) {
            remoteSize = {
                ...remoteSize,
                [url]: {width: result.width, height: result.height},
            };
            setCachedImage(key, result.dataURL);
            return;
        }
        throw new Error('empty thumbnail');
    } catch {
        const p = {...pending};
        delete p[key];
        pending = p;
        remoteFailed = {...remoteFailed, [url]: true};
    }
}
