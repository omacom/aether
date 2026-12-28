import {
    DEFAULT_PALETTE,
    DEFAULT_ADJUSTMENTS,
    type Adjustments,
} from '$lib/types/theme';
import type {
    BlueprintNotices,
    LookSettings,
    ModeState,
    ThemeDocument,
    ThemeFileFields,
    ThemeMode,
    ThemeSource,
} from '$lib/types/themeToml';
import {
    getDocumentData,
    setDocumentData,
    patchDocument,
    replaceDocument,
    endSettingGesture,
    hasLookValues,
    paletteContent,
    themeFileFields,
    type ParkedPalette,
} from '$lib/stores/themeDocumentState.svelte';
import {
    pushState,
    clearHistory,
    copySnapshot,
    type PendingAdjustment,
    type Snapshot,
} from '$lib/stores/history.svelte';
import {debounce} from '$lib/utils/debounce';
import {tn} from '$lib/i18n/i18n.svelte';
import {
    showToast,
    closeColorPicker,
    getColorPickerNativeKey,
} from '$lib/stores/ui.svelte';
import {completePalette, isLightColor, isValidHex} from '$lib/utils/color';
import {resolveThemeColors} from '$lib/utils/preview-roles';
import {buildCurveLUT, applyCurveToColors} from '$lib/utils/canvas-filters';

// Extraction follows this revision. Adjustment jobs are invalidated separately
// so unrelated wallpaper/light-mode edits do not discard valid calculations.
let themeRevision = 0;
export function getThemeRevision(): number {
    return themeRevision;
}
export function invalidateThemeRequests(cancelAdjustment = true): number {
    if (cancelAdjustment) cancelPendingAdjustment();
    return ++themeRevision;
}

// --- Reactive state ---
let palette = $state<string[]>([...DEFAULT_PALETTE]);
let basePalette = $state<string[]>([...DEFAULT_PALETTE]);
let wallpaperPath = $state<string>('');
let wallpaperBlur = $state(false);
let wallpaperRevision = $state(0);
let blurPreview = $state<{source: string; path: string} | null>(null);
let lightMode = $state<boolean>(false);
let lockedColors = $state<Record<number, boolean>>({});
let selectedColors = $state<Record<number, boolean>>({}); // empty = all selected
let selectedExtColors = $state<Record<string, boolean>>({}); // extended color selection
let adjustments = $state<Adjustments>({...DEFAULT_ADJUSTMENTS});
let extractionMode = $state<string>('normal');
let pendingExtractionMode = $state<string | null>(null);
let pendingAdjustment = $state.raw<PendingAdjustment | null>(null);
let isExtracting = $state<boolean>(false);
let isApplying = $state<boolean>(false);
let additionalImages = $state<string[]>([]);
let appOverrides = $state<Record<string, Record<string, string>>>({});
let nativeColors = $state<Record<string, string>>({});
let paletteCurvePoints = $state<[number, number][]>([]);
// Source path of the most recently extracted palette. Used to decide
// whether per-app template overrides should be cleared on the next
// extraction (a fresh image invalidates color choices made for the
// previous palette).
let lastExtractedPath = $state<string>('');

function initialRoles(
    slots: string[],
    colors: Record<string, string> = {}
): Record<string, string> {
    return {
        ...colors,
        accent: colors.accent || slots[4],
        cursor: colors.cursor || slots[7],
        selection_foreground: colors.selection_foreground || slots[0],
        selection_background: colors.selection_background || slots[7],
    };
}

let extendedColors = $state(initialRoles(DEFAULT_PALETTE));
let baseExtendedColors = $state(initialRoles(DEFAULT_PALETTE));

// --- Derived ---
let themeColors = $derived(
    resolveThemeColors(palette, extendedColors, lightMode)
);

export function getThemeColors(app = ''): Record<string, string> {
    const overrides = app && appOverrides[app];
    return overrides
        ? resolveThemeColors(palette, extendedColors, lightMode, overrides)
        : themeColors;
}

export function isWallpaperSource(): boolean {
    return !!wallpaperPath && wallpaperPath === lastExtractedPath;
}

export function hasThemeContent(): boolean {
    return (
        !!wallpaperPath ||
        lightMode ||
        !!getDocumentData().source ||
        !!getDocumentData().parked ||
        hasLookValues(getDocumentData().look) ||
        palette.some((c, i) => c !== DEFAULT_PALETTE[i]) ||
        !sameSerialized(extendedColors, initialRoles(DEFAULT_PALETTE)) ||
        Object.keys(nativeColors).length > 0 ||
        Object.keys(appOverrides).length > 0
    );
}

