import {darkenRGB, lightenRGB, mixColors} from './color';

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

/**
 * Port of the Go role math, decision 022. Each role equals the value that
 * Aether writes for the same key in colors.toml: buildColorRoles in app.go,
 * then BuildVariables in internal/template/variables.go.
 */
export function previewRoles(
    palette: string[],
    extended: Record<string, string>,
    lightMode: boolean
): PreviewRoles {
    // Step 1: the base variables from the 16 slots.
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

    // Step 2: the derived shades of BuildVariables.
    v.dark_bg = darkenRGB(v.background, 75);
    v.lighter_bg = lightenRGB(v.background, 10);
    v.dark_fg = darkenRGB(v.foreground, 75);
    v.bright_fg = lightenRGB(v.foreground, 25);
    v.muted = v.bright_black;
    v.orange = lightenRGB(v.red, 15);
    // Go derives the fallback only when the selection pair is the default pair.
    if (
        v.selection_foreground === v.background &&
        v.selection_background === v.foreground
    ) {
        v.selection = lightMode
            ? darkenRGB(v.background, 85)
            : lightenRGB(v.background, 10);
    } else {
        v.selection = v.selection_background;
    }

    // Step 3: each non-empty extended color wins over the result.
    for (const [key, value] of Object.entries(extended)) {
        if (value) v[key] = value;
    }

    // Step 4: role names map to the colors.toml keys.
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
