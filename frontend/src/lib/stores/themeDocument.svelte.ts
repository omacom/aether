// What the components read and change on a theme beside the palette on screen:
// its two palettes and its look (window) settings.
import type {
    LookKey,
    LookScope,
    LookSettingValue,
    LookSettings,
    LookValue,
    LookValues,
    ThemeMode,
} from '$lib/types/themeToml';
import {
    getDocumentData,
    patchDocument,
    claimSettingStep,
    hasLookValues,
    isParkedEdited,
} from '$lib/stores/themeDocumentState.svelte';
import {
    getPalette,
    getExtendedColors,
    getLightMode,
    getWallpaperPath,
    getAdditionalImages,
    pushHistory,
    switchPalette,
} from '$lib/stores/theme.svelte';
import {getOmarchyCapabilities} from '$lib/stores/omarchy.svelte';

export {
    beginSettingGesture,
    endSettingGesture,
} from '$lib/stores/themeDocumentState.svelte';
export {switchPalette};

export function getShownMode(): ThemeMode {
    return getLightMode() ? 'light' : 'dark';
}

export function hasTwoPalettes(): boolean {
    return !!getDocumentData().parked;
}

export function canAddPalette(): boolean {
    return !!getOmarchyCapabilities().themeToml && !hasTwoPalettes();
}

// The colors of a mode, for the chips of the palette control.
export function getPaletteColors(
    mode: ThemeMode
): {palette: string[]; extendedColors: Record<string, string>} | null {
    if (mode === getShownMode()) {
        return {palette: getPalette(), extendedColors: getExtendedColors()};
    }
    return getDocumentData().parked;
}

// The `Edited` mark of the palette that is not on screen.
export function isOtherPaletteEdited(): boolean {
    const {parked} = getDocumentData();
    return !!parked && isParkedEdited(parked);
}

// Which palettes have this wallpaper. Null in a one-palette theme.
export function getWallpaperScope(path: string): LookScope | null {
    const {parked} = getDocumentData();
    if (!parked) return null;
    const shown = [getWallpaperPath(), ...getAdditionalImages()];
    const other = [parked.wallpaperPath, ...parked.additionalImages];
    if (shown.includes(path) && other.includes(path)) return 'both';
    const mode = getShownMode();
    if (shown.includes(path)) return mode;
    return mode === 'light' ? 'dark' : 'light';
}

export interface ThemeNotesData {
    keptSections: string[];
    leftOut: string[];
    linksLeftOut: string[];
    missing: string[];
    lookLeftOut: string[];
    sourceDamaged: boolean;
    // An Omarchy without theme.toml support: `both` uses the colors.toml,
    // `only` cannot apply the theme.
    needsNewer: 'both' | 'only' | null;
}

export function getThemeNotes(): ThemeNotesData {
    const {
        source,
        keptSections,
        missing,
        linksLeftOut,
        lookLeftOut,
        sourceDamaged,
        applyBlocked,
    } = getDocumentData();
    return {
        lookLeftOut,
        sourceDamaged,
        keptSections,
        leftOut: source?.leftOut ?? [],
        linksLeftOut: [
            ...new Set([...linksLeftOut, ...(source?.linksLeftOut ?? [])]),
        ],
        missing,
        needsNewer:
            !source?.toml || getOmarchyCapabilities().themeToml
                ? null
                : applyBlocked
                  ? 'only'
                  : 'both',
    };
}

export function themeHasWindowFrame(): boolean {
    return getDocumentData().hasFrame;
}

// `terminal.blur` of the theme turns window blur on when blur is not set.
export function getTerminalBlur(mode = getShownMode()): boolean {
    return !!getDocumentData().terminalBlur[mode];
}

// C31: an Omarchy without theme.toml shows the values of a theme read-only,
// and has no Windows view when the theme has none.
export function getLookAvailability(): 'editable' | 'readonly' | 'hidden' {
    if (getOmarchyCapabilities().themeToml) return 'editable';
    return hasLookValues(getDocumentData().look) ? 'readonly' : 'hidden';
}

function emptyLook(): LookSettings {
    return {both: {}, light: {}, dark: {}};
}

// The table of per-mode values that a mode of the editor uses.
function tableOf(mode: ThemeMode): ThemeMode {
    const {parked, baseMode} = getDocumentData();
    return parked ? mode : (baseMode ?? mode);
}

export function resolvedLook(mode = getShownMode()): LookValues {
    const look = getDocumentData().look ?? emptyLook();
    return {...look.both, ...look[tableOf(mode)]};
}

export interface SettingState {
    // The value in force for the shown palette. Absent is `Not set`.
    value?: LookValue;
    // Where it is stored. Null is `Not set`.
    scope: LookScope | null;
    // The modes that a change or clear affects.
    affects: ThemeMode[];
    // The other mode of a two-palette theme, when its value differs.
    other?: {mode: ThemeMode; value?: LookValue};
}

export function getSettingState(key: LookKey): SettingState {
    const look = getDocumentData().look ?? emptyLook();
    const mode = getShownMode();
    const own = look[tableOf(mode)][key];
    const value = own ?? look.both[key];
    const state: SettingState = {
        value,
        scope: own ? mode : value ? 'both' : null,
        affects: [mode],
    };
    if (!hasTwoPalettes()) return state;
    const otherMode: ThemeMode = mode === 'light' ? 'dark' : 'light';
    const otherOwn = look[otherMode][key];
    if (!own && !otherOwn) state.affects = ['light', 'dark'];
    const otherValue = otherOwn ?? look.both[key];
    if (JSON.stringify(otherValue) !== JSON.stringify(value)) {
        state.other = {mode: otherMode, value: otherValue};
    }
    return state;
}

// Writes where the value came from, never a new per-mode value (C27).
function writeSetting(key: LookKey, next: LookValue | undefined): void {
    const current = getDocumentData().look ?? emptyLook();
    const table = tableOf(getShownMode());
    const scope: LookScope = current[table][key] ? table : 'both';
    const previous = current[scope][key];
    if (previous?.state === 'locked') return;
    if (
        next
            ? previous?.state === 'ok' &&
              JSON.stringify(previous.value) === JSON.stringify(next.value)
            : !previous
    )
        return;
    if (claimSettingStep()) pushHistory();
    const values = {...current[scope]};
    if (next) values[key] = next;
    else delete values[key];
    patchDocument({look: {...current, [scope]: values}});
}

// The controls check the range. One call is one undo step, or one per gesture.
export function setSetting(key: LookKey, value: LookSettingValue): void {
    if (getLookAvailability() !== 'editable') return;
    if (typeof value === 'number' && !Number.isFinite(value)) return;
    writeSetting(key, {value, state: 'ok'});
}

export function clearSetting(key: LookKey): void {
    if (getLookAvailability() !== 'editable') return;
    writeSetting(key, undefined);
}

// `Clear window settings`, as one undo step. Values that Aether cannot edit
// stay.
export function clearAllSettings(): boolean {
    const current = getDocumentData().look;
    if (!current) return false;
    const locked = (values: LookValues): LookValues =>
        Object.fromEntries(
            Object.entries(values).filter(([, v]) => v.state === 'locked')
        );
    const next = {
        both: locked(current.both),
        light: locked(current.light),
        dark: locked(current.dark),
    };
    if (JSON.stringify(next) === JSON.stringify(current)) return false;
    pushHistory();
    patchDocument({look: next});
    return true;
}
