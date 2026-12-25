import type * as main from '../../../bindings/aether/models';
import {THEME_APPLIED} from '$lib/constants/messages';
import {EXTRACTION_MODES} from '$lib/constants/colors';
import {t, tn} from '$lib/i18n/i18n.svelte';
import {
    showToast,
    getLiveApply,
    getLiveApplySession,
    setApplySaveDialogOpen,
} from '$lib/stores/ui.svelte';
import {
    getIsApplying,
    setIsApplying,
    getIsExtracting,
    getIsAdjusting,
    setIsExtracting,
    getWallpaperPath,
    getWallpaperRevision,
    setWallpaperPath,
    setPaletteFromExtraction,
    getLightMode,
    getAdditionalImages,
    getAppOverrides,
    getThemeSnapshot,
    getThemeSignature,
    getHistorySnapshot,
    restoreHistorySnapshot,
    getThemeRevision,
    invalidateThemeRequests,
    getExtractionMode,
    setExtractionMode,
    setPendingExtractionMode,
    markApplied,
} from '$lib/stores/theme.svelte';
import {getSettings} from '$lib/stores/settings.svelte';
import {onApplySucceeded, clearActive} from '$lib/stores/activeTheme.svelte';
import type {Settings} from '$lib/types/theme';
import {
    undo as historyUndo,
    redo as historyRedo,
    pushRedo,
    pushUndo,
} from '$lib/stores/history.svelte';
import {
    readSavedThemeFolder,
    setSavedThemeFolder,
} from '$lib/stores/themeFolders.svelte';
import {
    getOmarchyCapabilities,
    initOmarchyCapabilities,
} from '$lib/stores/omarchy.svelte';

export function getNativeAppOverrides(): Record<
    string,
    Record<string, string>
> {
    const overrides = getAppOverrides();
    return filterNativeAppOverrides(overrides);
}

function filterNativeAppOverrides(
    overrides: Record<string, Record<string, string>>
) {
    const supported = new Set(getOmarchyCapabilities().overrideApps);
    return Object.fromEntries(
        Object.entries(overrides).filter(([app]) => supported.has(app))
    );
}

export function captureApplyRequest() {
    const settings = getSettings();
    return {
        ...getThemeSnapshot(),
        settings: {...settings, includedApps: {...settings.includedApps}},
    };
}

function countTargetedApps(
    appOverrides: Record<string, Record<string, string>>
): number {
    return Object.values(appOverrides).filter(
        overrides => Object.keys(overrides).length > 0
    ).length;
}

async function runApply(
    request: ReturnType<typeof captureApplyRequest>,
    options: {
        name?: string;
        updateExisting?: boolean;
        isCurrent?: () => boolean;
        // A live preview is not an `Apply`. It never marks a Library item.
        markActive?: boolean;
    } = {}
): Promise<{success: boolean; count: number} | null> {
    const signature = getThemeSignature(request);
    await initOmarchyCapabilities();
    const {ApplyTheme, SaveAndApplyTheme} = await import(
        '../../../bindings/aether/app'
    );
    if (options.isCurrent && !options.isCurrent()) return null;
    const appOverrides = filterNativeAppOverrides(request.appOverrides);
    const payload = {...request, appOverrides};
    const count = countTargetedApps(appOverrides);
    const result =
        options.name !== undefined
            ? await SaveAndApplyTheme({
                  ...payload,
                  name: options.name,
                  updateExisting: !!options.updateExisting,
              } as unknown as main.SaveAndApplyThemeRequest)
            : await ApplyTheme(payload as unknown as main.ApplyThemeRequest);
    if (result?.success) {
        markApplied(signature);
        if (options.markActive !== false) {
            onApplySucceeded(signature);
        }
        document.documentElement.classList.toggle(
            'light-mode',
            request.lightMode
        );
    }
    return {success: !!result?.success, count};
}

