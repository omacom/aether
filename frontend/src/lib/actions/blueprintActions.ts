import type {Blueprint} from '$lib/types/theme';
import {t, tn} from '$lib/i18n/i18n.svelte';
import {setActiveTab, setLiveApply, showToast} from '$lib/stores/ui.svelte';
import {noteLoaded} from '$lib/stores/activeTheme.svelte';
import {applyThemeWithout} from '$lib/actions/themeActions';
import {readThemeFiles} from '$lib/actions/themeBackend';
import {askWriteQuestion} from '$lib/stores/writeGate.svelte';
import {lookNotes} from '$lib/utils/themeText';
import {
    setPalette,
    setExtendedColors,
    setNativeColors,
    setLightMode,
    setWallpaperPath,
    setWallpaperBlur,
    setAppOverrides,
    setAdditionalImages,
    setLastExtractedPath,
    setLockedColor,
    dedupeAdditionalImages,
    getThemeSignature,
    getThemeSnapshot,
    getAdjustments,
    getAdditionalImages,
    getAppOverrides,
    getLockedColors,
    clearThemeDocument,
    adoptThemeFiles,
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
        // The command palette shows the message of a failed command.
        throw new Error(t('Blueprint must contain 16 valid hex colors'));
    }

    // Loading is a review action, never an implicit desktop apply. The saved
    // colors are already adjusted; without saved bases they become a fresh base.
    setLiveApply(false);
    setPalette(colors);
    clearThemeDocument();
    setExtendedColors(bp.palette.extendedColors ?? {});
    setNativeColors(bp.palette.nativeColors ?? {});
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
    const files = readThemeFiles(bp);
    adoptThemeFiles(files);
    noteLoaded(
        {kind: 'blueprint', id: bp.name, file: bp.filename},
        getThemeSignature()
    );
    if (navigate) setActiveTab('editor');
    const skippedImages = requestedImages.length - uniqueImages.length;
    if (toast) {
        showToast(
            files.missing?.length
                ? t('Loaded: {name}. Some files are gone.', {name: bp.name})
                : skippedImages > 0
                  ? tn(
                        'Loaded: {name}. Skipped {count} duplicate wallpaper.',
                        'Loaded: {name}. Skipped {count} duplicate wallpapers.',
                        skippedImages,
                        {name: bp.name}
                    )
                  : t('Loaded: {name}. Review, then apply when ready.', {
                        name: bp.name,
                    })
        );
    }
}

// The request of `SaveBlueprint`: the palette on screen, and the theme.toml
// source, other palette and settings when the theme has them.
export function captureBlueprintRequest(name: string) {
    const locked = getLockedColors();
    return {
        ...getThemeSnapshot(),
        name,
        appOverrides: Object.fromEntries(
            Object.entries(getAppOverrides()).map(([app, colors]) => [
                app,
                {...colors},
            ])
        ),
        additionalImages: [...getAdditionalImages()],
        lockedColors: Object.keys(locked)
            .map(Number)
            .filter(index => locked[index]),
        adjustments: {...getAdjustments()},
    };
}

// The Library `Apply` button: load the blueprint as `Edit` does, stay on the
// Library, then run `Apply only`. A failed apply shows the toast of
// `applyTheme`. Gone files are named before anything changes.
export async function applyBlueprintFromLibrary(bp: Blueprint): Promise<void> {
    const {missing = [], lookLeftOut, sourceDamaged} = readThemeFiles(bp);
    if (missing.length) {
        const answer = await askWriteQuestion({
            plan: {
                format: 'colors.toml',
                reason: '',
                ignoredPicks: [],
                lookOnly: false,
                lookLeftOut: [],
                leftOut: [],
                missing,
                needsNewer: false,
                updatesFolder: 'new',
            },
            asks: ['missing-files'],
            live: false,
            canClearSettings: false,
        });
        if (answer !== 'continue') return;
    }
    try {
        loadBlueprintIntoEditor(bp, {navigate: false, toast: false});
    } catch {
        showToast(t('Couldn’t load that blueprint'));
        return;
    }
    for (const note of lookNotes(lookLeftOut ?? [], !!sourceDamaged))
        showToast(note);
    await applyThemeWithout(missing);
}
