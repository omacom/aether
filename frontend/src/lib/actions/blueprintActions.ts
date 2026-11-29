import type {Blueprint} from '$lib/types/theme';
import {setActiveTab, setLiveApply, showToast} from '$lib/stores/ui.svelte';
import {noteLoaded} from '$lib/stores/activeTheme.svelte';
import {applyTheme} from '$lib/actions/themeActions';
import {
    setPalette,
    setExtendedColors,
    setNativeColors,
    setIconTheme,
    setLightMode,
    setWallpaperPath,
    setWallpaperBlur,
    setAppOverrides,
    setAdditionalImages,
    setLastExtractedPath,
    setLockedColor,
    dedupeAdditionalImages,
    getThemeSignature,
} from '$lib/stores/theme.svelte';

export interface LoadBlueprintOptions {
    // Show the Editor after the load. The default is true.
    navigate?: boolean;
    // Show the load toast. The default is true.
    toast?: boolean;
}

export function loadBlueprintIntoEditor(
    bp: Blueprint,
    options: LoadBlueprintOptions = {}
): void {
    const {navigate = true, toast = true} = options;
    const colors = bp.palette?.colors;
    if (
        colors?.length !== 16 ||
        colors.some(color => !/^#[0-9a-f]{6}$/i.test(color))
    ) {
        throw new Error('Blueprint must contain 16 valid hex colors');
    }

    // Loading is a review action, never an implicit desktop apply. The saved
    // colors are already adjusted; without saved bases they become a fresh base.
    setLiveApply(false);
    setPalette(colors);
    setExtendedColors(bp.palette.extendedColors ?? {});
    setNativeColors(bp.palette.nativeColors ?? {});
    setIconTheme(bp.iconTheme, true);
    setLightMode(
        bp.palette.mode ? bp.palette.mode === 'light' : !!bp.palette.lightMode
    );
    setWallpaperPath(bp.palette.wallpaper ?? '');
    setWallpaperBlur(!!bp.palette.wallpaperBlur, true);
    setAppOverrides(bp.appOverrides ?? {});
    // Blueprints can list the same wallpaper twice, or two wallpapers sharing a
    // filename; the backend stages them into one flat directory and rejects
    // such a set with a basename collision, so drop the unusable entries and
    // tell the user instead of failing the later apply.
    const requestedImages = bp.palette.additionalImages ?? [];
    const uniqueImages = dedupeAdditionalImages(
        requestedImages,
        bp.palette.wallpaper ?? ''
    );
    setAdditionalImages(uniqueImages);
    setLastExtractedPath(bp.palette.wallpaper ?? '');
    for (let i = 0; i < 16; i++) {
        setLockedColor(i, bp.palette.lockedColors?.includes(i) ?? false);
    }
    noteLoaded({kind: 'blueprint', id: bp.name}, getThemeSignature());
    if (navigate) setActiveTab('editor');
    const skippedImages = requestedImages.length - uniqueImages.length;
    if (toast) {
        showToast(
            skippedImages > 0
                ? `Loaded: ${bp.name}. Skipped ${skippedImages} duplicate wallpaper${skippedImages === 1 ? '' : 's'}.`
                : `Loaded: ${bp.name}. Review, then apply when ready.`
        );
    }
}

// The Library `Apply` button: load the blueprint as `Edit` does, stay on the
// Library, then run `Apply only`. A failed apply shows the toast of
// `applyTheme`.
export async function applyBlueprintFromLibrary(bp: Blueprint): Promise<void> {
    try {
        loadBlueprintIntoEditor(bp, {navigate: false, toast: false});
    } catch {
        showToast('Couldn’t load that blueprint');
        return;
    }
    await applyTheme();
}
