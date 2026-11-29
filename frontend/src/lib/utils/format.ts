// Formats a byte count for card metadata, such as "1.2 MB". Returns an
// empty string for a missing or zero size.
export function formatFileSize(bytes: number): string {
    if (!bytes) return '';
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

const RELATIVE_TIME = new Intl.RelativeTimeFormat('en', {numeric: 'auto'});

// Formats the save time of a blueprint for its card, such as "Saved 2 days
// ago" or "Saved last week". Returns an empty string for a missing time.
// Days 7 to 29 show as weeks, days 30 and up show as months and years.
export function formatSavedAgo(timestamp: number, now = Date.now()): string {
    if (!timestamp) return '';
    const seconds = Math.max(0, Math.floor((now - timestamp) / 1000));
    if (seconds < 60) return 'Saved just now';
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60)
        return `Saved ${RELATIVE_TIME.format(-minutes, 'minute')}`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `Saved ${RELATIVE_TIME.format(-hours, 'hour')}`;
    const days = Math.floor(hours / 24);
    if (days < 7) return `Saved ${RELATIVE_TIME.format(-days, 'day')}`;
    if (days < 30) {
        return `Saved ${RELATIVE_TIME.format(-Math.floor(days / 7), 'week')}`;
    }
    if (days < 365) {
        return `Saved ${RELATIVE_TIME.format(-Math.floor(days / 30), 'month')}`;
    }
    return `Saved ${RELATIVE_TIME.format(-Math.floor(days / 365), 'year')}`;
}

export interface BlueprintMetaInput {
    timestamp: number;
    light: boolean;
    appCount?: number;
    overrideCount: number;
}

// The meta line of a blueprint card: "Saved 2 days ago · light · 18 apps ·
// 2 overrides". The parts that do not apply are left out.
export function formatBlueprintMeta(
    input: BlueprintMetaInput,
    now = Date.now()
): string {
    const parts = [formatSavedAgo(input.timestamp, now)];
    if (input.light) parts.push('light');
    if (input.appCount) {
        parts.push(
            `${input.appCount} ${input.appCount === 1 ? 'app' : 'apps'}`
        );
    }
    if (input.overrideCount) {
        parts.push(
            `${input.overrideCount} ${input.overrideCount === 1 ? 'override' : 'overrides'}`
        );
    }
    return parts.filter(Boolean).join(' · ');
}