// --- Getters ---
export function getPalette(): string[] {
    return palette;
}
export function getBasePalette(): string[] {
    return basePalette;
}
export function getWallpaperPath(): string {
    return wallpaperPath;
}
export function getWallpaperBlur(): boolean {
    return wallpaperBlur;
}
export function getWallpaperRevision(): number {
    return wallpaperRevision;
}
export function getBlurredWallpaperPath(): string {
    return wallpaperBlur && blurPreview?.source === wallpaperPath
        ? blurPreview.path
        : '';
}
export function setBlurredWallpaper(
    source: string,
    path: string,
    revision: number
): void {
    if (
        wallpaperBlur &&
        source === wallpaperPath &&
        revision === wallpaperRevision
    )
        blurPreview = {source, path};
}
export function setWallpaperBlur(enabled: boolean, skipHistory = false): void {
    if (wallpaperBlur === enabled) return;
    endColorEditSessions();
    if (!skipHistory) pushState(getHistorySnapshot());
    wallpaperBlur = enabled;
    wallpaperRevision++;
}
export function getLightMode(): boolean {
    return lightMode;
}
export function getLockedColors(): Record<number, boolean> {
    return lockedColors;
}
export function getSelectedColors(): Record<number, boolean> {
    return selectedColors;
}
export function hasColorSelection(): boolean {
    return Object.values(selectedColors).some(v => v);
}
export function toggleColorSelection(index: number): void {
    invalidateThemeRequests();
    selectedColors = {...selectedColors, [index]: !selectedColors[index]};
}
export function clearColorSelection(): void {
    invalidateThemeRequests();
    selectedColors = {};
    selectedExtColors = {};
}
export function getSelectedExtColors(): Record<string, boolean> {
    return selectedExtColors;
}
export function hasExtColorSelection(): boolean {
    return Object.values(selectedExtColors).some(v => v);
}
export function toggleExtColorSelection(key: string): void {
    invalidateThemeRequests();
    selectedExtColors = {...selectedExtColors, [key]: !selectedExtColors[key]};
}
export function hasAnySelection(): boolean {
    return hasColorSelection() || hasExtColorSelection();
}
export function getAdjustments(): Adjustments {
    return adjustments;
}
export function getExtractionMode(): string {
    return extractionMode;
}
export function getPendingExtractionMode(): string | null {
    return pendingExtractionMode;
}
export function setPendingExtractionMode(mode: string | null): void {
    pendingExtractionMode = mode;
}
export function getIsAdjusting(): boolean {
    return pendingAdjustment !== null;
}
export function getIsExtracting(): boolean {
    return isExtracting;
}
export function getIsApplying(): boolean {
    return isApplying;
}
// The backend copies every background into a single flat `backgrounds/`
// directory. Two different files with the same filename cannot coexist in one
// theme, and the backend rejects the apply with a basename collision. Dedupe
// by full path and by basename before the list reaches the backend. The first
// entry wins, and the primary wallpaper counts as the first entry.
export function imageBasename(path: string): string {
    return path.split(/[\\/]/).pop() ?? path;
}

export function dedupeAdditionalImages(
    images: readonly string[],
    primaryWallpaper: string
): string[] {
    const seenPaths = new Set<string>();
    const seenNames = new Set<string>();
    if (primaryWallpaper) {
        seenPaths.add(primaryWallpaper);
        seenNames.add(imageBasename(primaryWallpaper));
    }
    const unique: string[] = [];
    for (const image of images) {
        if (!image) continue;
        const name = imageBasename(image);
        if (seenPaths.has(image) || seenNames.has(name)) continue;
        seenPaths.add(image);
        seenNames.add(name);
        unique.push(image);
    }
    return unique;
}

function sameStringList(a: readonly string[], b: readonly string[]): boolean {
    return (
        a.length === b.length && a.every((value, index) => value === b[index])
    );
}

// Drops additional images that collide with a new main wallpaper. History
// snapshots do not hold additional images, so undo cannot bring them back.
// Tell the user about each different file that was dropped.
function dropImagesCollidingWith(primary: string): void {
    const kept = dedupeAdditionalImages(additionalImages, primary);
    if (sameStringList(kept, additionalImages)) return;
    const dropped = additionalImages.filter(
        image => image !== primary && !kept.includes(image)
    );
    additionalImages = kept;
    if (dropped.length > 0) {
        showToast(
            tn(
                'Removed {count} additional image with the same filename as the main wallpaper',
                'Removed {count} additional images with the same filename as the main wallpaper',
                dropped.length
            )
        );
    }
}

// Order-independent comparison for values pushed from the backend. Keeping
// `applyBackendState` from rewriting identical maps/slices stops it re-arming
// App's SyncState `$effect` with an unchanged snapshot.
function sameSerialized(a: unknown, b: unknown): boolean {
    return stableStringify(a) === stableStringify(b);
}

function stableStringify(value: unknown): string {
    return JSON.stringify(value, (_key, val: unknown) =>
        val && typeof val === 'object' && !Array.isArray(val)
            ? Object.fromEntries(
                  Object.entries(val as Record<string, unknown>).sort(
                      ([a], [b]) => a.localeCompare(b)
                  )
              )
            : val
    );
}

export function getAdditionalImages(): string[] {
    return additionalImages;
}
export function getExtendedColors(): Record<string, string> {
    return extendedColors;
}
export function getNativeColors(): Record<string, string> {
    return nativeColors;
}
export function getBaseExtendedColors(): Record<string, string> {
    return baseExtendedColors;
}
export function getAppOverrides(): Record<string, Record<string, string>> {
    return appOverrides;
}

export function getHistorySnapshot(whole = false): Snapshot {
    const data = getDocumentData();
    const all =
        whole || !!data.source || !!data.parked || hasLookValues(data.look);
    return copySnapshot({
        wallpaperPath,
        wallpaperBlur,
        lastExtractedPath,
        lightMode,
        nativeColors,
        palette,
        basePalette,
        extendedColors,
        baseExtendedColors,
        appOverrides,
        adjustments,
        paletteCurvePoints,
        extractionMode,
        pendingAdjustment,
        additionalImages: all ? additionalImages : undefined,
        lockedColors: all ? lockedColors : undefined,
        document: data,
    });
}

// True when the snapshot belongs to this theme with the same palettes, so only
// one palette and the look settings differ.
function hasSamePalettes(snapshot: Snapshot): boolean {
    const current = getDocumentData();
    return (
        !!snapshot.document &&
        snapshot.document.id === current.id &&
        !!snapshot.document.parked === !!current.parked
    );
}

