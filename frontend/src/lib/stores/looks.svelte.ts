// Looks of the Edit image page: the built-in looks and the custom looks that
// the user saves. Custom looks live in localStorage under
// STORAGE_KEYS.customPresets, in the same format as on `main`.

import {STORAGE_KEYS} from '$lib/constants/storage';
import {N_, t} from '$lib/i18n/i18n.svelte';
import {DEFAULT_FILTERS, type Filters} from '$lib/utils/canvas-filters';

export type Look = {name: string; values: Partial<Filters>};

// The names of the built-in looks are marked English strings. Show them with
// t(). The name of a custom look is the text that the user typed.

/**
 * The look with no filter values. A click on it equals `Reset all`. It is a
 * built-in look, and it is the first one in the list.
 */
export const ORIGINAL_LOOK: Look = {name: N_('Original'), values: {}};

export function isOriginalLook(look: Look): boolean {
    return look === ORIGINAL_LOOK;
}

export const BUILT_IN_LOOKS: readonly Look[] = [
    ORIGINAL_LOOK,
    {
        name: N_('Muted'),
        values: {brightness: 95, contrast: 85, saturation: 60, exposure: -10},
    },
    {
        name: N_('Dramatic'),
        values: {brightness: 90, contrast: 130, saturation: 110},
    },
    {
        name: N_('Soft'),
        values: {brightness: 105, contrast: 90, saturation: 95, exposure: 10},
    },
    {
        name: N_('Vintage'),
        values: {brightness: 95, contrast: 110, saturation: 70, sepia: 30},
    },
    {
        name: N_('Vibrant'),
        values: {
            brightness: 105,
            contrast: 115,
            saturation: 140,
            exposure: 10,
        },
    },
    {
        name: N_('Faded'),
        values: {brightness: 110, contrast: 75, saturation: 65, exposure: 20},
    },
    {name: N_('Cool'), values: {contrast: 105, saturation: 95, hueRotate: 200}},
    {name: N_('Warm'), values: {contrast: 105, saturation: 95, hueRotate: 20}},
    {
        name: N_('Cinematic'),
        values: {
            contrast: 120,
            saturation: 85,
            shadows: 20,
            highlights: -15,
            vignette: 35,
        },
    },
    {
        name: N_('Film'),
        values: {
            contrast: 95,
            saturation: 90,
            grain: 3,
            sepia: 15,
            vignette: 20,
        },
    },
    {
        name: N_('Crisp'),
        values: {contrast: 110, saturation: 105, sharpen: 40, exposure: 5},
    },
    {
        name: N_('Portrait'),
        values: {
            brightness: 102,
            contrast: 95,
            saturation: 92,
            shadows: 15,
            vignette: 25,
        },
    },
    {
        name: N_('Golden Hour'),
        values: {temperature: 40, brightness: 105, saturation: 115, fade: 10},
    },
    {
        name: N_('Nordic'),
        values: {
            temperature: -30,
            contrast: 110,
            saturation: 80,
            fade: 15,
            clarity: 30,
        },
    },
    {
        name: N_('Retro'),
        values: {
            fade: 30,
            saturation: 70,
            contrast: 115,
            grain: 4,
            sepia: 10,
        },
    },
    {
        name: N_('Poster'),
        values: {posterize: 5, contrast: 130, saturation: 140},
    },
    {
        name: N_('Dreamy'),
        values: {blur: 15, brightness: 110, saturation: 80, fade: 20},
    },
    {
        name: N_('Noir'),
        values: {saturation: 0, contrast: 140, grain: 3, vignette: 40},
    },
];

function isLook(value: unknown): value is Look {
    const look = value as Look | null;
    return (
        !!look &&
        typeof look.name === 'string' &&
        !!look.values &&
        typeof look.values === 'object'
    );
}

function readCustomLooks(): Look[] {
    try {
        const raw = localStorage.getItem(STORAGE_KEYS.customPresets);
        if (!raw) return [];
        const parsed = JSON.parse(raw);
        return Array.isArray(parsed) ? parsed.filter(isLook) : [];
    } catch {
        return [];
    }
}

let customLooks = $state<Look[]>(readCustomLooks());

export function getCustomLooks(): Look[] {
    return customLooks;
}

/** Read the list again, for example each time the page opens. */
export function reloadCustomLooks(): void {
    customLooks = readCustomLooks();
}

function persist(): void {
    try {
        localStorage.setItem(
            STORAGE_KEYS.customPresets,
            JSON.stringify(customLooks)
        );
    } catch {
        // Quota exceeded or storage disabled. The list stays in memory.
    }
}