export async function applyTheme(): Promise<void> {
    if (getIsApplying()) return;
    const request = captureApplyRequest();
    setIsApplying(true);
    try {
        const result = await runApply(request);
        if (!result) return;
        if (result.success) {
            showToast(
                result.count
                    ? tn(
                          'Theme applied with {count} app override',
                          'Theme applied with {count} app overrides',
                          result.count
                      )
                    : t(THEME_APPLIED)
            );
        } else {
            showToast(
                result.count
                    ? tn(
                          'Theme files generated with {count} app override',
                          'Theme files generated with {count} app overrides',
                          result.count
                      )
                    : t('Theme files generated')
            );
        }
    } catch {
        showToast(t('Couldn’t apply theme — see logs for details'));
    } finally {
        setIsApplying(false);
    }
}

function getSavedThemeFolder(): string {
    return readSavedThemeFolder(getWallpaperPath());
}

// The primary Apply action updates the folder saved for this wallpaper.
// Ctrl+Enter remains an intentional bypass for quickly applying editor state.
export function requestThemeApply(): void {
    if (getIsApplying()) return;
    const savedFolder = getSavedThemeFolder();
    if (savedFolder) {
        saveAndApplyTheme(savedFolder, true);
    } else {
        saveThemeAsNew();
    }
}

export function saveThemeAsNew(): void {
    if (!getIsApplying()) setApplySaveDialogOpen(true);
}

export async function saveAndApplyTheme(
    name: string,
    updateExisting = false,
    request = captureApplyRequest()
): Promise<boolean> {
    if (getIsApplying()) return false;
    setIsApplying(true);
    try {
        const result = await runApply(request, {name, updateExisting});
        if (!result?.success) return false;
        setSavedThemeFolder(request.wallpaperPath, name);
        showToast(
            updateExisting
                ? t('Applied: {name}', {name})
                : t('Saved and applied: {name}', {name})
        );
        return true;
    } catch (e: unknown) {
        showToast(
            typeof e === 'string'
                ? e
                : e instanceof Error
                  ? e.message
                  : t('Could not save and apply the theme')
        );
        return false;
    } finally {
        setIsApplying(false);
    }
}

// Change the background without replacing the active Omarchy theme.
export async function applyWallpaperOnly(originalPath: string): Promise<void> {
    if (getIsApplying() || !originalPath) return;
    const originalRevision = getWallpaperRevision();
    let path = originalPath;
    setIsApplying(true);
    try {
        if (
            originalPath.startsWith('http://') ||
            originalPath.startsWith('https://')
        ) {
            showToast(t('Downloading wallpaper…'));
            const {DownloadWallpaper} = await import(
                '../../../bindings/aether/app'
            );
            path = await DownloadWallpaper(originalPath);
        }
        if (getWallpaperRevision() !== originalRevision) return;
        const {ApplyWallpaperOnly} = await import(
            '../../../bindings/aether/app'
        );
        if (getWallpaperRevision() !== originalRevision) return;
        await ApplyWallpaperOnly(path);
        if (getWallpaperRevision() === originalRevision) setWallpaperPath(path);
        showToast(t('Wallpaper applied'));
    } catch (error: unknown) {
        showToast(
            typeof error === 'string'
                ? error
                : error instanceof Error
                  ? error.message
                  : t('Could not apply the wallpaper')
        );
    } finally {
        setIsApplying(false);
    }
}

// Quieter undo-offering toast for live preview; long enough to react,
// short enough not to pile up during rapid edits.
const LIVE_APPLY_TOAST_MS = 2200;

// Same backend call as applyTheme(), but with a quieter toast that offers
// Undo. Used by the live-preview effect when the user flips on Live Apply.
export async function applyThemeLive(): Promise<
    'applied' | 'canceled' | 'failed'
