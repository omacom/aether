export type GroupName = 'all' | 'surfaces' | 'text' | 'ui' | 'ansi';

export interface GroupShift {
    lightness: number;
    chromaScale: number;
    chromaShift: number;
    shiftA: number;
    shiftB: number;
    hueShift: number;
    towardHex?: string;
    towardAmount?: number;
    surfaceSpread?: number;
}

export interface OKLab {
    L: number;
    A: number;
    B: number;
}

export interface OKLCH {
    L: number;
    C: number;
    H: number;
}

export const SURFACE_KEYS = [
    'darker_background',
    'dark_background',
    'background',
    'lighter_background',
] as const;

export const TEXT_KEYS = [
    'foreground',
    'bright_foreground',
    'light_foreground',
    'dark_foreground',
    'muted',
] as const;

export const UI_KEYS = [
    'accent',
    'selection',
    'selection_foreground',
    'cursor',
] as const;

export const ANSI_KEYS = [
    'red',
    'orange',
    'yellow',
    'green',
    'cyan',
    'blue',
    'magenta',
    'brown',
    'bright_red',
    'bright_yellow',
    'bright_green',
    'bright_cyan',
    'bright_blue',
    'bright_magenta',
] as const;

export const ALL_KEYS: readonly string[] = [
    ...SURFACE_KEYS,
    ...TEXT_KEYS,
    ...UI_KEYS,
    ...ANSI_KEYS,
];

export const GROUP_ORDER: readonly GroupName[] = [
    'all',
    'surfaces',
    'text',
    'ui',
    'ansi',
];

export const GROUP_KEYS: Record<GroupName, readonly string[]> = {
    all: ALL_KEYS,
    surfaces: SURFACE_KEYS,
    text: TEXT_KEYS,
    ui: UI_KEYS,
    ansi: ANSI_KEYS,
};

export function zeroShift(): GroupShift {
    return {
        lightness: 0,
        chromaScale: 0,
        chromaShift: 0,
        shiftA: 0,
        shiftB: 0,
        hueShift: 0,
    };
}

export function isZeroShift(s: GroupShift | undefined): boolean {
    if (!s) return true;
    return (
        !s.lightness &&
        !s.chromaScale &&
        !s.chromaShift &&
        !s.shiftA &&
        !s.shiftB &&
        !s.hueShift &&
        (!s.towardHex || !s.towardAmount) &&
        !s.surfaceSpread
    );
}

export function groupOfKey(key: string): Exclude<GroupName, 'all'> | null {
    if ((SURFACE_KEYS as readonly string[]).includes(key)) return 'surfaces';
    if ((TEXT_KEYS as readonly string[]).includes(key)) return 'text';
    if ((UI_KEYS as readonly string[]).includes(key)) return 'ui';
    if ((ANSI_KEYS as readonly string[]).includes(key)) return 'ansi';
    return null;
}

export function isHexColor(value: unknown): value is string {
    return typeof value === 'string' && /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(value);
}

const HEX6 = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i;

export function hexToRGB(hex: string): {r: number; g: number; b: number} {
    const m = HEX6.exec(hex);
    if (!m) return {r: 0, g: 0, b: 0};
    return {
        r: parseInt(m[1], 16),
        g: parseInt(m[2], 16),
        b: parseInt(m[3], 16),
    };
}

function clampByte(v: number): number {
    if (v <= 0) return 0;
    if (v >= 255) return 255;
    return Math.round(v);
}

export function rgbToHex(r: number, g: number, b: number): string {
    return (
        '#' +
        [r, g, b].map(v => clampByte(v).toString(16).padStart(2, '0')).join('')
    );
}

function srgbToLinear(c: number): number {
    return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
}

function linearToSrgb(c: number): number {
    return c <= 0.0031308 ? 12.92 * c : 1.055 * Math.pow(c, 1 / 2.4) - 0.055;
}

export function rgbToOKLab(r255: number, g255: number, b255: number): OKLab {
    const r = srgbToLinear(r255 / 255);
    const g = srgbToLinear(g255 / 255);
    const b = srgbToLinear(b255 / 255);

    const l = 0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b;
    const m = 0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b;
    const s = 0.0883024619 * r + 0.2164557844 * g + 0.6952417517 * b;

    const l_ = Math.cbrt(l);
    const m_ = Math.cbrt(m);
    const s_ = Math.cbrt(s);

    return {
        L: 0.2104542553 * l_ + 0.793617785 * m_ - 0.0040720468 * s_,
        A: 1.9779984951 * l_ - 2.428592205 * m_ + 0.4505937099 * s_,
        B: 0.0259040371 * l_ + 0.7827717662 * m_ - 0.808675766 * s_,
    };
}

