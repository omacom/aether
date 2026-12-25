import {contrastRatio, darkenRGB, lightenRGB, mixColors} from './color';

export type PreviewRoles = {
    bg: string;
    fg: string;
    muted: string;
    accent: string;
    selection: string;
    dark_bg: string;
    lighter_bg: string;
    dark_fg: string;
    bright_fg: string;
    orange: string;
    red: string;
    green: string;
    yellow: string;
    blue: string;
    magenta: string;
    cyan: string;
    bright_red: string;
    bright_green: string;
    bright_yellow: string;
    bright_blue: string;
    bright_magenta: string;
    bright_cyan: string;
    /** Brackets, commas and dots in aether.nvim. Not in colors.toml. */
    punct: string;
    /** Cursor line background in aether.nvim. Not in colors.toml. */
    cursorline: string;
};

const SLOT_NAMES = [
    'black',
    'red',
    'green',
    'yellow',
    'blue',
    'magenta',
    'cyan',
    'white',
    'bright_black',
    'bright_red',
    'bright_green',
    'bright_yellow',
    'bright_blue',
    'bright_magenta',
    'bright_cyan',
    'bright_white',
];

// Match BuildVariables and RecomputeDerived in internal/template/variables.go.
// App overrides change the inputs, but explicit shade values take precedence.
function derive(
    v: Record<string, string>,
    lightMode: boolean,
    pins: Record<string, string>,
    app = false
) {
    const orange = lightenRGB(v.red, 15);
    const shades: Record<string, string> = {
        bg: v.background,
        fg: v.foreground,
        dark_bg: darkenRGB(v.background, 75),
        darker_bg: darkenRGB(v.background, 50),
        lighter_bg: lightenRGB(v.background, 10),
        dark_fg: darkenRGB(v.foreground, 75),
        light_fg: lightenRGB(v.foreground, 15),
        bright_fg: lightenRGB(v.foreground, 25),
        muted: v.bright_black,
        orange,
        brown: darkenRGB(orange, 60),
    };
    for (const [key, value] of Object.entries(shades)) {
        if (!pins[key]) v[key] = value;
    }

    const defaultPair =
        v.selection_foreground === v.background &&
        v.selection_background === v.foreground;
    if (!pins.selection) {
        v.selection = !defaultPair
            ? v.selection_background
            : lightMode
              ? darkenRGB(v.background, 85)
              : lightenRGB(v.background, 10);
    }
    if (defaultPair) {
        if (!app || !pins.selection_foreground)
            v.selection_foreground = readableText(
                v,
                lightMode ? v.foreground : v.bright_fg,
                v.selection
            );
        if (!app || !pins.selection_background)
            v.selection_background = v.selection;
    }
}

function readableText(
    v: Record<string, string>,
    text: string,
    fill: string,
    ...extra: string[]
): string {
    if (contrastRatio(text, fill) >= 4.5) return text;
    return [text, v.foreground, v.background, ...extra].reduce((best, color) =>
        contrastRatio(color, fill) > contrastRatio(best, fill) ? color : best
    );
}

// Match MatchSelection in internal/template/variables.go.
function matchSelection(
    v: Record<string, string>,
    overrides: Record<string, string>,
    explicitSelection: boolean
) {
    const text = overrides.selection_foreground;
    const fill = overrides.selection_background;
    if (fill && !text) {
        v.selection_foreground = readableText(
            v,
            v.selection_foreground,
            fill,
            v.bright_fg
        );
    }
    if (text && !fill) {
        const ratio = contrastRatio(text, v.selection_background);
        if (ratio < 4.5 && ratio < contrastRatio(text, v.foreground)) {
            v.selection_background = v.foreground;
            if (!explicitSelection) v.selection = v.foreground;
        }
    }
}

export function resolveThemeColors(
    palette: string[],
    extended: Record<string, string>,
    lightMode: boolean,
    overrides?: Record<string, string>
): Record<string, string> {
    const v: Record<string, string> = {};
    SLOT_NAMES.forEach((name, i) => {
        v[name] = palette[i] ?? '';
    });
    v.background = v.black;
    v.foreground = v.white;
    v.accent = extended.accent || palette[4] || '';
    v.cursor = extended.cursor || palette[7] || '';
    v.selection_foreground = extended.selection_foreground || palette[0] || '';
    v.selection_background = extended.selection_background || palette[7] || '';

    for (const [key, value] of Object.entries(extended)) {
        if (value) v[key] = value;
    }
    derive(v, lightMode, extended);
    if (overrides && Object.keys(overrides).length) {
        Object.assign(v, overrides);
        const pins = {...extended, ...overrides};
        derive(v, lightMode, pins, true);
        matchSelection(v, overrides, !!pins.selection);
    }
    return v;
}

export function previewRoles(
    palette: string[],
    extended: Record<string, string>,
    lightMode: boolean
): PreviewRoles {
    const v = resolveThemeColors(palette, extended, lightMode);
    const bg = v.background;
    const fg = v.foreground;
    return {
        bg,
        fg,
        muted: v.muted,
        accent: v.accent,
        selection: v.selection,
        dark_bg: v.dark_bg,
        lighter_bg: v.lighter_bg,
        dark_fg: v.dark_fg,
        bright_fg: v.bright_fg,
        orange: v.orange,
        red: v.red,
        green: v.green,
        yellow: v.yellow,
        blue: v.blue,
        magenta: v.magenta,
        cyan: v.cyan,
        bright_red: v.bright_red,
        bright_green: v.bright_green,
        bright_yellow: v.bright_yellow,
        bright_blue: v.bright_blue,
        bright_magenta: v.bright_magenta,
        bright_cyan: v.bright_cyan,
        punct: mixColors(bg, fg, 0.5),
        cursorline: mixColors(bg, fg, 0.2),
    };
}
