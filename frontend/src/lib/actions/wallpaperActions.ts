// The actions of the details panel and the cards. Each action reuses the
// `main` logic of the 4 wallpaper views. A remote item downloads first, and a
// late download never replaces a newer wallpaper choice.
import {
    addAdditionalImage,
    getAdditionalImages,
    getWallpaperRevision,
    setWallpaperPath,
} from '$lib/stores/theme.svelte';
import {setScreen, showToast} from '$lib/stores/ui.svelte';
import {t} from '$lib/i18n/i18n.svelte';
import {toggleFavorite} from '$lib/stores/favorites.svelte';
import {setUseBusy} from '$lib/stores/wallpapers.svelte';
import {getRemoteImageSize} from '$lib/stores/imagecache.svelte';
import {applyWallpaperOnly, extractColors} from '$lib/actions/themeActions';
import {openURL} from '$lib/utils/browser';
import type {WallpaperItem} from '$lib/utils/wallpaper-items';

function downloadFailure(item: WallpaperItem): string {
    return item.source === 'github' || item.favoriteType === 'github'
        ? t('Could not download the wallpaper. Try again.')
        : t('Failed to download wallpaper');
}

// The local path of an item. A remote item downloads first.
async function resolveLocalPath(item: WallpaperItem): Promise<string> {
    if (!item.remote) return item.path;
    const {DownloadWallpaper} = await import('../../../bindings/aether/app');
    return DownloadWallpaper(item.path);
}

// `Use and extract palette`: set the wallpaper, open the Editor and extract.
// These are the `main` `Use` and `Extract` calls in the same order.
export async function useAndExtract(item: WallpaperItem): Promise<void> {
    const revision = getWallpaperRevision();
    setUseBusy(true);
    try {
        let path: string;
        try {
            path = await resolveLocalPath(item);
        } catch {
            showToast(downloadFailure(item));
            return;
        }
        if (revision !== getWallpaperRevision()) return;
        setWallpaperPath(path);
        setScreen('editor');
        await extractColors();
    } finally {
        setUseBusy(false);
    }
}

// `Set as wallpaper only`: the `main` `Apply as wallpaper only`.
export function setWallpaperOnly(item: WallpaperItem): Promise<void> {
    return applyWallpaperOnly(item.path);
}

export async function addExtra(item: WallpaperItem): Promise<void> {
    const revision = getWallpaperRevision();
    let path = item.path;
    if (item.remote) {
        try {
            if (item.source !== 'github')
                showToast(t('Downloading wallpaper...'));
            path = await resolveLocalPath(item);
        } catch {
            showToast(downloadFailure(item));
            return;
        }
        if (revision !== getWallpaperRevision()) return;
    }
    if (getAdditionalImages().includes(path)) {
        showToast(t('Already in additional images'));
        return;
    }
    showToast(
        addAdditionalImage(path)
            ? t('Added to additional images')
            : t('Skipped: the theme already has a wallpaper with that filename')
    );
}

export async function toggleItemFavorite(item: WallpaperItem): Promise<void> {
    try {
        const nowFavorited = await toggleFavorite(
            item.key,
            item.favoriteType,
            item.favoriteData
        );
        if (item.source === 'local')
            showToast(
                nowFavorited
                    ? t('Added to favorites')
                    : t('Removed from favorites')
            );
    } catch (err) {
        console.error('ToggleFavorite failed', err);
        showToast(t('Could not update favorites'));
    }
}

export function openSourcePage(item: WallpaperItem): void {
    if (item.sourcePage) void openURL(item.sourcePage);
}

// The size of the full image, when the item or its loaded thumbnail has it.
export function itemDimensions(
    item: WallpaperItem
): {width: number; height: number} | undefined {
    if (item.width && item.height)
        return {width: item.width, height: item.height};
    if (item.thumb.kind === 'github') return getRemoteImageSize(item.thumb.url);
    return undefined;
}
