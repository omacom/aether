// The window settings of a theme: what the Windows view lists, how a value is
// written and read, and how the preview draws it.
import {N_} from '$lib/i18n/i18n.svelte';
import {resolveThemeColors} from '$lib/utils/preview-roles';
import type {LookKey, LookValue, LookValues} from '$lib/types/themeToml';

export interface NumberDescriptor {
    key: LookKey;
    kind: 'number';
    label: string;
    min: number;
    max: number;
    // Where the slider stops. The field takes the full range.
    soft: number;
    // What the preview draws, and where the first arrow key starts.
    fallback: number;
    unit: 'px' | '%';
    // The stored value times this is the shown value.
    scale: number;
}

export interface ToggleDescriptor {
    key: LookKey;
    kind: 'toggle';
    label: string;
}

export interface GradientDescriptor {
    key: LookKey;
    kind: 'gradient';
    label: string;
    // What Omarchy draws when the border is not set.
    fallback: string;
}

export type SettingDescriptor =
    | NumberDescriptor
    | ToggleDescriptor
    | GradientDescriptor;

export const INACTIVE_BORDER = 'rgba(595959aa)';

function number(
    key: LookKey,
    label: string,
    max: number,
    soft: number,
    fallback: number,
    unit: 'px' | '%' = 'px'
): NumberDescriptor {
    return {
        key,
        kind: 'number',
        label,
        min: 0,
        max,
        soft,
        fallback,
        unit,
        scale: unit === '%' ? 100 : 1,
    };
}

export const SETTING_GROUPS: {
    label: string;
    settings: SettingDescriptor[];
}[] = [
    {
        label: N_('Layout'),
        settings: [
            number('hyprland.gaps_in', N_('Gaps between windows'), 200, 40, 5),
            number(
                'hyprland.gaps_out',
                N_('Gaps at screen edges'),
                200,
                60,
                10
            ),
            number('hyprland.border_size', N_('Border width'), 20, 10, 2),
            number('hyprland.rounding', N_('Corner size'), 40, 40, 0),
        ],
    },
    {
        label: N_('Border colors'),
        settings: [
            {
                key: 'hyprland.active_border',
                kind: 'gradient',
                label: N_('Active border'),
                fallback: 'accent',
            },
            {
                key: 'hyprland.inactive_border',
                kind: 'gradient',
                label: N_('Inactive border'),
                fallback: INACTIVE_BORDER,
            },
        ],
    },
    {
        label: N_('Effects'),
        settings: [
            {
                key: 'hyprland.blur.enabled',
                kind: 'toggle',
                label: N_('Window blur'),
            },
            number('hyprland.blur.size', N_('Blur size'), 64, 20, 8),
            {
                key: 'hyprland.shadow.enabled',
                kind: 'toggle',
                label: N_('Window shadow'),
            },
            number('hyprland.shadow.range', N_('Shadow size'), 100, 60, 4),
        ],
    },
    {
        label: N_('Terminal'),
        settings: [
            number(
                'terminal.opacity',
                N_('Terminal opacity'),
                100,
                100,
                100,
                '%'
            ),
        ],
    },
];

export function settingId(key: string): string {
    return 'setting-' + key.replaceAll('.', '-');
}

// --- Border gradients ---

export interface Gradient {
    // Names from the palette or color literals, as typed.
    colors: string[];
    // In degrees. Null when the source has none.
    angle: number | null;
}

const ANGLE = /^(-?\d{1,3}(?:\.\d+)?)deg$/;

export function parseGradient(text: string): Gradient {
    const gradient: Gradient = {colors: [], angle: null};
    for (const part of text.split(/\s+/).filter(Boolean)) {
        const angle = ANGLE.exec(part);
        if (angle) gradient.angle = Number(angle[1]);
        else gradient.colors.push(part);
    }
    return gradient;
}

export function formatGradient({colors, angle}: Gradient): string {
    const parts = [...colors];
    if (angle !== null) parts.push(`${angle}deg`);
    return parts.join(' ');
}

const HUES = ['red', 'yellow', 'green', 'cyan', 'blue', 'magenta'];
const NAMED = [
    'accent',
    'background',
    'foreground',
    'muted',
    'orange',
    'brown',
    'selection',
    'cursor',
    ...HUES,
    ...HUES.map(hue => 'bright_' + hue),
];

