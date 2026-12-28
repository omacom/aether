// The status line of a window setting, in the priority order of the design.
import {t, splitAt} from '$lib/i18n/i18n.svelte';
import type {SettingState} from '$lib/stores/themeDocument.svelte';
import type {LookValue, ThemeMode} from '$lib/types/themeToml';
import type {SettingDescriptor} from '$lib/constants/theme-settings';

export interface StatusPart {
    before: string;
    // Source text or a value, shown left to right in the mono font.
    code?: string;
    after?: string;
}

export interface Status {
    warn: boolean;
    parts: StatusPart[];
}

function withValue(
    text: string,
    placeholder: string,
    code: string
): StatusPart {
    const [before, after] = splitAt(text, placeholder);
    return {before, code, after};
}

function valueText(
    setting: SettingDescriptor,
    entry: LookValue | undefined
): string {
    const value = entry?.value;
    if (value === undefined) return entry?.raw ?? t('Not set');
    if (typeof value === 'boolean') return value ? t('On') : t('Off');
    if (Array.isArray(value)) return value.join(' ');
    if (setting.kind === 'number' && setting.unit === '%')
        return `${Math.round(Number(value) * setting.scale)}%`;
    return String(value);
}

export function settingStatus(
    setting: SettingDescriptor,
    state: SettingState,
    context: {
        mode: ThemeMode;
        twoPalettes: boolean;
        // A note about another setting that changes what this one does.
        note?: string;
    }
): Status {
    const entry = state.value;
    if (entry?.state === 'rejected') {
        return {
            warn: true,
            parts: [
                withValue(
                    t('Omarchy ignores {value}'),
                    '{value}',
                    entry.raw ?? ''
                ),
            ],
        };
    }
    if (entry?.state === 'locked') {
        return {
            warn: false,
            parts: [
                withValue(
                    t('Aether keeps {value} but can’t edit it'),
                    '{value}',
                    entry.raw ?? ''
                ),
            ],
        };
    }
    const parts: StatusPart[] = [];
    if (Array.isArray(entry?.value)) {
        parts.push(
            withValue(t('Mixed: {values}'), '{values}', entry.value.join(' '))
        );
    }
    if (context.note) parts.push({before: context.note});
    if (context.twoPalettes && state.affects.length === 1) {
        const otherEntry = state.other ? state.other.value : entry;
        const other = valueText(setting, otherEntry);
        const text =
            context.mode === 'dark'
                ? t('Dark only · Light: {value}')
                : t('Light only · Dark: {value}');
        // Source text shows as code; words and numbers read as text.
        parts.push(
            typeof otherEntry?.value === 'string' || otherEntry?.raw
                ? withValue(text, '{value}', other)
                : {before: text.replace('{value}', () => other)}
        );
    }
    if (!parts.length && !entry) {
        parts.push({
            before:
                setting.key === 'hyprland.active_border'
                    ? t('Not set · uses accent')
                    : setting.key === 'hyprland.inactive_border'
                      ? t('Not set · gray')
                      : t('Not set'),
        });
    }
    return {warn: false, parts};
}
