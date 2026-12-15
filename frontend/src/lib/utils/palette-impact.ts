import {hexToRgb} from './color';
import {t} from '$lib/i18n/i18n.svelte';

// The limits of the design source. A mean channel difference under 3 is not
// visible. From 14 the palette changes in a way that the user must notice.
const NO_CHANGE_BELOW = 3;
const SUBTLE_BELOW = 14;

/**
 * The mean of the absolute R, G and B differences over the color pairs of two
 * palettes. For 16 pairs this is the mean of 48 values.
 */
export function meanChannelDelta(before: string[], after: string[]): number {
    const pairs = Math.min(before.length, after.length);
    if (pairs === 0) return 0;
    let sum = 0;
    for (let i = 0; i < pairs; i++) {
        const a = hexToRgb(before[i]);
        const b = hexToRgb(after[i]);
        sum += Math.abs(a.r - b.r) + Math.abs(a.g - b.g) + Math.abs(a.b - b.b);
    }
    return sum / (pairs * 3);
}

/** The words for a mean channel difference. `strong` is true from 14. */
export function impactLabel(d: number): {text: string; strong: boolean} {
    if (d < NO_CHANGE_BELOW)
        return {text: t('No meaningful change'), strong: false};
    const delta = Math.round(d);
    if (d < SUBTLE_BELOW)
        return {
            text: t('Subtle shift · {delta} avg Δ', {delta}),
            strong: false,
        };
    return {text: t('Strong shift · {delta} avg Δ', {delta}), strong: true};
}