// Shows the palette that a history entry changed, before undo or redo reads
// the current state.
export function showPaletteOf(snapshot: Snapshot): void {
    if (hasSamePalettes(snapshot))
        switchPalette(snapshot.lightMode ? 'light' : 'dark');
}

export function restoreHistorySnapshot(snapshot: Snapshot): void {
    showPaletteOf(snapshot);
    invalidateThemeRequests();
    endColorEditSessions();
    endSettingGesture();
    const restored = copySnapshot(snapshot);
    if (hasSamePalettes(restored)) {
        patchDocument({look: restored.document!.look});
    } else if (restored.document) {
        // Another theme, or a palette that was added: bring back all of it.
        closeColorPicker();
        setDocumentData(restored.document);
        additionalImages = restored.additionalImages ?? additionalImages;
        lockedColors = restored.lockedColors ?? lockedColors;
    }
    wallpaperPath = restored.wallpaperPath;
    wallpaperBlur = restored.wallpaperBlur;
    lastExtractedPath = restored.lastExtractedPath;
    lightMode = restored.lightMode;
    setNativeColors(restored.nativeColors);
    blurPreview = null;
    wallpaperRevision++;
    // An undo can bring back a main wallpaper whose filename matches an
    // additional image. Drop those entries so the restored state still applies.
    dropImagesCollidingWith(restored.wallpaperPath);
    palette = restored.palette;
    basePalette = restored.basePalette;
    extendedColors = restored.extendedColors;
    baseExtendedColors = restored.baseExtendedColors;
    appOverrides = restored.appOverrides;
    adjustments = restored.adjustments;
    paletteCurvePoints = restored.paletteCurvePoints;
    extractionMode = restored.extractionMode;
    pendingAdjustment = restored.pendingAdjustment;
    // Only unfinished calculations resume. Recomputing settled snapshots would
    // overwrite manual color edits made after their adjustment was applied.
    if (pendingAdjustment)
        applyPendingAdjustment(getHistorySnapshot(), pendingAdjustment);
}

function cancelPendingAdjustment(): void {
    applyPendingAdjustment.cancel();
    if (!pendingAdjustment) return;
    adjustments = {...pendingAdjustment.previousAdjustments};
    paletteCurvePoints = pendingAdjustment.previousCurvePoints.map(([x, y]) => [
        x,
        y,
    ]);
    pendingAdjustment = null;
}

export function adjustPalette(
    next: Adjustments,
    points: [number, number][] = paletteCurvePoints
): void {
    endColorEditSessions();
    const previous = pendingAdjustment;
    invalidateThemeRequests(false);
    pendingAdjustment = {
        previousAdjustments: {
            ...(previous?.previousAdjustments ?? adjustments),
        },
        previousCurvePoints: (
            previous?.previousCurvePoints ?? paletteCurvePoints
        ).map(([x, y]) => [x, y]),
        lockedColors: {...lockedColors},
        selectedColors: {...selectedColors},
        selectedExtColors: {...selectedExtColors},
    };
    adjustments = {...next};
    paletteCurvePoints = points.map(([x, y]) => [x, y]);
    applyPendingAdjustment(getHistorySnapshot(), pendingAdjustment);
}

// The calculation belongs to editor state, not the sidebar that initiated it.
const applyPendingAdjustment = debounce(
    async (snapshot: Snapshot, job: PendingAdjustment) => {
        const isCurrent = () => pendingAdjustment === job;
        if (!isCurrent()) return;
        const base = snapshot.basePalette;
        const baseExt = snapshot.baseExtendedColors;
        const extKeys = Object.keys(baseExt);
        const paletteSelection = Object.values(job.selectedColors).some(
            Boolean
        );
        const extSelection = Object.values(job.selectedExtColors).some(Boolean);
        const curveLUT = buildCurveLUT(snapshot.paletteCurvePoints);
        try {
            const {AdjustPaletteColors} = await import(
                '../../../bindings/aether/app'
            );
            if (!isCurrent()) return;
            const [result, extResult] = await Promise.all([
                extSelection && !paletteSelection
                    ? null
                    : AdjustPaletteColors(base, snapshot.adjustments),
                paletteSelection && !extSelection
                    ? null
                    : AdjustPaletteColors(
                          Object.values(baseExt),
                          snapshot.adjustments
                      ),
            ]);
            if (!isCurrent()) return;
            if (
                (result !== null &&
                    (!Array.isArray(result) ||
                        result.length !== base.length)) ||
                (extResult !== null &&
                    (!Array.isArray(extResult) ||
                        extResult.length !== extKeys.length))
            ) {
                throw new Error('Incomplete adjustment result');
            }
            // Build both outputs before publishing, and apply selection masks after curves.
            let nextPalette = snapshot.palette;
            let nextExt = snapshot.extendedColors;
            if (result) {
                const curved = curveLUT
                    ? applyCurveToColors(result, curveLUT)
                    : result;
                nextPalette = curved.map((c, i) =>
                    job.lockedColors[i] ||
                    (paletteSelection && !job.selectedColors[i])
                        ? base[i]
                        : c
                );
            }
            if (extResult) {
                const curved = curveLUT
                    ? applyCurveToColors(extResult, curveLUT)
                    : extResult;
                nextExt = Object.fromEntries(
                    extKeys.map((key, i) => [
                        key,
                        extSelection && !job.selectedExtColors[key]
                            ? baseExt[key]
                            : curved[i],
                    ])
                );
            }
            palette = nextPalette;
            extendedColors = nextExt;
            pendingAdjustment = null;
        } catch (e) {
            if (isCurrent()) {
                cancelPendingAdjustment();
                console.error('AdjustPaletteColors failed:', e);
            }
        }
    },
    75
);

