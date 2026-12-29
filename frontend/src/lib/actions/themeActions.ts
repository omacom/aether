import {THEME_APPLIED} from '$lib/constants/messages';
import {EXTRACTION_MODES} from '$lib/constants/colors';
import {t, tn} from '$lib/i18n/i18n.svelte';
import {
    showToast,
    getLiveApply,
    getLiveApplySession,
    setApplySaveDialogOpen,
    openApplySaveUpdate,
    setEditorView,
    setSettingTarget,
    setScreen,
    setLiveApply,
    closeCommandPalette,
} from '$lib/stores/ui.svelte';
import {closeDialogs} from '$lib/utils/dialogs';
import {fileList} from '$lib/utils/themeText';
import {
    passWriteGate,
    needsOutputPlan,
    fetchPlan,
    filterNativeAppOverrides,
    withoutFiles,
    type WriteRequest,
} from '$lib/actions/writeGate';
import {readThemeFileError, normalizeSource} from '$lib/actions/themeBackend';
import {getWriteError, setWriteError} from '$lib/stores/writeGate.svelte';
import {
    getDocumentData,
    patchDocument,
    paletteContent,
} from '$lib/stores/themeDocumentState.svelte';
import type {OutputPlan, ThemeMode, ThemeSource} from '$lib/types/themeToml';
import {
    showPaletteOf,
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
    switchPalette,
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

export function captureApplyRequest(): WriteRequest {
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

// The saved theme is the new source of the next write, and its palettes have
// no unsaved edits.
function markSaved(
    documentId: number,
    request: WriteRequest,
    source: ThemeSource | undefined
): void {
    const data = getDocumentData();
    if (data.id !== documentId) return;
    const mode = (light: boolean): ThemeMode => (light ? 'light' : 'dark');
    const shown = mode(request.lightMode);
    const baselines = {...data.baselines, [shown]: paletteContent(request)};
    if (request.otherMode) {
        baselines[mode(request.otherMode.lightMode)] = paletteContent(
            request.otherMode
        );
    }
    let {look, baseMode} = data;
    // A save of a one-palette theme in the other mode renames its tables.
    if (!request.otherMode && baseMode && baseMode !== shown) {
        if (look) look = {...look, [shown]: look[baseMode], [baseMode]: {}};
        baseMode = shown;
    }
    patchDocument({
        source: source ?? data.source,
        neovimAtLoad: source
            ? request.settings.selectedNeovimConfig
            : data.neovimAtLoad,
        baselines,
        look,
        baseMode,
    });
}

async function runApply(
    request: WriteRequest,
    options: {
        name?: string;
        updateExisting?: boolean;
        isCurrent?: () => boolean;
        // A live preview is not an `Apply`. It never marks a Library item.
        markActive?: boolean;
        live?: boolean;
        // The plan that the dialog of the caller already showed.
        seenPlan?: OutputPlan;
        accepted?: string[];
    } = {}
): Promise<{
    success: boolean;
    count: number;
    request: WriteRequest;
    leftOut: boolean;
    unusable: string[];
    reason?: string;
} | null> {
    const documentId = getDocumentData().id;
    await initOmarchyCapabilities();
    let plan = options.seenPlan;
    if (!plan && needsOutputPlan(request)) {
        const gate = await passWriteGate(request, {
            name: options.name ?? 'aether',
            recapture: captureApplyRequest,
            undo: undoAction,
            live: options.live,
            isCurrent: options.isCurrent,
            accepted: options.accepted,
        });
        if (gate.kind === 'failed') throw new PlanFailure();
        if (gate.kind !== 'write') return null;
        request = gate.request;
        plan = gate.plan;
    }
    if (plan?.updatesFolder === 'unmanaged' && options.name !== undefined) {
        showToast(unmanagedMessage(options.name));
        return null;
    }
    const signature = getThemeSignature(request);
    const {ApplyTheme, SaveAndApplyTheme} = await import(
        '../../../bindings/aether/app'
    );
    if (options.isCurrent && !options.isCurrent()) return null;
    const appOverrides = filterNativeAppOverrides(request.appOverrides);
    const payload = {
        ...withoutFiles(request, plan?.missing ?? []),
        appOverrides,
    };
    // A pick that this write ignores is not counted as applied.
    const count = countTargetedApps(
        Object.fromEntries(
            Object.entries(appOverrides).filter(
                ([app]) => !plan?.ignoredPicks.includes(app)
            )
        )
    );
    const result =
        options.name !== undefined
            ? await SaveAndApplyTheme({
                  ...payload,
                  name: options.name,
                  updateExisting: !!options.updateExisting,
              })
            : await ApplyTheme(payload);
    const source = normalizeSource(result?.source);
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
    // A save writes the folder even when the activation reports no success.
    if (options.name !== undefined && result) {
        markSaved(documentId, request, source);
    }
    return {
        success: !!result?.success,
        count,
        request,
        // The plan knows which links a save keeps.
        leftOut: plan
            ? !!(plan.leftOut.length || plan.linksLeftOut?.length)
            : !!(source?.leftOut?.length || source?.linksLeftOut?.length),
        unusable: result?.unusable ?? [],
        reason: result?.reason,
    };
}

// Names the additional images that a write left out. After an apply or a save,
// it takes the place of the message of success. After an export, it follows the
// message that names the folder.
export function unusableMessage(files: string[]): string {
    return t(
        'These files are not usable pictures or videos, so they are left out: {files}.',
        {files: fileList(files)}
    );
}

// The live apply session and theme that were told about the last `check-failed`.
let toldLive = '';

// Says that Omarchy's own reader refused the new theme.toml, so the write made
// colors.toml alone. Call it after the write. Live apply says it one time until
// it is turned on again or another theme is open.
export function noteCheckFailed(
    reason: string | undefined,
    live = false
): void {
    if (reason !== 'check-failed') return;
    if (live) {
        const key = `${getLiveApplySession()}:${getDocumentData().id}`;
        if (key === toldLive) return;
        toldLive = key;
    }
    showToast(
        t(
            'Omarchy couldn’t read the new theme.toml, so Aether left it out and wrote colors.toml.'
        ),
        6000
    );
}

class PlanFailure extends Error {}

function planFailureMessage(): string {
    return t('Couldn’t check what would be written. Try again.');
}

function unmanagedMessage(name: string): string {
    return t(
        'Aether didn’t make the folder {name}, so it won’t change it. Choose another name.',
        {name}
    );
}

// Handles the refusals that have their own text. Returns false for others.
export function showWriteRefusal(error: unknown, name = 'aether'): boolean {
    if (error instanceof PlanFailure) {
        showToast(planFailureMessage());
        return true;
    }
    const refusal = readThemeFileError(error);
    if (!refusal) return false;
    if (
        refusal.code === 'recovery-full' ||
        refusal.code === 'unsafe-edit' ||
        refusal.code === 'refused-new'
    ) {
        // Every later write would fail the same way, so live apply stops.
        const liveOff = getLiveApply();
        if (liveOff) setLiveApply(false);
        setWriteError({...refusal, liveOff});
    } else if (refusal.code === 'unmanaged') showToast(unmanagedMessage(name));
    else if (refusal.code === 'activation')
        showToast(t('Couldn’t apply the theme. Your previous theme is back.'));
    else showToast(t('theme.toml is damaged'));
    return true;
}

export function dismissWriteError(): void {
    setWriteError(null);
}

// `Show setting` of the `Nothing was saved` dialog. The section is a table of
// theme.toml, such as `hyprland` or `dark.colors`.
export function showFailedSetting(): void {
    const refusal = getWriteError();
    setWriteError(null);
    if (!refusal) return;
    // A link's confirmation, for one, would stay over the setting.
    closeDialogs();
    closeCommandPalette();
    const tables = (refusal.section ?? '').split('.').filter(Boolean);
    if (tables[0] === 'light' || tables[0] === 'dark')
        switchPalette(tables.shift() as ThemeMode);
    setScreen('editor');
    setEditorView(
        tables[0] === 'hyprland' || tables[0] === 'terminal'
            ? 'windows'
            : 'colors'
    );
    setSettingTarget(
        [...tables, refusal.key].filter(Boolean).join('.') || null
    );
}

// What the plan of the current state says, for dialogs and notes. It writes
// nothing. `name` is the target folder.
export async function planCurrentOutput(
    name = 'aether',
    forExport = false,
    request = captureApplyRequest()
): Promise<OutputPlan> {
    await initOmarchyCapabilities();
    return fetchPlan(request, name, forExport);
}

// Returns the export folder, or null when the user cancels. Pass the plan that
// the dialog showed, so its notices are not asked again. The caller passes
// `reason` to `noteCheckFailed` after its own message.
export async function exportTheme(
    name: string,
    installToOmarchy: boolean,
    seenPlan?: OutputPlan
): Promise<{path: string; unusable?: string[] | null; reason?: string} | null> {
    await initOmarchyCapabilities();
    let request = captureApplyRequest();
    let gateMissing: string[] = [];
    if (!seenPlan) {
        const gate = await passWriteGate(request, {
            name,
            recapture: captureApplyRequest,
            undo: undoAction,
            forExport: true,
        });
        if (gate.kind === 'failed') throw new Error(planFailureMessage());
        if (gate.kind !== 'write') return null;
        request = gate.request;
        gateMissing = gate.plan?.missing ?? [];
    }
    const {ExportTheme} = await import('../../../bindings/aether/app');
    const {settings: _, ...state} = withoutFiles(
        request,
        seenPlan?.missing ?? gateMissing
    );
    try {
        const result = await ExportTheme({
            ...state,
            name,
            installToOmarchy,
            appOverrides: filterNativeAppOverrides(state.appOverrides),
        });
        return (
            result && {
                path: result.themePath,
                unusable: result.unusable,
                reason: result.reason,
            }
        );
    } catch (error) {
        if (showWriteRefusal(error, name)) return null;
        throw error;
    }
}

export async function applyTheme(): Promise<void> {
    await applyThemeWithout([]);
}

// `applyTheme` after the user agreed to go on without the gone files.
export async function applyThemeWithout(accepted: string[]): Promise<void> {
    if (getIsApplying()) return;
    const request = captureApplyRequest();
    setIsApplying(true);
    try {
        const result = await runApply(request, {accepted});
        if (!result) return;
        if (result.unusable.length) {
            showToast(unusableMessage(result.unusable), 6000);
        } else if (result.success) {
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
        noteCheckFailed(result.reason);
    } catch (error) {
        if (!showWriteRefusal(error))
            showToast(
                error instanceof Error ? error.message : String(error),
                6000
            );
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
        const caps = getOmarchyCapabilities();
        if (caps.themeToml || needsOutputPlan(captureApplyRequest()))
            void updateSavedFolder(savedFolder);
        else saveAndApplyTheme(savedFolder, true);
    } else {
        saveThemeAsNew();
    }
}

// The quick update has no dialog of its own, so a folder whose settings it
// would replace opens the update step first (C7).
async function updateSavedFolder(name: string): Promise<void> {
    const request = captureApplyRequest();
    try {
        const plan = await planCurrentOutput(name, false, request);
        if (
            plan.updatesFolder === 'replaces-settings' ||
            plan.updatesFolder === 'unmanaged'
        ) {
            openApplySaveUpdate(name, plan);
            return;
        }
    } catch {
        showToast(planFailureMessage());
        return;
    }
    await saveAndApplyTheme(name, true, request);
}

export function saveThemeAsNew(): void {
    if (!getIsApplying()) setApplySaveDialogOpen(true);
}

export async function saveAndApplyTheme(
    name: string,
    updateExisting = false,
    request = captureApplyRequest(),
    seenPlan?: OutputPlan
): Promise<boolean> {
    if (getIsApplying()) return false;
    setIsApplying(true);
    try {
        const result = await runApply(request, {
            name,
            updateExisting,
            seenPlan,
        });
        if (!result) return false;
        if (result.success) {
            setSavedThemeFolder(result.request.wallpaperPath, name);
            if (result.unusable.length)
                showToast(unusableMessage(result.unusable), 6000);
            else showToast(savedMessage(name, updateExisting, result));
        }
        noteCheckFailed(result.reason);
        return result.success;
    } catch (e: unknown) {
        if (!showWriteRefusal(e, name)) {
            showToast(
                typeof e === 'string'
                    ? e
                    : e instanceof Error
                      ? e.message
                      : t('Could not save and apply the theme')
            );
        }
        return false;
    } finally {
        setIsApplying(false);
    }
}

function savedMessage(
    name: string,
    updateExisting: boolean,
    result: {request: WriteRequest; leftOut: boolean}
): string {
    if (result.leftOut)
        return t('Saved: {name}. Some files were left out.', {name});
    if (result.request.otherMode) {
        return result.request.lightMode
            ? t('Applied in light mode: {name}', {name})
            : t('Applied in dark mode: {name}', {name});
    }
    return updateExisting
        ? t('Applied: {name}', {name})
        : t('Saved and applied: {name}', {name});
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
        const result = await runApply(request, {
            isCurrent,
            markActive: false,
            live: true,
        });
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
        noteCheckFailed(result.reason, true);
        return result.success ? 'applied' : 'failed';
    } catch (error) {
        // Stay quiet on transient live-apply failures; the user can hit
        // Apply manually if something is wrong.
        const code = readThemeFileError(error)?.code;
        if (code && code !== 'unmanaged') showWriteRefusal(error);
        return 'failed';
    } finally {
        setIsApplying(false);
    }
}

export function undoAction(): void {
    const snapshot = historyUndo();
    if (!snapshot) return;
    showPaletteOf(snapshot);
    pushRedo(getHistorySnapshot());
    restoreHistorySnapshot(snapshot);
}

export function redoAction(): void {
    const snapshot = historyRedo();
    if (!snapshot) return;
    showPaletteOf(snapshot);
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
