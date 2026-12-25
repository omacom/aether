// One item model for the 4 wallpaper sources. Decision 006.
import type * as favoritesNs from '../../../bindings/aether/internal/favorites/models';
import type * as githubsource from '../../../bindings/aether/internal/githubsource/models';
import type * as wallhaven from '../../../bindings/aether/internal/wallhaven/models';
import type * as wallpaper from '../../../bindings/aether/internal/wallpaper/models';
import {formatFileSize} from './format';
import {N_, t} from '$lib/i18n/i18n.svelte';

export type SourceId = 'wallhaven' | 'github' | 'local' | 'favorites';

export type ThumbRef =
    | {kind: 'local'; path: string}
    | {kind: 'wallhaven'; url: string}
    | {kind: 'github'; url: string};

export interface WallpaperItem {
    // Dedupe key: the local path or the remote URL.
    key: string;
    source: SourceId;
    // File name.
    name: string;
    // Local path, or remote URL for DownloadWallpaper.
    path: string;
    remote: boolean;
    thumb: ThumbRef;
    width?: number;
    height?: number;
    size?: number;
    // The main detail text of the card.
    detail: string;
    // Target of `Open source page`.
    sourcePage?: string;
    wallhavenId?: string;
    // 'local' | 'wallhaven' | 'github', or '' for an old favorite.
    favoriteType: string;
    favoriteData: Record<string, unknown>;
}

const SOURCE_NAMES: Record<string, string> = {
    wallhaven: 'Wallhaven',
    github: 'GitHub',
    local: N_('Local'),
    favorites: N_('Favorites'),
};

export function isRemotePath(path: string): boolean {
    return path.startsWith('http://') || path.startsWith('https://');
}

// The name that the card and the details panel show for the origin of an item.
// A favorite shows the source where the user found it.
export function sourceName(item: WallpaperItem): string {
    if (item.source === 'favorites')
        return t(SOURCE_NAMES[item.favoriteType] ?? SOURCE_NAMES.favorites);
    return t(SOURCE_NAMES[item.source]);
}

function parseResolution(
    resolution: string | undefined
): {width: number; height: number} | undefined {
    const match = /^(\d+)\s*x\s*(\d+)$/i.exec(resolution ?? '');
    return match
        ? {width: Number(match[1]), height: Number(match[2])}
        : undefined;
}

export function formatResolution(width: number, height: number): string {
    return `${width} × ${height}`;
}

export function fromLocal(wp: wallpaper.WallpaperInfo): WallpaperItem {
    return {
        key: wp.path,
        source: 'local',
        name: wp.name,
        path: wp.path,
        remote: false,
        thumb: {kind: 'local', path: wp.path},
        size: wp.size,
        detail: formatFileSize(wp.size),
        favoriteType: 'local',
        favoriteData: {name: wp.name},
    };
}

export function fromWallhaven(wp: wallhaven.WallpaperInfo): WallpaperItem {
    const dims = parseResolution(wp.resolution);
    return {
        key: wp.path || wp.id,
        source: 'wallhaven',
        name: wp.id,
        path: wp.path,
        remote: true,
        thumb: {
            kind: 'wallhaven',
            url:
                wp.thumbs?.large ||
                wp.thumbs?.original ||
                wp.thumbs?.small ||
                '',
        },
        width: dims?.width,
        height: dims?.height,
        size: wp.file_size,
        detail: dims ? formatResolution(dims.width, dims.height) : '',
        sourcePage: `https://wallhaven.cc/w/${wp.id}`,
        wallhavenId: wp.id,
        favoriteType: 'wallhaven',
        favoriteData: {
            id: wp.id,
            thumbUrl: wp.thumbs?.small,
            resolution: wp.resolution,
        },
    };
}

export function fromGitHub(image: githubsource.ImageInfo): WallpaperItem {
    return {
        key: image.url,
        source: 'github',
        name: image.name,
        path: image.url,
        remote: true,
        thumb: {kind: 'github', url: image.url},
        size: image.size,
        detail: formatFileSize(image.size),
        favoriteType: 'github',
        favoriteData: {name: image.name},
    };
}

export function fromFavorite(fav: favoritesNs.Favorite): WallpaperItem {
    const data = fav.data ?? {};
    const remote = isRemotePath(fav.path ?? '');
    const thumbUrl = typeof data.thumbUrl === 'string' ? data.thumbUrl : '';
    const dims = parseResolution(data.resolution);
    let thumb: ThumbRef;
    if (thumbUrl.startsWith('http')) thumb = {kind: 'wallhaven', url: thumbUrl};
    else if (remote) thumb = {kind: 'github', url: fav.path};
    else thumb = {kind: 'local', path: fav.path};
    return {
        key: fav.path,
        source: 'favorites',
        name: data.name || data.id || t('Wallpaper'),
        path: fav.path,
        remote,
        thumb,
        width: dims?.width,
        height: dims?.height,
        detail: data.resolution || '',
        sourcePage:
            fav.type === 'wallhaven' && data.id
                ? `https://wallhaven.cc/w/${data.id}`
                : undefined,
        wallhavenId: fav.type === 'wallhaven' ? data.id : undefined,
        favoriteType: fav.type ?? '',
        favoriteData: {...data},
    };
}

// Keeps the order of the lists as given, in the order of the source switch,
// and drops a repeated key.
export function mergeAllSources(
    lists: Record<SourceId, WallpaperItem[]>
): WallpaperItem[] {
    const seen = new Set<string>();
    const merged: WallpaperItem[] = [];
    for (const id of ['wallhaven', 'github', 'local', 'favorites'] as const) {
        for (const item of lists[id] ?? []) {
            if (seen.has(item.key)) continue;
            seen.add(item.key);
            merged.push(item);
        }
    }
    return merged;
}

export function filterByName(
    items: WallpaperItem[],
    text: string
): WallpaperItem[] {
    const needle = text.trim().toLowerCase();
    if (!needle) return items;
    return items.filter(item => item.name.toLowerCase().includes(needle));
}