// Snapshot of the fields mirrored into Go for IPC reads (aether status) and
// for constructing ApplyThemeRequest/SaveBlueprintRequest payloads.
export function getThemeSnapshot(): ThemeFileFields & {
    palette: string[];
    wallpaperPath: string;
    wallpaperBlur: boolean;
    lightMode: boolean;
    extendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    appOverrides: Record<string, Record<string, string>>;
    additionalImages: string[];
} {
    return {
        palette: [...palette],
        wallpaperPath,
        wallpaperBlur,
        lightMode,
        extendedColors: {...extendedColors},
        nativeColors: {...nativeColors},
        appOverrides: Object.fromEntries(
            Object.entries(appOverrides).map(([app, colors]) => [
                app,
                {...colors},
            ])
        ),
        additionalImages: [...additionalImages],
        ...themeFileFields(),
    };
}

// Snapshot signature is used as a cheap dirty-state and live-apply trigger.
// Field order here is fixed so JSON.stringify is stable across calls. With two
// palettes it is the same for both views, so switching is not an edit.
export function getThemeSignature(snapshot = getThemeSnapshot()): string {
    const {otherMode, look} = snapshot;
    const fields: unknown[] = otherMode
        ? [
              ...[snapshot, otherMode]
                  .sort((a, b) => Number(a.lightMode) - Number(b.lightMode))
                  .map(paletteContent),
              snapshot.appOverrides,
          ]
        : [
              snapshot.palette,
              snapshot.wallpaperPath,
              snapshot.wallpaperBlur,
              snapshot.lightMode,
              snapshot.extendedColors,
              snapshot.nativeColors,
              snapshot.appOverrides,
              snapshot.additionalImages,
          ];
    if (hasLookValues(look)) fields.push(stableStringify(look));
    return JSON.stringify(fields);
}

let lastAppliedSignature = $state<string>('');
export function markApplied(signature = getThemeSignature()): void {
    lastAppliedSignature = signature;
}
export function getLastAppliedSignature(): string {
    return lastAppliedSignature;
}
export function isDirty(): boolean {
    // Empty signature means nothing has been applied yet in this session,
    // so suppress the dirty indicator until the first apply.
    if (!lastAppliedSignature) return false;
    return getThemeSignature() !== lastAppliedSignature;
}
export function getPaletteCurvePoints(): [number, number][] {
    return paletteCurvePoints;
}
export function setPaletteCurvePoints(pts: [number, number][]): void {
    invalidateThemeRequests();
    paletteCurvePoints = pts.map(([x, y]) => [x, y]);
}
export function setAppOverride(
    app: string,
    role: string,
    hex: string,
    recordHistory = false
): void {
    const current = appOverrides[app] || {};
    if (current[role] === hex) return;
    if (recordHistory) {
        endColorEditSessions();
        pushState(getHistorySnapshot());
    }
    appOverrides = {...appOverrides, [app]: {...current, [role]: hex}};
}
export function removeAppOverride(app: string, role: string): void {
    if (!appOverrides[app]?.[role]) return;
    endColorEditSessions();
    pushState(getHistorySnapshot());
    const {[role]: _, ...rest} = appOverrides[app];
    if (Object.keys(rest).length === 0) {
        const {[app]: __, ...remaining} = appOverrides;
        appOverrides = remaining;
    } else {
        appOverrides = {...appOverrides, [app]: rest};
    }
}
export function clearAppOverridesForApp(app: string): void {
    if (!appOverrides[app]) return;
    endColorEditSessions();
    pushState(getHistorySnapshot());
    const {[app]: _, ...remaining} = appOverrides;
    appOverrides = remaining;
}
export function setAppOverrides(
    overrides: Record<string, Record<string, string>>
): void {
    appOverrides = overrides ? {...overrides} : {};
}

// --- Setters ---

// setPalette sets both the display palette AND the base palette.
// Also initializes extended colors from the new palette.
// Pass skipHistory=true when initializing; undo/redo uses restoreHistorySnapshot.

export function setPalette(colors: string[], skipHistory = false): void {
    if (!skipHistory) {
        pushState(getHistorySnapshot());
    }
    invalidateThemeRequests();
    endColorEditSessions();
    palette = completePalette(colors);
    basePalette = [...palette];
    adjustments = {...DEFAULT_ADJUSTMENTS};
    paletteCurvePoints = [];
    if (!skipHistory) {
        lastExtractedPath = '';
        selectedColors = {};
        selectedExtColors = {};
        // Initial state supplies its own extended colors.
        baseExtendedColors = initialRoles(palette);
        extendedColors = {...baseExtendedColors};
    }
}

// A generated palette respects locks. A full theme import supplies its own slots.
export function setGeneratedPalette(colors: string[]): void {
    if (colors.length !== 16 || !colors.every(isValidHex)) {
        throw new Error('Expected 16 hex colors');
    }
    setPalette(colors.map((hex, i) => (lockedColors[i] ? palette[i] : hex)));
}

export function loadPreset(colors: string[]): void {
    setGeneratedPalette(colors);
    setLightMode(isLightColor(palette[0]));
}

// setAdjustedPalette sets only the display palette (from adjustment results).
export function setAdjustedPalette(colors: string[]): void {
    palette = [...colors];
}

// setPaletteFromExtraction is the entry point used by extract flows. It
// drops per-app template overrides when the source image changes, since
// override hex values were chosen relative to the prior palette and tend
// to look out of place on a different wallpaper.
export function setPaletteFromExtraction(path: string, colors: string[]): void {
    const previous = lastExtractedPath;
    setGeneratedPalette(colors);
    if (path && previous && path !== previous) {
        appOverrides = {};
    }
    lastExtractedPath = path;
    setNativeColors({});
}

