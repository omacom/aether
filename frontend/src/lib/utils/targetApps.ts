import {
    SPECIAL_APP_ORDER,
    SPECIAL_APP_FLAGS,
    ALWAYS_INCLUDED_APPS,
} from '$lib/constants/apps';
import {loadTemplateColors} from '$lib/stores/templateColors.svelte';

// The app list of the Targets strip, in strip order. The specials come
// first. GetTemplateColors filters out apps whose templates have no color
// variables, so the specials are always added.
export function targetAppsFrom(colors: Record<string, string[]>): string[] {
    const rest = Object.keys(colors || {})
        .filter(k => !(k in SPECIAL_APP_FLAGS) && !ALWAYS_INCLUDED_APPS.has(k))
        .sort();
    return [...SPECIAL_APP_ORDER, ...rest];
}

export async function loadTargetApps(): Promise<string[]> {
    return targetAppsFrom(await loadTemplateColors());
}
