// The data of the theme that the editor holds, beside the palette on screen:
// its theme.toml source, the palette of the other mode and the look settings.
// The object is immutable: every change replaces it, so history snapshots can
// keep a reference. Components use `themeDocument.svelte.ts`, not this file.
import type {Adjustments} from '$lib/types/theme';
import type {
    LookSettings,
    ModeState,
    ThemeFileFields,
    ThemeMode,
    ThemeSource,
} from '$lib/types/themeToml';
import {getSettings} from '$lib/stores/settings.svelte';

// The palette that is not on screen, with its editor state.
export interface ParkedPalette {
    lightMode: boolean;
    palette: string[];
    basePalette: string[];
    extendedColors: Record<string, string>;
    baseExtendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    wallpaperPath: string;
    wallpaperBlur: boolean;
    additionalImages: string[];
    adjustments: Adjustments;
    paletteCurvePoints: [number, number][];
    lockedColors: Record<number, boolean>;
    lastExtractedPath: string;
}

export interface ThemeDocumentData {
    // Changes when another theme replaces this one.
    id: number;
    source?: ThemeSource;
    parked: ParkedPalette | null;
    look?: LookSettings;
    // The mode of a loaded one-palette theme. Its per-mode look values stay in
    // force when the user changes the mode, as a save renames their tables.
    baseMode: ThemeMode | null;
    // The content of each palette as loaded or last saved.
    baselines: Partial<Record<ThemeMode, string>>;
    terminalBlur: Partial<Record<ThemeMode, boolean>>;
    keptSections: string[];
    missing: string[];
    // Links out of the theme that the load did not take.
    linksLeftOut: string[];
    hasFrame: boolean;
    // What a blueprint load dropped.
    lookLeftOut: string[];
    sourceDamaged: boolean;
    // A theme.toml-only theme on an Omarchy that cannot apply it.
    applyBlocked: boolean;
    neovimAtLoad: string;
}

let nextId = 0;

function emptyDocument(): ThemeDocumentData {
    return {
        id: nextId++,
        parked: null,
        baseMode: null,
        baselines: {},
        terminalBlur: {},
        keptSections: [],
        missing: [],
        linksLeftOut: [],
        hasFrame: false,
        lookLeftOut: [],
        sourceDamaged: false,
        applyBlocked: false,
        neovimAtLoad: getSettings().selectedNeovimConfig,
    };
}

let data = $state.raw<ThemeDocumentData>(emptyDocument());

export function getDocumentData(): ThemeDocumentData {
    return data;
}

export function setDocumentData(next: ThemeDocumentData): void {
    data = next;
}

export function patchDocument(patch: Partial<ThemeDocumentData>): void {
    data = {...data, ...patch};
}

// Another theme takes over: nothing of the earlier one remains.
export function replaceDocument(next: Partial<ThemeDocumentData> = {}): void {
    data = {...emptyDocument(), ...next};
}

// One drag of a look control is one undo step.
let gesture: {pushed: boolean} | null = null;

export function beginSettingGesture(): void {
    gesture = {pushed: false};
}

export function endSettingGesture(): void {
    gesture = null;
}

// Returns false when the running gesture already has its undo step.
export function claimSettingStep(): boolean {
    if (!gesture) return true;
    if (gesture.pushed) return false;
    gesture.pushed = true;
    return true;
}

export function hasLookValues(look: LookSettings | undefined): boolean {
    return (
        !!look &&
        [look.both, look.light, look.dark].some(
            values => Object.keys(values).length > 0
        )
    );
}

function toModeState(parked: ParkedPalette, edited: boolean): ModeState {
    return {
        lightMode: parked.lightMode,
        palette: [...parked.palette],
        basePalette: [...parked.basePalette],
        extendedColors: {...parked.extendedColors},
        nativeColors: {...parked.nativeColors},
        wallpaperPath: parked.wallpaperPath,
        wallpaperBlur: parked.wallpaperBlur,
        additionalImages: [...parked.additionalImages],
        adjustments: {...parked.adjustments},
        lockedColors: Object.keys(parked.lockedColors)
            .map(Number)
            .filter(index => parked.lockedColors[index]),
        edited,
    };
}

// What a palette writes to a theme. It decides the `Edited` mark.
export function paletteContent(palette: {
    palette: string[];
    extendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    wallpaperPath: string;
    wallpaperBlur: boolean;
    additionalImages: string[];
}): string {
    const sorted = (map: Record<string, string>) =>
        Object.entries(map).sort(([a], [b]) => a.localeCompare(b));
    return JSON.stringify([
        palette.palette,
        sorted(palette.extendedColors),
        sorted(palette.nativeColors),
        palette.wallpaperPath,
        palette.wallpaperBlur,
        palette.additionalImages,
    ]);
}

export function isParkedEdited(parked: ParkedPalette): boolean {
    const mode = parked.lightMode ? 'light' : 'dark';
    return data.baselines[mode] !== paletteContent(parked);
}

// The optional theme.toml fields of a request. A theme with one palette and no
// settings has none, so its requests are as before.
export function themeFileFields(): ThemeFileFields {
    const {source, parked, look, neovimAtLoad} = data;
    const fields: ThemeFileFields = {};
    if (source) {
        fields.source = {
            ...source,
            neovimChanged:
                source.neovimChanged ||
                getSettings().selectedNeovimConfig !== neovimAtLoad,
        };
    }
    if (parked) {
        fields.otherMode = toModeState(parked, isParkedEdited(parked));
    }
    if (look) fields.look = look;
    return fields;
}