// The colors a gradient can name, for one palette.
export function gradientPalette(
    palette: string[],
    extended: Record<string, string>,
    lightMode: boolean,
    native: Record<string, string> = {}
): Record<string, string> {
    const resolved = resolveThemeColors(palette, extended, lightMode);
    const names: Record<string, string> = {};
    for (const name of NAMED) names[name] = resolved[name];
    for (const shade of ['dark', 'darker', 'lighter']) {
        names[shade + '_bg'] = names[shade + '_background'] =
            resolved[shade + '_bg'];
    }
    for (const shade of ['dark', 'light', 'bright']) {
        names[shade + '_fg'] = names[shade + '_foreground'] =
            resolved[shade + '_fg'];
    }
    names.bg = resolved.bg;
    names.fg = resolved.fg;
    palette.forEach((color, i) => (names['color' + i] = color));
    return {...names, ...native};
}

const LITERAL =
    /^(?:#([0-9a-f]{6}(?:[0-9a-f]{2})?)|rgb\(([0-9a-f]{6})\)|rgba\(([0-9a-f]{8})\))$/i;

// The CSS color of a gradient entry, or null when Omarchy would refuse it.
export function cssColor(
    token: string,
    names: Record<string, string>
): string | null {
    const value = Object.hasOwn(names, token) ? names[token] : token;
    const match = LITERAL.exec(value ?? '');
    return match ? '#' + (match[1] ?? match[2] ?? match[3]) : null;
}

// --- Preview ---

export interface DrawnLook {
    gapsIn: number;
    // Top, right, bottom, left.
    gapsOut: [number, number, number, number];
    border: number;
    rounding: number;
    active: Gradient;
    inactive: Gradient;
    blur: number;
    shadow: number;
    opacity: number;
    // A value was too large to draw as it is.
    capped: boolean;
}

export function drawnLook(look: LookValues, terminalBlur = false): DrawnLook {
    let capped = false;
    const cap = (value: number, max: number) => {
        if (value > max) capped = true;
        return Math.min(value, max);
    };
    const value = (key: LookKey) => look[key]?.value;
    const num = (key: LookKey, fallback: number) => {
        const v = value(key);
        return typeof v === 'number' ? v : fallback;
    };
    const gradient = (key: LookKey, fallback: string) => {
        const v = value(key);
        return parseGradient(typeof v === 'string' ? v : fallback);
    };
    const out = value('hyprland.gaps_out');
    const sides = Array.isArray(out)
        ? out
        : Array<number>(4).fill(num('hyprland.gaps_out', 10));
    const blurOn = value('hyprland.blur.enabled') ?? terminalBlur;
    return {
        gapsIn: cap(num('hyprland.gaps_in', 5) * 2, 60),
        gapsOut: sides.map(side => cap(side, 60)) as DrawnLook['gapsOut'],
        border: cap(num('hyprland.border_size', 2), 12),
        rounding: cap(num('hyprland.rounding', 0), 30),
        active: gradient('hyprland.active_border', 'accent'),
        inactive: gradient('hyprland.inactive_border', INACTIVE_BORDER),
        blur: blurOn ? cap(num('hyprland.blur.size', 8), 24) : 0,
        shadow: value('hyprland.shadow.enabled')
            ? cap(num('hyprland.shadow.range', 4), 40)
            : 0,
        opacity: num('terminal.opacity', 1),
        capped,
    };
}

export function ringBackground(
    {colors, angle}: Gradient,
    names: Record<string, string>
): string {
    const css = colors.map(c => cssColor(c, names) ?? 'transparent');
    if (css.length < 2) css.push(css[0] ?? 'transparent');
    // Hyprland's 0 degrees runs left to right, CSS's runs upward.
    return `linear-gradient(${(angle ?? 0) + 90}deg, ${css.join(', ')})`;
}

export function seeThrough(color: string, opacity: number): string {
    return opacity < 1
        ? `color-mix(in srgb, ${color} ${Math.round(opacity * 100)}%, transparent)`
        : color;
}

// --- Values as text ---

export function hasValues(look: LookValues): boolean {
    return Object.values(look).some(entry => entry?.value !== undefined);
}

export function shownNumber(
    setting: NumberDescriptor,
    entry: LookValue | undefined
): number | null {
    return typeof entry?.value === 'number'
        ? Math.round(entry.value * setting.scale)
        : null;
}
