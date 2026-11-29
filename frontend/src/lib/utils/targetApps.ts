import {
    SPECIAL_APP_ORDER,
    SPECIAL_APP_FLAGS,
    ALWAYS_INCLUDED_APPS,
} from '$lib/constants/apps';

// The app list of the Targets strip, in strip order. The specials come
// first. GetTemplateColors filters out apps whose templates have no color
// variables, so the specials are always added.
export async function loadTargetApps(): Promise<string[]> {
    try {
        const {GetTemplateColors} = await import(
            '../../../wailsjs/go/main/App'
        );
        const result = await GetTemplateColors();
        const rest = Object.keys(result || {})
            .filter(
                k => !(k in SPECIAL_APP_FLAGS) && !ALWAYS_INCLUDED_APPS.has(k)
            )
            .sort();
        return [...SPECIAL_APP_ORDER, ...rest];
    } catch {
        return [...SPECIAL_APP_ORDER];
    }
}