export function setLastExtractedPath(path: string): void {
    lastExtractedPath = path;
}

// setAdjustedExtendedColors sets only the display extended colors (from adjustment results).
export function setAdjustedExtendedColors(
    colors: Record<string, string>
): void {
    extendedColors = {...colors};
}

// setExtendedColors replaces both the display and base semantic colors when
// loading persisted/imported state. Keeping them aligned lets adjustments use
// explicit roles such as an imported accent instead of the ANSI blue fallback.
export function setExtendedColors(colors: Record<string, string>): void {
    invalidateThemeRequests();
    const next = initialRoles(palette, colors);
    extendedColors = next;
    baseExtendedColors = {...next};
}

export function setNativeColors(colors: Record<string, string>): void {
    nativeColors = colors ? {...colors} : {};
    const key = getColorPickerNativeKey();
    if (key && !isValidHex(nativeColors[key])) closeColorPicker();
}

// Window after the last edit during which subsequent edits are folded
// into the same history snapshot. Long enough for paint-then-tweak,
// short enough that a deliberate next edit gets its own undo step.
const EDIT_SESSION_TIMEOUT_MS = 1000;

// Debounced history push for individual color edits (picker drag)
let colorEditTimer: ReturnType<typeof setTimeout> | null = null;
let editTarget = '';

function beginColorEdit(target: string): void {
    if (target !== editTarget) {
        pushState(getHistorySnapshot());
        editTarget = target;
    }
    if (colorEditTimer) clearTimeout(colorEditTimer);
    colorEditTimer = setTimeout(endColorEditSessions, EDIT_SESSION_TIMEOUT_MS);
}

function endColorEditSessions(): void {
    if (colorEditTimer) clearTimeout(colorEditTimer);
    colorEditTimer = null;
    editTarget = '';
}

export function setColor(index: number, hex: string): void {
    beginColorEdit(`slot:${index}`);
    invalidateThemeRequests();
    // Keep the automatic selection pair attached to the two anchors.
    if (
        (index === 0 || index === 7) &&
        extendedColors.selection_foreground === palette[0] &&
        extendedColors.selection_background === palette[7]
    ) {
        const key =
            index === 0 ? 'selection_foreground' : 'selection_background';
        extendedColors[key] = baseExtendedColors[key] = hex;
    }
    palette[index] = hex;
    basePalette[index] = hex;
    palette = [...palette];
    basePalette = [...basePalette];
}

export function editNativeColor(key: string, hex: string): void {
    if (!isValidHex(nativeColors[key]) || !isValidHex(hex)) return;
    beginColorEdit(`native:${key}`);
    invalidateThemeRequests();
    nativeColors = {...nativeColors, [key]: hex};
}

export function editAppOverride(app: string, role: string, hex: string): void {
    beginColorEdit(`override:${app}:${role}`);
    setAppOverride(app, role, hex);
}

export function setExtendedColor(key: string, hex: string): void {
    beginColorEdit(`extended:${key}`);
    invalidateThemeRequests();
    // The stored default pair differs from the visible pair. Preserve the
    // other half when the user edits the text or its template background.
    if (key === 'selection_foreground' || key === 'selection_background') {
        const other =
            key === 'selection_foreground'
                ? 'selection_background'
                : 'selection_foreground';
        const base = resolveThemeColors(
            basePalette,
            baseExtendedColors,
            lightMode
        );
        // Omarchy uses the actual selection fill for the text.
        const companion =
            other === 'selection_background' && !extendedColors.selection
                ? 'selection'
                : other;
        extendedColors[other] = themeColors[companion];
        baseExtendedColors[other] = base[companion];
    }
    extendedColors = {...extendedColors, [key]: hex};
    baseExtendedColors = {...baseExtendedColors, [key]: hex};
}

// clearExtendedColors removes explicit extended/semantic colors so they revert
// to their derived defaults (the Shades editor's "reset to auto"). Pushes a
// single history entry for the whole batch, so "Reset all" is one undo step.
// No-op for keys that aren't pinned.
export function clearExtendedColors(keys: string[]): void {
    const present = keys.filter(
        k => k in extendedColors || k in baseExtendedColors
    );
    if (present.length === 0) return;
    endColorEditSessions();
    pushState(getHistorySnapshot());
    invalidateThemeRequests();
    const next = {...extendedColors};
    const base = {...baseExtendedColors};
    for (const k of present) {
        delete next[k];
        delete base[k];
    }
    extendedColors = next;
    baseExtendedColors = base;
}

export function clearExtendedColor(key: string): void {
    clearExtendedColors([key]);
}

export function setWallpaperPath(path: string): void {
    wallpaperRevision++;
    wallpaperBlur = false;
    blurPreview = null;
    invalidateThemeRequests(false);
    wallpaperPath = path;
    // An additional image whose filename matches the new wallpaper can never be
    // staged alongside it, so drop it instead of failing the whole apply.
    dropImagesCollidingWith(path);
}
export function setLightMode(enabled: boolean): void {
    // With two palettes the mode is the slot of the palette, never a value.
    if (getDocumentData().parked) return;
    invalidateThemeRequests(false);
    lightMode = enabled;
}

