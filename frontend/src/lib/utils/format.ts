import {getFormatLocale, t, tn} from '$lib/i18n/i18n.svelte';

const numberFormats = new Map<string, Intl.NumberFormat>();

// A number with a fixed count of decimals in the active language, without
// group separators, as toFixed() writes it in English.
function formatFixed(value: number, digits: number): string {
    const locale = getFormatLocale();
    const key = `${locale}:${digits}`;
    let format = numberFormats.get(key);
    if (!format) {
        format = new Intl.NumberFormat(locale, {
            minimumFractionDigits: digits,
            maximumFractionDigits: digits,
            useGrouping: false,
        });
        numberFormats.set(key, format);
    }
    return format.format(value);
}

// Formats a byte count for card metadata, such as "1.2 MB". Returns an
// empty string for a missing or zero size.
export function formatFileSize(bytes: number): string {
    if (!bytes) return '';
    if (bytes < 1024) return `${formatFixed(bytes, 0)} B`;
    if (bytes < 1024 * 1024) return `${formatFixed(bytes / 1024, 0)} KB`;
    return `${formatFixed(bytes / (1024 * 1024), 1)} MB`;
}

const relativeTimeFormats = new Map<string, Intl.RelativeTimeFormat>();

// The relative time format of the active language.
function relativeTime(): Intl.RelativeTimeFormat {
    const locale = getFormatLocale();
    let format = relativeTimeFormats.get(locale);
    if (!format) {
        format = new Intl.RelativeTimeFormat(locale, {numeric: 'auto'});
        relativeTimeFormats.set(locale, format);
    }
    return format;
}

// The text "Saved {time}" for a relative time, such as "2 days ago".
function savedAgo(value: number, unit: Intl.RelativeTimeFormatUnit): string {
    return t('Saved {time}', {time: relativeTime().format(-value, unit)});
}

// Formats the save time of a blueprint for its card, such as "Saved 2 days
// ago" or "Saved last week". Returns an empty string for a missing time.
// Days 7 to 29 show as weeks, days 30 and up show as months and years.
export function formatSavedAgo(timestamp: number, now = Date.now()): string {
    if (!timestamp) return '';
    const seconds = Math.max(0, Math.floor((now - timestamp) / 1000));
    if (seconds < 60) return t('Saved just now');
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return savedAgo(minutes, 'minute');
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return savedAgo(hours, 'hour');
    const days = Math.floor(hours / 24);
    if (days < 7) return savedAgo(days, 'day');
    if (days < 30) return savedAgo(Math.floor(days / 7), 'week');
    if (days < 365) return savedAgo(Math.floor(days / 30), 'month');
    return savedAgo(Math.floor(days / 365), 'year');
}

export interface BlueprintMetaInput {
    timestamp: number;
    light: boolean;
    overrideCount: number;
}

// The meta line of a blueprint card: "Saved 2 days ago · light ·
// 2 overrides". The parts that do not apply are left out.
export function formatBlueprintMeta(
    input: BlueprintMetaInput,
    now = Date.now()
): string {
    const parts = [formatSavedAgo(input.timestamp, now)];
    if (input.light) parts.push(t('light'));
    if (input.overrideCount) {
        parts.push(
            tn('{count} override', '{count} overrides', input.overrideCount)
        );
    }
    return parts.filter(Boolean).join(' · ');
}