/** The values that differ from the defaults. Saved looks stay small. */
export function filterDiff(filters: Filters): Partial<Filters> {
    const diff: Record<string, unknown> = {};
    const f = filters as unknown as Record<string, unknown>;
    const d = DEFAULT_FILTERS as unknown as Record<string, unknown>;
    for (const key of Object.keys(d)) {
        if (JSON.stringify(f[key]) !== JSON.stringify(d[key])) {
            diff[key] = f[key];
        }
    }
    return diff as Partial<Filters>;
}

/**
 * Save the current filters as a look. A look with the same name is replaced.
 * Returns false when no filter differs from the defaults.
 */
export function saveCustomLook(name: string, filters: Filters): boolean {
    const values = filterDiff(filters);
    if (Object.keys(values).length === 0) return false;
    customLooks = [...customLooks.filter(l => l.name !== name), {name, values}];
    persist();
    return true;
}

export function deleteCustomLook(name: string): void {
    customLooks = customLooks.filter(l => l.name !== name);
    persist();
}

export function exportCustomLooksJson(): string {
    return JSON.stringify(customLooks, null, 2);
}

/** Merge looks from a JSON text. Returns the number of valid looks. */
export function importCustomLooksJson(text: string): number {
    const parsed = JSON.parse(text);
    // The import toast shows this message.
    if (!Array.isArray(parsed)) throw new Error(t('Invalid format'));
    const valid = parsed.filter(isLook);
    const merged = new Map(customLooks.map(l => [l.name, l]));
    for (const look of valid) merged.set(look.name, look);
    customLooks = Array.from(merged.values());
    persist();
    return valid.length;
}

/**
 * A channel curve of a look. A look from main has none, and keeps the current
 * curve. A value that is not a list of [x, y] numbers is ignored.
 */
function channelCurve(
    value: unknown,
    current: [number, number][]
): [number, number][] {
    if (!Array.isArray(value)) return current;
    const valid = value.every(
        p =>
            Array.isArray(p) &&
            p.length === 2 &&
            Number.isFinite(p[0]) &&
            Number.isFinite(p[1])
    );
    return valid ? (value as [number, number][]) : current;
}

/**
 * The filters after a look applies. A look that leaves out the crop, the
 * transform, the strength or the curve keeps the current value of each.
 */
export function applyLook(current: Filters, look: Look): Filters {
    if (isOriginalLook(look)) return {...DEFAULT_FILTERS};
    const v = look.values;
    return {
        ...DEFAULT_FILTERS,
        ...v,
        cropX: v.cropX ?? current.cropX,
        cropY: v.cropY ?? current.cropY,
        cropW: v.cropW ?? current.cropW,
        cropH: v.cropH ?? current.cropH,
        resizeW: v.resizeW ?? current.resizeW,
        resizeH: v.resizeH ?? current.resizeH,
        rotate: v.rotate ?? current.rotate,
        flipH: v.flipH ?? current.flipH,
        flipV: v.flipV ?? current.flipV,
        curvePoints: v.curvePoints ?? current.curvePoints,
        curvePointsR: channelCurve(v.curvePointsR, current.curvePointsR),
        curvePointsG: channelCurve(v.curvePointsG, current.curvePointsG),
        curvePointsB: channelCurve(v.curvePointsB, current.curvePointsB),
        strength: v.strength ?? current.strength,
    };
}

/** True when applying the look changes nothing. */
export function lookMatches(current: Filters, look: Look): boolean {
    const next = applyLook(current, look) as unknown as Record<string, unknown>;
    const now = current as unknown as Record<string, unknown>;
    return Object.keys(DEFAULT_FILTERS).every(
        key => JSON.stringify(next[key]) === JSON.stringify(now[key])
    );
}

/**
 * The number of filter keys that differ from the defaults. The crop counts as
 * 1 and the resize counts as 1.
 */
export function countAdjustments(filters: Filters): number {
    const f = filters as unknown as Record<string, unknown>;
    const d = DEFAULT_FILTERS as unknown as Record<string, unknown>;
    const cropKeys = ['cropX', 'cropY', 'cropW', 'cropH'];
    const resizeKeys = ['resizeW', 'resizeH'];
    const differs = (key: string) =>
        JSON.stringify(f[key]) !== JSON.stringify(d[key]);
    let n = 0;
    for (const key of Object.keys(d)) {
        if (cropKeys.includes(key) || resizeKeys.includes(key)) continue;
        if (differs(key)) n++;
    }
    if (cropKeys.some(differs)) n++;
    if (resizeKeys.some(differs)) n++;
    return n;
}
