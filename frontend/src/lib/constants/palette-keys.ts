import type {GroupName} from '$lib/utils/oklab-shift';

export const KEY_LABELS: Record<string, string> = {
    darker_background: 'Darker',
    dark_background: 'Dark',
    background: 'Background',
    lighter_background: 'Lighter',
    foreground: 'Foreground',
    bright_foreground: 'Bright',
    light_foreground: 'Light',
    dark_foreground: 'Dark',
    muted: 'Muted',
    accent: 'Accent',
    selection: 'Selection',
    selection_foreground: 'Sel. text',
    cursor: 'Cursor',
    red: 'Red',
    orange: 'Orange',
    yellow: 'Yellow',
    green: 'Green',
    cyan: 'Cyan',
    blue: 'Blue',
    magenta: 'Magenta',
    brown: 'Brown',
    bright_red: 'Bright red',
    bright_yellow: 'Bright yellow',
    bright_green: 'Bright green',
    bright_cyan: 'Bright cyan',
    bright_blue: 'Bright blue',
    bright_magenta: 'Bright magenta',
};

export const GROUP_LABELS: Record<GroupName, string> = {
    all: 'All',
    surfaces: 'Surfaces',
    text: 'Text',
    ui: 'UI',
    ansi: 'ANSI',
};

export function keyLabel(key: string): string {
    return KEY_LABELS[key] ?? key;
}