export function hexToOKLab(hex: string): OKLab {
    const {r, g, b} = hexToRGB(hex);
    return rgbToOKLab(r, g, b);
}

export function okLabToOKLCH(lab: OKLab): OKLCH {
    const C = Math.sqrt(lab.A * lab.A + lab.B * lab.B);
    let H = (Math.atan2(lab.B, lab.A) * 180) / Math.PI;
    if (H < 0) H += 360;
    return {L: lab.L, C, H};
}

export function oklchToOKLab(lch: OKLCH): OKLab {
    const rad = (lch.H * Math.PI) / 180;
    return {L: lch.L, A: lch.C * Math.cos(rad), B: lch.C * Math.sin(rad)};
}

export function hexToOKLCH(hex: string): OKLCH {
    return okLabToOKLCH(hexToOKLab(hex));
}

function okLabToLinearRGB(lab: OKLab): [number, number, number] {
    const l_ = lab.L + 0.3963377774 * lab.A + 0.2158037573 * lab.B;
    const m_ = lab.L - 0.1055613458 * lab.A - 0.0638541728 * lab.B;
    const s_ = lab.L - 0.0894841775 * lab.A - 1.291485548 * lab.B;

    const l = l_ * l_ * l_;
    const m = m_ * m_ * m_;
    const s = s_ * s_ * s_;

    return [
        4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
        -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
        -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
    ];
}

function inGamut(r: number, g: number, b: number): boolean {
    const eps = 1e-6;
    return (
        r >= -eps &&
        r <= 1 + eps &&
        g >= -eps &&
        g <= 1 + eps &&
        b >= -eps &&
        b <= 1 + eps
    );
}

export function okLabToHexGamutSafe(input: OKLab): string {
    if (input.L <= 0) return '#000000';
    if (input.L >= 1) return '#ffffff';
    const lab = {...input};
    let [r, g, b] = okLabToLinearRGB(lab);
    if (!inGamut(r, g, b)) {
        let lo = 0;
        let hi = 1;
        for (let i = 0; i < 24; i++) {
            const mid = (lo + hi) * 0.5;
            const [cr, cg, cb] = okLabToLinearRGB({
                L: lab.L,
                A: lab.A * mid,
                B: lab.B * mid,
            });
            if (inGamut(cr, cg, cb)) lo = mid;
            else hi = mid;
        }
        lab.A *= lo;
        lab.B *= lo;
        [r, g, b] = okLabToLinearRGB(lab);
    }
    r = Math.max(0, Math.min(1, r));
    g = Math.max(0, Math.min(1, g));
    b = Math.max(0, Math.min(1, b));
    return rgbToHex(
        Math.round(linearToSrgb(r) * 255),
        Math.round(linearToSrgb(g) * 255),
        Math.round(linearToSrgb(b) * 255)
    );
}

export function oklchToHexGamutSafe(lch: OKLCH): string {
    return okLabToHexGamutSafe(oklchToOKLab(lch));
}

export function shiftHex(hex: string, shift: GroupShift): string {
    if (!isHexColor(hex) || isZeroShift(shift)) return hex;

    const lch = hexToOKLCH(hex);
    if (shift.hueShift) lch.H = (lch.H + shift.hueShift + 3600) % 360;
    if (shift.chromaScale) lch.C = Math.max(0, lch.C * (1 + shift.chromaScale));
    if (shift.chromaShift) lch.C = Math.max(0, lch.C + shift.chromaShift);

    const lab = oklchToOKLab(lch);
    if (shift.lightness)
        lab.L = Math.max(0, Math.min(1, lab.L + shift.lightness));
    lab.A += shift.shiftA || 0;
    lab.B += shift.shiftB || 0;

    const amount = shift.towardAmount ?? 0;
    if (amount > 0 && isHexColor(shift.towardHex)) {
        const t = Math.max(0, Math.min(1, amount));
        const target = hexToOKLab(shift.towardHex);
        lab.L += (target.L - lab.L) * t;
        lab.A += (target.A - lab.A) * t;
        lab.B += (target.B - lab.B) * t;
    }

    return okLabToHexGamutSafe(lab);
}

const SPREAD_KEYS = ['darker_background', 'dark_background', 'lighter_background'];

function applySurfaceSpread(
    colors: Record<string, string>,
    spread: number,
    locked: Record<string, boolean>
): void {
    if (!spread) return;
    const bgHex = colors.background;
    if (!isHexColor(bgHex)) return;
    const bg = hexToOKLab(bgHex);
    const factor = Math.max(0.1, 1 + spread);
    for (const key of SPREAD_KEYS) {
        if (locked[key]) continue;
        const hex = colors[key];
        if (!isHexColor(hex)) continue;
        const lab = hexToOKLab(hex);
        lab.L = Math.max(0, Math.min(1, bg.L + (lab.L - bg.L) * factor));
        lab.A = bg.A + (lab.A - bg.A) * factor;
        lab.B = bg.B + (lab.B - bg.B) * factor;
        colors[key] = okLabToHexGamutSafe(lab);
    }
}