// A manual mode change swaps the base colors without a new extraction. A theme
// with two palettes shows its other palette instead.
export function changePaletteMode(light: boolean): void {
    if (getDocumentData().parked) {
        switchPalette(light ? 'light' : 'dark');
        return;
    }
    if (light === lightMode) return;
    endColorEditSessions();
    pushState(getHistorySnapshot());
    invalidateThemeRequests();
    lightMode = light;
    if (
        isLightColor(palette[0]) === light ||
        lockedColors[0] ||
        lockedColors[7]
    )
        return;
    function swap(colors: string[], ext: Record<string, string>) {
        if (
            ext.selection_foreground === colors[0] &&
            ext.selection_background === colors[7]
        ) {
            [ext.selection_foreground, ext.selection_background] = [
                colors[7],
                colors[0],
            ];
        }
        if (ext.cursor === colors[7]) ext.cursor = colors[0];
        [colors[0], colors[7]] = [colors[7], colors[0]];
    }
    swap(palette, extendedColors);
    swap(basePalette, baseExtendedColors);
}
export function setLockedColor(index: number, locked: boolean): void {
    invalidateThemeRequests();
    lockedColors = {...lockedColors, [index]: locked};
}
export function setAdjustments(adj: Adjustments): void {
    invalidateThemeRequests();
    adjustments = {...adj};
}
export function setExtractionMode(mode: string): void {
    invalidateThemeRequests();
    extractionMode = mode;
}
export function setIsExtracting(v: boolean): void {
    isExtracting = v;
}
export function setIsApplying(v: boolean): void {
    isApplying = v;
}

export function setAdditionalImages(images: string[]): void {
    const unique = dedupeAdditionalImages(images, wallpaperPath);
    if (sameStringList(unique, additionalImages)) return;
    invalidateThemeRequests(false);
    additionalImages = unique;
}

// Returns false when the image repeats a path or a filename that the theme
// already uses, including the main wallpaper.
export function addAdditionalImage(path: string): boolean {
    if (!path || additionalImages.includes(path)) return false;
    const next = dedupeAdditionalImages(
        [...additionalImages, path],
        wallpaperPath
    );
    if (!next.includes(path)) return false;
    invalidateThemeRequests(false);
    additionalImages = next;
    return true;
}

export function removeAdditionalImage(path: string): void {
    invalidateThemeRequests(false);
    additionalImages = additionalImages.filter(p => p !== path);
}

export function swapMainWithAdditional(path: string): void {
    const idx = additionalImages.indexOf(path);
    if (idx === -1) return;
    invalidateThemeRequests(false);
    const oldMain = wallpaperPath;
    const next = [...additionalImages];
    if (oldMain) {
        next[idx] = oldMain;
    } else {
        next.splice(idx, 1);
    }
    setWallpaperPath(path);
    const unique = dedupeAdditionalImages(next, path);
    if (!sameStringList(unique, additionalImages)) additionalImages = unique;
}

// Shape of the editor snapshot the Go backend pushes over the
// `ipc-state-changed` Wails event for IPC remote control.
export interface BackendStatePayload extends BlueprintNotices {
    origin?: 'extract' | 'adjust' | 'set-color' | '';
    palette?: string[];
    extendedColors?: Record<string, string>;
    nativeColors?: Record<string, string>;
    lightMode?: boolean;
    mode?: string;
    wallpaper?: string;
    wallpaperBlur?: boolean;
    adjustments?: Adjustments;
    appOverrides?: Record<string, Record<string, string>>;
    additionalImages?: string[];
    source?: ThemeSource;
    otherMode?: ModeState;
    look?: LookSettings;
}

// Mirrors a backend-pushed snapshot into local state. Values that already
// match local state are skipped, so an equal push does not cancel pending
// theme requests or send the same snapshot back to Go.
export function applyBackendState(state: BackendStatePayload): void {
    // An extraction or edit of the other mode is one of the other palette.
    if (state.origin && state.lightMode !== undefined)
        switchPalette(state.lightMode ? 'light' : 'dark');
    const hasFiles = !!(state.source || state.otherMode || state.look);
    const parked = getDocumentData().parked;
    if (!hasFiles && parked && !state.origin) {
        const differs = (value: unknown, shown: unknown, other: unknown) =>
            value !== undefined &&
            !sameSerialized(value, shown) &&
            !sameSerialized(value, other);
        const newColors = differs(state.palette, palette, parked.palette);
        const newWallpaper = differs(
            state.wallpaper,
            wallpaperPath,
            parked.wallpaperPath
        );
        if (
            !newColors &&
            !newWallpaper &&
            state.lightMode !== undefined &&
            state.lightMode !== lightMode
        ) {
            // A light/dark toggle. The other fields echo the earlier palette.
            switchPalette(state.lightMode ? 'light' : 'dark');
            return;
        }
        // New colors and a new wallpaper are another theme.
        if (
            state.palette &&
            !sameSerialized(state.palette, palette) &&
            state.wallpaper !== undefined &&
            state.wallpaper !== wallpaperPath
        ) {
            pushHistory();
            clearThemeDocument();
        }
    }
    if (hasFiles) {
        pushHistory();
        clearThemeDocument();
    }
    if (
        state.palette &&
        state.palette.length >= 16 &&
        !sameSerialized(state.palette, palette)
    ) {
        if (state.origin === 'adjust' || state.origin === 'set-color') {
            // A remote edit keeps the extraction source and the unadjusted
            // values of the other slots. Only a new palette resets them.
            endColorEditSessions();
            pushState(getHistorySnapshot());
            invalidateThemeRequests();
            if (state.origin === 'set-color') {
                basePalette = state.palette.map((hex, index) =>
                    hex === palette[index] ? basePalette[index] : hex
                );
            }
            setAdjustedPalette(state.palette);
        } else {
            setPalette(state.palette);
        }
    }
    if (state.origin === 'extract') lastExtractedPath = state.wallpaper ?? '';
    if (
        state.extendedColors &&
        !sameSerialized(state.extendedColors, extendedColors)
    ) {
        setExtendedColors(state.extendedColors);
    }
    if (
        state.nativeColors &&
        !sameSerialized(state.nativeColors, nativeColors)
    ) {
        setNativeColors(state.nativeColors);
    }
    if (state.lightMode !== undefined && state.lightMode !== lightMode)
        setLightMode(state.lightMode);
    if (state.mode && state.mode !== extractionMode)
        setExtractionMode(state.mode);
    if (state.wallpaper !== undefined && state.wallpaper !== wallpaperPath) {
        setWallpaperPath(state.wallpaper);
    }
    if (state.wallpaperBlur !== undefined) {
        setWallpaperBlur(state.wallpaperBlur, true);
    }
    if (state.adjustments && !sameSerialized(state.adjustments, adjustments)) {
        setAdjustments(state.adjustments);
    }
    if (
        state.appOverrides &&
        !sameSerialized(state.appOverrides, appOverrides)
    ) {
        setAppOverrides(state.appOverrides);
    }
    if (state.additionalImages) setAdditionalImages(state.additionalImages);
    if (hasFiles) adoptThemeFiles(state);
}

