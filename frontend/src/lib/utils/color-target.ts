// The control of the Colors view that stands for a key of theme.toml, for
// `Show setting` of a refused color edit.

// The palette slots by their Omarchy names, in order.
const SLOTS = [
    'background',
    'red',
    'green',
    'yellow',
    'blue',
    'magenta',
    'cyan',
    'foreground',
    'muted',
    'bright_red',
    'bright_green',
    'bright_yellow',
    'bright_blue',
    'bright_magenta',
    'bright_cyan',
    'bright_foreground',
];

// Omarchy names of the extra colors that Aether spells shorter.
const SHORT: Record<string, string> = {
    dark_background: 'dark_bg',
    darker_background: 'darker_bg',
    lighter_background: 'lighter_bg',
    dark_foreground: 'dark_fg',
    light_foreground: 'light_fg',
};

export type ColorTarget =
    | {kind: 'slot'; index: number}
    | {kind: 'extended' | 'native'; key: string}
    | {kind: 'app'; app: string};

// `key` is `table.name`, such as `colors.accent` or `browser.color`. Null is a
// key of another view.
export function colorTarget(
    key: string,
    extended: Record<string, string>
): ColorTarget | null {
    const [table, name] = key.split('.');
    if (table === 'neovim') return {kind: 'app', app: 'neovim'};
    if (table === 'browser') return {kind: 'app', app: 'chromium'};
    if (table !== 'colors' || !name) return null;
    const short = SHORT[name] ?? name;
    const slot = SLOTS.indexOf(name);
    if (slot >= 0) return {kind: 'slot', index: slot};
    if (short === 'bright_fg') return {kind: 'slot', index: 15};
    return short in extended
        ? {kind: 'extended', key: short}
        : {kind: 'native', key: name};
}
