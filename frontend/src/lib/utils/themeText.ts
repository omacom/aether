// The words that notices and dialogs share: lists of apps, files and settings.
import {getFormatLocale, N_, t, tn} from '$lib/i18n/i18n.svelte';
import {appLabel} from '$lib/constants/apps';
import {SETTING_GROUPS} from '$lib/constants/theme-settings';

// Keeps a file or key name in one piece inside a sentence of either direction.
const isolate = (text: string) => `\u2068${text}\u2069`;

export function formatList(items: string[]): string {
    return new Intl.ListFormat(getFormatLocale(), {
        type: 'conjunction',
    }).format(items);
}

export function appList(apps: string[]): string {
    return formatList(apps.map(appLabel));
}

const SHOWN_FILES = 3;

export function fileList(paths: string[]): string {
    const names = [...new Set(paths.map(p => p.split(/[\\/]/).pop() || p))];
    // One extra name is shorter than "1 more file".
    const shown =
        names.length > SHOWN_FILES + 1 ? names.slice(0, SHOWN_FILES) : names;
    const items = shown.map(isolate);
    const rest = names.length - shown.length;
    if (rest) items.push(tn('{count} more file', '{count} more files', rest));
    return formatList(items);
}

const SETTING_LABELS: Record<string, string> = Object.fromEntries(
    SETTING_GROUPS.flatMap(group =>
        group.settings.map(setting => [setting.key, setting.label])
    )
);

const withoutMode = (key: string) => key.replace(/^(light|dark)\./, '');

// The label of a setting, or its key as the theme writes it.
export function settingLabel(key: string): string {
    const label = SETTING_LABELS[withoutMode(key)];
    return label ? t(label) : isolate(key);
}

export function settingList(keys: string[]): string {
    return formatList([...new Set(keys.map(settingLabel))]);
}

// What a copy of a theme from someone else does not get.
export function leftOutList(names: string[]): string {
    const items = names.map(name => {
        // A section of theme.toml comes as `[neovim]` or `[dark.neovim]`.
        const section = withoutMode(name.replace(/^\[(.*)\]$/, '$1'));
        if (section === 'neovim') return t('Neovim settings');
        if (section === 'vscode') return t('VS Code settings');
        return isolate(name);
    });
    return formatList([...new Set(items)]);
}

const SECTION_LABELS: Record<string, string> = {
    bar: N_('the bar'),
    dock: N_('the dock'),
    desktop: N_('the desktop'),
    cursors: N_('the cursor'),
    hyprland: N_('other window settings'),
    terminal: N_('the terminal'),
    shell: N_('menus and popups'),
    branding: N_('the branding'),
    neovim: N_('Neovim settings'),
    vscode: N_('VS Code settings'),
};

export function sectionList(sections: string[], hasFrame: boolean): string {
    return formatList(
        sections.map(section => {
            if (section === 'windows')
                return hasFrame ? t('window frames') : t('titlebars');
            // [browser] is the color of Chromium and its relatives.
            if (section === 'browser') return appLabel('chromium');
            const label = SECTION_LABELS[section];
            // A section with no words of its own is named as the file has it.
            return label ? t(label) : isolate(`[${section}]`);
        })
    );
}

// What a blueprint load dropped, as sentences.
export function lookNotes(
    lookLeftOut: string[],
    sourceDamaged: boolean
): string[] {
    const notes: string[] = [];
    if (lookLeftOut.length)
        notes.push(
            t(
                'These window settings had bad values and were left out: {list}.',
                {list: settingList(lookLeftOut)}
            )
        );
    if (sourceDamaged)
        notes.push(
            t(
                'The theme.toml of this blueprint is damaged, so it was left out.'
            )
        );
    return notes;
}
