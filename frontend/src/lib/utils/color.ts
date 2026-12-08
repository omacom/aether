import {showToast} from '$lib/stores/ui.svelte';
import {contrastRatio, relativeLuminance} from './oklab-shift';

export function isLightRgb(r: number, g: number, b: number): boolean {
    return (r * 299 + g * 587 + b * 114) / 1000 > 128;
}

export function contrastInk(hex: string): string {
    if (!hex || hex.length < 7) return '#ffffff';
    const {r, g, b} = hexToRgb(hex);
    return isLightRgb(r, g, b) ? '#111116' : '#ffffff';
}

export function bestInk(hex: string): string {
    const dark = '#111116';
    const light = '#ffffff';
    return contrastRatio(hex, dark) >= contrastRatio(hex, light) ? dark : light;
}

export function mixColors(a: string, b: string, t: number): string {
    const x = hexToRgb(a);
    const y = hexToRgb(b);
    return rgbToHex(x.r + (y.r - x.r) * t, x.g + (y.g - x.g) * t, x.b + (y.b - x.b) * t);
}

export function isValidHex(hex: string): boolean {
    return typeof hex === 'string' && /^#[0-9a-fA-F]{6}$/.test(hex);
}

export function hexToRgb(hex: string): {r: number; g: number; b: number} {
    if (!hex || hex.length < 7) return {r: 0, g: 0, b: 0};
    return {
        r: parseInt(hex.slice(1, 3), 16),
        g: parseInt(hex.slice(3, 5), 16),
        b: parseInt(hex.slice(5, 7), 16),
    };
}

export function rgbToHex(r: number, g: number, b: number): string {
    return (
        '#' +
        [r, g, b]
            .map(v => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, '0'))
            .join('')
    );
}

export function hexToHsl(hex: string): {h: number; s: number; l: number} {
    if (!hex || hex.length < 7) return {h: 0, s: 0, l: 50};
    const {r: r8, g: g8, b: b8} = hexToRgb(hex);
    const r = r8 / 255;
    const g = g8 / 255;
    const b = b8 / 255;
    const max = Math.max(r, g, b);
    const min = Math.min(r, g, b);
    const l = (max + min) / 2;
    let h = 0;
    let s = 0;
    if (max !== min) {
        const d = max - min;
        s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
        if (max === r) h = ((g - b) / d + (g < b ? 6 : 0)) / 6;
        else if (max === g) h = ((b - r) / d + 2) / 6;
        else h = ((r - g) / d + 4) / 6;
    }
    return {h: h * 360, s: s * 100, l: l * 100};
}

function hue2rgb(p: number, q: number, t: number): number {
    if (t < 0) t += 1;
    if (t > 1) t -= 1;
    if (t < 1 / 6) return p + (q - p) * 6 * t;
    if (t < 1 / 2) return q;
    if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6;
    return p;
}

export function hslToHex(h: number, s: number, l: number): string {
    const hh = (((h % 360) + 360) % 360) / 360;
    const ss = s / 100;
    const ll = l / 100;
    if (ss === 0) return rgbToHex(ll * 255, ll * 255, ll * 255);
    const q = ll < 0.5 ? ll * (1 + ss) : ll + ss - ll * ss;
    const p = 2 * ll - q;
    return rgbToHex(
        hue2rgb(p, q, hh + 1 / 3) * 255,
        hue2rgb(p, q, hh) * 255,
        hue2rgb(p, q, hh - 1 / 3) * 255
    );
}

export function hexToHsv(hex: string): {h: number; s: number; v: number} {
    const {r: r8, g: g8, b: b8} = hexToRgb(hex);
    const r = r8 / 255;
    const g = g8 / 255;
    const b = b8 / 255;
    const max = Math.max(r, g, b);
    const d = max - Math.min(r, g, b);
    let h = 0;
    if (d) {
        if (max === r) h = ((g - b) / d + (g < b ? 6 : 0)) / 6;
        else if (max === g) h = ((b - r) / d + 2) / 6;
        else h = ((r - g) / d + 4) / 6;
    }
    return {h: h * 360, s: max ? (d / max) * 100 : 0, v: max * 100};
}

export function hsvToHex(h: number, s: number, v: number): string {
    const ss = s / 100;
    const vv = v / 100;
    const f = (n: number) => {
        const k = (n + (((h % 360) + 360) % 360) / 60) % 6;
        return (vv - vv * ss * Math.max(0, Math.min(k, 4 - k, 1))) * 255;
    };
    return rgbToHex(f(5), f(3), f(1));
}

export function copyColor(hex: string): void {
    navigator.clipboard
        .writeText(hex)
        .then(() => showToast(`Copied ${hex}`))
        .catch(() => showToast(`Copy failed`));
}

export function wcagAlphaForContrast(
    fg: {r: number; g: number; b: number},
    bg: {r: number; g: number; b: number},
    designAlpha: number,
    targetRatio: number
): number {
    const lbg = relativeLuminance(rgbToHex(bg.r, bg.g, bg.b));
    const ratioAt = (a: number) => {
        const mix = rgbToHex(
            fg.r * a + bg.r * (1 - a),
            fg.g * a + bg.g * (1 - a),
            fg.b * a + bg.b * (1 - a)
        );
        const lc = relativeLuminance(mix);
        return (Math.max(lc, lbg) + 0.05) / (Math.min(lc, lbg) + 0.05);
    };
    if (ratioAt(designAlpha) >= targetRatio) return designAlpha;
    if (ratioAt(1) < targetRatio) return 1;
    let lo = designAlpha;
    let hi = 1;
    for (let i = 0; i < 14; i++) {
        const mid = (lo + hi) / 2;
        if (ratioAt(mid) >= targetRatio) hi = mid;
        else lo = mid;
    }
    return hi;
}