export function shiftKeys(
    base: Record<string, string>,
    keys: readonly string[],
    shift: GroupShift,
    locked: Record<string, boolean> = {}
): Record<string, string> {
    const out = {...base};
    if (isZeroShift(shift)) return out;
    for (const key of keys) {
        if (locked[key]) continue;
        const hex = out[key];
        if (hex !== undefined && isHexColor(hex)) out[key] = shiftHex(hex, shift);
    }
    if (shift.surfaceSpread) applySurfaceSpread(out, shift.surfaceSpread, locked);
    return out;
}

export function applyGroupShifts(
    base: Record<string, string>,
    shifts: Partial<Record<string, GroupShift>>,
    locked: Record<string, boolean> = {}
): Record<string, string> {
    const out = {...base};
    for (const group of GROUP_ORDER) {
        const shift = shifts[group];
        if (!shift || isZeroShift(shift)) continue;
        for (const key of GROUP_KEYS[group]) {
            if (locked[key]) continue;
            const hex = out[key];
            if (hex !== undefined && isHexColor(hex))
                out[key] = shiftHex(hex, shift);
        }
        if (shift.surfaceSpread && (group === 'all' || group === 'surfaces')) {
            applySurfaceSpread(out, shift.surfaceSpread, locked);
        }
    }
    return out;
}

export interface AuditOptions {
    minDE: number;
    minFgContrast: number;
    minAnsiContrast: number;
}

export interface ContrastCheck {
    key: string;
    hex: string;
    ratio: number;
    threshold: number;
    grade: ContrastGrade;
    pass: boolean;
}

export interface ClosePair {
    keyA: string;
    hexA: string;
    keyB: string;
    hexB: string;
    deltaE: number;
}

export interface SurfaceStep {
    from: string;
    to: string;
    deltaL: number;
    deltaE: number;
}

export interface AuditReport {
    backgroundHex: string;
    backgroundLuminance: number;
    foregroundHex: string;
    foregroundLuminance: number;
    foregroundContrast: number;
    foregroundGrade: string;
    checks: ContrastCheck[];
    failingContrast: ContrastCheck[];
    closePairs: ClosePair[];
    bluishKeys: string[];
    surfaceSteps: SurfaceStep[];
    pass: boolean;
}

export type ContrastGrade = 'AAA' | 'AA' | 'AA-L' | 'fail';

export const DEFAULT_AUDIT_OPTIONS: AuditOptions = {
    minDE: 10,
    minFgContrast: 7,
    minAnsiContrast: 3,
};

function normalizeOptions(opts?: Partial<AuditOptions>): AuditOptions {
    return {
        minDE: opts?.minDE && opts.minDE > 0 ? opts.minDE : DEFAULT_AUDIT_OPTIONS.minDE,
        minFgContrast:
            opts?.minFgContrast && opts.minFgContrast > 0
                ? opts.minFgContrast
                : DEFAULT_AUDIT_OPTIONS.minFgContrast,
        minAnsiContrast:
            opts?.minAnsiContrast && opts.minAnsiContrast > 0
                ? opts.minAnsiContrast
                : DEFAULT_AUDIT_OPTIONS.minAnsiContrast,
    };
}

export function relativeLuminance(hex: string): number {
    const {r, g, b} = hexToRGB(hex);
    return (
        0.2126 * srgbToLinear(r / 255) +
        0.7152 * srgbToLinear(g / 255) +
        0.0722 * srgbToLinear(b / 255)
    );
}

export function contrastRatio(a: string, b: string): number {
    const la = relativeLuminance(a);
    const lb = relativeLuminance(b);
    return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
}

export function contrastGrade(ratio: number): ContrastGrade {
    if (ratio >= 7) return 'AAA';
    if (ratio >= 4.5) return 'AA';
    if (ratio >= 3) return 'AA-L';
    return 'fail';
}

function cielab(hex: string): [number, number, number] {
    const {r: r8, g: g8, b: b8} = hexToRGB(hex);
    const r = srgbToLinear(r8 / 255);
    const g = srgbToLinear(g8 / 255);
    const b = srgbToLinear(b8 / 255);

    const x = (0.4124 * r + 0.3576 * g + 0.1805 * b) / 0.95047;
    const y = 0.2126 * r + 0.7152 * g + 0.0722 * b;
    const z = (0.0193 * r + 0.1192 * g + 0.9505 * b) / 1.08883;

    const f = (t: number) => (t > 0.008856 ? Math.cbrt(t) : 7.787 * t + 16 / 116);
    const fx = f(x);
    const fy = f(y);
    const fz = f(z);
    return [116 * fy - 16, 500 * (fx - fy), 200 * (fy - fz)];
}