// --- Shuffle (experimental) ---
// Randomly reassigns ANSI color roles 1-6 (and their bright counterparts 9-14).
// Locked colors are excluded from the shuffle.
export function shufflePalette(): void {
    const indices = [1, 2, 3, 4, 5, 6];
    const unlocked = indices.filter(
        i => !lockedColors[i] && !lockedColors[i + 8]
    );
    if (unlocked.length < 2) return; // nothing to shuffle
    endColorEditSessions();
    pushState(getHistorySnapshot());
    invalidateThemeRequests();

    // Fisher-Yates shuffle on unlocked indices
    const colors = unlocked.map(i => palette[i]);
    const brights = unlocked.map(i => palette[i + 8]);
    for (let i = colors.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [colors[i], colors[j]] = [colors[j], colors[i]];
        [brights[i], brights[j]] = [brights[j], brights[i]];
    }

    const newPalette = [...palette];
    unlocked.forEach((idx, i) => {
        newPalette[idx] = colors[i];
        newPalette[idx + 8] = brights[i];
    });
    basePalette = [...newPalette];
    palette = [...newPalette];
}

// --- Reset ---
export function reset(): void {
    closeColorPicker();
    invalidateThemeRequests();
    endColorEditSessions();
    clearHistory();
    palette = [...DEFAULT_PALETTE];
    basePalette = [...DEFAULT_PALETTE];
    wallpaperPath = '';
    wallpaperBlur = false;
    wallpaperRevision++;
    blurPreview = null;
    lightMode = false;
    lockedColors = {};
    selectedColors = {};
    selectedExtColors = {};
    adjustments = {...DEFAULT_ADJUSTMENTS};
    extractionMode = 'normal';
    pendingExtractionMode = null;
    additionalImages = [];
    extendedColors = initialRoles(DEFAULT_PALETTE);
    baseExtendedColors = {...extendedColors};
    appOverrides = {};
    nativeColors = {};
    paletteCurvePoints = [];
    lastExtractedPath = '';
    endSettingGesture();
    replaceDocument();
}

// --- theme.toml documents ---

// One undo step for a change that no color setter records.
export function pushHistory(whole = false): void {
    endColorEditSessions();
    pushState(getHistorySnapshot(whole));
}

// Drops the source, the other palette and the look settings of the theme.
export function clearThemeDocument(): void {
    endSettingGesture();
    replaceDocument();
}

function parkShownPalette(): ParkedPalette {
    return {
        lightMode,
        palette: [...palette],
        basePalette: [...basePalette],
        extendedColors: {...extendedColors},
        baseExtendedColors: {...baseExtendedColors},
        nativeColors: {...nativeColors},
        wallpaperPath,
        wallpaperBlur,
        additionalImages: [...additionalImages],
        adjustments: {...adjustments},
        paletteCurvePoints: paletteCurvePoints.map(([x, y]) => [x, y]),
        lockedColors: {...lockedColors},
        lastExtractedPath,
    };
}

function showParkedPalette(next: ParkedPalette): void {
    lightMode = next.lightMode;
    palette = [...next.palette];
    basePalette = [...next.basePalette];
    extendedColors = {...next.extendedColors};
    baseExtendedColors = {...next.baseExtendedColors};
    nativeColors = {...next.nativeColors};
    wallpaperPath = next.wallpaperPath;
    wallpaperBlur = next.wallpaperBlur;
    additionalImages = [...next.additionalImages];
    adjustments = {...next.adjustments};
    paletteCurvePoints = next.paletteCurvePoints.map(([x, y]) => [x, y]);
    lockedColors = {...next.lockedColors};
    lastExtractedPath = next.lastExtractedPath;
    selectedColors = {};
    selectedExtColors = {};
    blurPreview = null;
    wallpaperRevision++;
}

// Shows the other palette of a two-palette theme. It is not an edit and no undo
// step. Returns false when there is nothing to switch to.
export function switchPalette(mode: ThemeMode): boolean {
    const next = getDocumentData().parked;
    if (!next || (mode === 'light') === lightMode) return false;
    endColorEditSessions();
    endSettingGesture();
    invalidateThemeRequests();
    closeColorPicker();
    const parked = parkShownPalette();
    showParkedPalette(next);
    patchDocument({parked});
    return true;
}