> {
    if (
        !getLiveApply() ||
        getIsApplying() ||
        getIsAdjusting() ||
        getIsExtracting()
    )
        return 'canceled';
    const session = getLiveApplySession();
    const request = captureApplyRequest();
    const signature = getThemeSignature(request);
    const isCurrent = () =>
        getLiveApply() &&
        session === getLiveApplySession() &&
        signature === getThemeSignature() &&
        !getIsAdjusting() &&
        !getIsExtracting();
    setIsApplying(true);
    try {
        const result = await runApply(request, {isCurrent, markActive: false});
        if (!result) return 'canceled';
        if (result.success) clearActive();
        if (result.success && isCurrent()) {
            const message = result.count
                ? tn(
                      'Live preview applied with {count} app override',
                      'Live preview applied with {count} app overrides',
                      result.count
                  )
                : t('Live preview applied');
            showToast(message, {
                duration: LIVE_APPLY_TOAST_MS,
                action: {label: t('Undo'), run: undoAction},
            });
        }
        return result.success ? 'applied' : 'failed';
    } catch {
        // Stay quiet on transient live-apply failures; the user can hit
        // Apply manually if something is wrong.
        return 'failed';
    } finally {
        setIsApplying(false);
    }
}

export function undoAction(): void {
    const snapshot = historyUndo();
    if (!snapshot) return;
    pushRedo(getHistorySnapshot());
    restoreHistorySnapshot(snapshot);
}

export function redoAction(): void {
    const snapshot = historyRedo();
    if (!snapshot) return;
    pushUndo(getHistorySnapshot());
    restoreHistorySnapshot(snapshot);
}

export async function changeWallpaper(): Promise<void> {
    try {
        const {OpenFileDialog} = await import('../../../bindings/aether/app');
        const path = await OpenFileDialog();
        if (path) {
            setWallpaperPath(path);
            showToast(
                t(
                    'Wallpaper changed. Choose Extract from wallpaper to replace the palette.'
                )
            );
        }
    } catch {
        showToast(t('Couldn’t open the wallpaper picker'));
    }
}

let extractionRequest = 0;

export async function extractColors(
    options: {
        mode?: string;
        allImages?: boolean;
    } = {}
): Promise<void> {
    const path = getWallpaperPath();
    const paths = [path, ...getAdditionalImages()].filter(Boolean);
    if (!options.mode && (!path || getIsExtracting())) return;
    const mode = options.mode ?? getExtractionMode();
    const lightMode = getLightMode();
    const request = ++extractionRequest;
    const revision = invalidateThemeRequests();
    const isCurrent = () =>
        request === extractionRequest && revision === getThemeRevision();
    setPendingExtractionMode(options.mode ?? null);
    setIsExtracting(!!path);
    try {
        const {ExtractColors, ExtractColorsFromImages, SetExtractionMode} =
            await import('../../../bindings/aether/app');
        if (!isCurrent()) return;
        if (options.mode) {
            await SetExtractionMode(mode);
            if (!isCurrent()) return;
        }
        if (!path) {
            setExtractionMode(mode);
            return;
        }
        const result = options.allImages
            ? await ExtractColorsFromImages(paths, lightMode, mode)
            : {palette: await ExtractColors(path, lightMode, mode), skipped: 0};
        if (!isCurrent()) return;
        setPaletteFromExtraction(path, result.palette);
        setExtractionMode(mode);
        if (options.allImages) {
            const used = paths.length - result.skipped;
            showToast(
                result.skipped > 0
                    ? tn(
                          'Blended palette from {count} image ({skipped} skipped)',
                          'Blended palette from {count} images ({skipped} skipped)',
                          used,
                          {skipped: result.skipped}
                      )
                    : tn(
                          'Blended palette from {count} image',
                          'Blended palette from {count} images',
                          used
                      )
            );
            return;
        }
        showToast(
            options.mode
                ? t('Re-extracted with {mode} mode', {
                      mode: t(
                          EXTRACTION_MODES.find(m => m.value === mode)?.label ??
                              mode
                      ),
                  })
                : t('Colors extracted')
        );
    } catch {
        if (isCurrent())
            showToast(t('Couldn’t extract colors from that image'));
    } finally {
        if (request === extractionRequest) {
            setIsExtracting(false);
            setPendingExtractionMode(null);
        }
    }
}
