import {hexToOklch} from './color';
import {N_} from '$lib/i18n/i18n.svelte';

// The 6 hue swatches of the Wallpapers filter bar. The ranges are OKLCH hue
// angles in degrees. The lower bound is in the range, the upper bound is not.
export type HueId = 'red' | 'yellow' | 'green' | 'cyan' | 'blue' | 'magenta';

export interface HueDef {
    id: HueId;
    // A marked English string. Show it with t().
    label: string;
    // Swatch color.
    hex: string;
    // [from, to) pairs. A range that crosses 0 is 2 pairs.
    ranges: [number, number][];
}

export const HUES: HueDef[] = [
    {
        id: 'red',
        label: N_('Filter red'),
        hex: '#e0607e',
        ranges: [
            [345, 360],
            [0, 40],
        ],
    },
    {
        id: 'yellow',
        label: N_('Filter yellow'),
        hex: '#e8c07d',
        ranges: [[40, 115]],
    },
    {
        id: 'green',
        label: N_('Filter green'),
        hex: '#8fcf9a',
        ranges: [[115, 175]],
    },
    {
        id: 'cyan',
        label: N_('Filter cyan'),
        hex: '#7dcfd8',
        ranges: [[175, 235]],
    },
    {
        id: 'blue',
        label: N_('Filter blue'),
        hex: '#7aa2f7',
        ranges: [[235, 295]],
    },
    {
        id: 'magenta',
        label: N_('Filter magenta'),
        hex: '#c9a5c4',
        ranges: [[295, 345]],
    },
];

export const MIN_WEIGHT = 10;
export const MIN_CHROMA = 0.05;

export interface DominantColor {
    hex: string;
    weight: number;
}

// An entry matches when 1 dominant color has a weight of 10 or more, an OKLCH
// chroma of 0.05 or more and a hue in the range of the swatch.
export function matchesHue(
    colors: DominantColor[] | null | undefined,
    hue: HueId
): boolean {
    const def = HUES.find(h => h.id === hue);
    if (!def || !colors) return false;
    return colors.some(color => {
        if (color.weight < MIN_WEIGHT) return false;
        const {c, h} = hexToOklch(color.hex);
        if (c < MIN_CHROMA) return false;
        return def.ranges.some(([from, to]) => h >= from && h < to);
    });
}