function fromModeState(state: ModeState): ParkedPalette {
    const slots = completePalette(state.palette ?? []);
    const ext = initialRoles(slots, state.extendedColors ?? {});
    return {
        lightMode: state.lightMode,
        palette: slots,
        basePalette:
            state.basePalette?.length === 16
                ? [...state.basePalette]
                : [...slots],
        extendedColors: ext,
        baseExtendedColors: {...ext},
        nativeColors: {...state.nativeColors},
        wallpaperPath: state.wallpaperPath ?? '',
        wallpaperBlur: !!state.wallpaperBlur,
        additionalImages: dedupeAdditionalImages(
            state.additionalImages ?? [],
            state.wallpaperPath ?? ''
        ),
        adjustments: {...DEFAULT_ADJUSTMENTS, ...state.adjustments},
        paletteCurvePoints: [],
        lockedColors: Object.fromEntries(
            (state.lockedColors ?? []).map(index => [index, true])
        ),
        lastExtractedPath: state.wallpaperPath ?? '',
    };
}

// Pictures that are gone leave the editor, so that a write works and the empty
// wallpaper shows. The notes name them.
function dropGonePictures(
    gone: Set<string>,
    parked: ParkedPalette | null
): void {
    if (!gone.size) return;
    if (gone.has(wallpaperPath)) {
        wallpaperPath = '';
        wallpaperBlur = false;
        blurPreview = null;
        lastExtractedPath = '';
        wallpaperRevision++;
    }
    additionalImages = additionalImages.filter(path => !gone.has(path));
    if (!parked) return;
    if (gone.has(parked.wallpaperPath)) {
        parked.wallpaperPath = parked.lastExtractedPath = '';
        parked.wallpaperBlur = false;
    }
    parked.additionalImages = parked.additionalImages.filter(
        path => !gone.has(path)
    );
}

// Takes the theme.toml fields and notices that came with the palette on screen,
// from a blueprint or the backend. Call it after the palette is in place.
export function adoptThemeFiles(
    fields: ThemeFileFields & BlueprintNotices
): void {
    const parked = fields.otherMode ? fromModeState(fields.otherMode) : null;
    // The palette on screen is the slot that the other palette does not fill.
    if (parked) parked.lightMode = !lightMode;
    const missing = fields.missing ?? [];
    dropGonePictures(new Set(missing), parked);
    // A palette that was saved without edits has no `Edited` mark.
    const baselines: Partial<Record<ThemeMode, string>> = {};
    if (parked && !fields.otherMode!.edited) {
        baselines[parked.lightMode ? 'light' : 'dark'] = paletteContent(parked);
        baselines[lightMode ? 'light' : 'dark'] =
            paletteContent(getThemeSnapshot());
    }
    replaceDocument({
        baselines,
        missing,
        lookLeftOut: fields.lookLeftOut ?? [],
        sourceDamaged: !!fields.sourceDamaged,
        keptSections: fields.keptSections ?? [],
        terminalBlur: fields.terminalBlur ?? {},
        hasFrame: !!fields.hasFrame,
        source: fields.source,
        parked,
        look: fields.look && {
            both: {...fields.look.both},
            light: {...fields.look.light},
            dark: {...fields.look.dark},
        },
        baseMode: parked ? null : lightMode ? 'light' : 'dark',
    });
}

// The palette mode C22 adds to a one-palette theme, as one undo step.
export function addParkedPalette(converted: ModeState): void {
    pushHistory(true);
    invalidateThemeRequests();
    closeColorPicker();
    const original = parkShownPalette();
    const originalMode = original.lightMode ? 'light' : 'dark';
    const data = getDocumentData();
    const added = fromModeState(converted);
    added.lightMode = !original.lightMode;
    showParkedPalette(added);
    patchDocument({
        parked: original,
        baselines: {
            [originalMode]:
                data.baselines[originalMode] ?? paletteContent(original),
        },
    });
}

// Puts a loaded theme into the editor, both palettes included. Returns false
// when the shown mode has no usable palette.
export function openThemeDocument(
    theme: ThemeDocument,
    options: {applyBlocked?: boolean} = {}
): boolean {
    const shown = theme.palettes[theme.shownMode];
    if (!shown?.palette.some(isValidHex)) return false;
    const toEditor = (mode: ThemeMode): ModeState => {
        const source = theme.palettes[mode]!;
        const slots = completePalette(source.palette);
        const [main, ...rest] = source.wallpapers.map(item => item.path);
        return {
            lightMode: mode === 'light',
            palette: slots,
            basePalette: slots,
            extendedColors: source.extendedColors,
            nativeColors: source.nativeColors,
            wallpaperPath: main ?? '',
            wallpaperBlur: false,
            additionalImages: rest,
            edited: false,
        };
    };
    pushHistory(true);
    invalidateThemeRequests();
    closeColorPicker();
    endSettingGesture();
    const first = fromModeState(toEditor(theme.shownMode));
    first.lastExtractedPath = '';
    showParkedPalette(first);
    appOverrides = {};
    extractionMode = 'normal';

    const otherMode: ThemeMode = theme.shownMode === 'dark' ? 'light' : 'dark';
    const other = theme.palettes[otherMode]
        ? fromModeState(toEditor(otherMode))
        : null;
    if (other) other.lastExtractedPath = '';
    const baselines: Partial<Record<ThemeMode, string>> = {
        [theme.shownMode]: paletteContent(first),
    };
    if (other) baselines[otherMode] = paletteContent(other);
    replaceDocument({
        source: theme.source,
        parked: other,
        look: theme.look,
        baseMode: other ? null : theme.shownMode,
        baselines,
        terminalBlur: theme.terminalBlur,
        keptSections: theme.keptSections,
        missing: theme.missing,
        linksLeftOut: theme.linksLeftOut ?? [],
        hasFrame: theme.hasFrame,
        applyBlocked: !!options.applyBlocked,
    });
    return true;
}