export function deltaE76(a: string, b: string): number {
    const [l1, a1, b1] = cielab(a);
    const [l2, a2, b2] = cielab(b);
    return Math.sqrt((l1 - l2) ** 2 + (a1 - a2) ** 2 + (b1 - b2) ** 2);
}

const BASE_PREFIX = /^(dark|darker|light|lighter|bright)_/;

function baseKeyName(key: string): string {
    return key.replace(BASE_PREFIX, '');
}

export const CONTRAST_CHECK_KEYS: readonly string[] = [
    'foreground',
    'bright_foreground',
    'light_foreground',
    'dark_foreground',
    'muted',
    'accent',
    ...ANSI_KEYS,
];

const CLOSE_PAIR_KEYS = ALL_KEYS.filter(
    k => k !== 'selection_foreground' && k !== 'cursor'
);

const SURFACE_CHAIN = SURFACE_KEYS;

const round = (v: number, digits: number) => {
    const p = 10 ** digits;
    return Math.sign(v) * Math.round(Math.abs(v) * p) / p;
};

export function auditPalette(
    colors: Record<string, string>,
    options?: Partial<AuditOptions>
): AuditReport {
    const opts = normalizeOptions(options);
    const bg = colors.background ?? '';
    const fg = colors.foreground ?? '';
    const bgOk = isHexColor(bg);
    const fgOk = isHexColor(fg);

    const report: AuditReport = {
        backgroundHex: bg,
        backgroundLuminance: bgOk ? round(relativeLuminance(bg) * 100, 1) : 0,
        foregroundHex: fg,
        foregroundLuminance: fgOk ? round(relativeLuminance(fg) * 100, 1) : 0,
        foregroundContrast: 0,
        foregroundGrade: '',
        checks: [],
        failingContrast: [],
        closePairs: [],
        bluishKeys: [],
        surfaceSteps: [],
        pass: false,
    };

    if (bgOk && fgOk) {
        const cr = contrastRatio(fg, bg);
        report.foregroundContrast = round(cr, 2);
        report.foregroundGrade = contrastGrade(cr);
    }

    if (bgOk) {
        for (const key of CONTRAST_CHECK_KEYS) {
            const hex = colors[key];
            if (!isHexColor(hex)) continue;
            const threshold =
                key === 'foreground' ? opts.minFgContrast : opts.minAnsiContrast;
            const cr = contrastRatio(hex, bg);
            const check: ContrastCheck = {
                key,
                hex: hex.toLowerCase(),
                ratio: round(cr, 2),
                threshold,
                grade: contrastGrade(cr),
                pass: cr >= threshold,
            };
            report.checks.push(check);
            if (!check.pass) report.failingContrast.push(check);
        }
    }

    const present = CLOSE_PAIR_KEYS.filter(k => isHexColor(colors[k]));
    for (let i = 0; i < present.length; i++) {
        for (let j = i + 1; j < present.length; j++) {
            const ka = present[i];
            const kb = present[j];
            if (baseKeyName(ka) === baseKeyName(kb)) continue;
            const de = deltaE76(colors[ka], colors[kb]);
            if (de < opts.minDE) {
                report.closePairs.push({
                    keyA: ka,
                    hexA: colors[ka].toLowerCase(),
                    keyB: kb,
                    hexB: colors[kb].toLowerCase(),
                    deltaE: round(de, 1),
                });
            }
        }
    }

    for (const key of ALL_KEYS) {
        const hex = colors[key];
        if (!isHexColor(hex)) continue;
        const {r, g, b} = hexToRGB(hex);
        if (b > r && b > g) report.bluishKeys.push(key);
    }
    report.bluishKeys.sort();

    for (let i = 0; i + 1 < SURFACE_CHAIN.length; i++) {
        const a = SURFACE_CHAIN[i];
        const b = SURFACE_CHAIN[i + 1];
        const ha = colors[a];
        const hb = colors[b];
        if (!isHexColor(ha) || !isHexColor(hb)) continue;
        report.surfaceSteps.push({
            from: a,
            to: b,
            deltaL: round(hexToOKLab(hb).L - hexToOKLab(ha).L, 3),
            deltaE: round(deltaE76(ha, hb), 1),
        });
    }

    report.pass =
        report.failingContrast.length === 0 && report.closePairs.length === 0;
    return report;
}
