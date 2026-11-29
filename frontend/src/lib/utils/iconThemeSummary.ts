import type {IconThemeSelection} from '$lib/types/theme';

export type IconThemeInfo = {id: string; name: string; origin?: string};

// The text of the icon theme control in the Adjust tab. The status bar shows
// the same text, so both places call this function.
export function iconThemeSummary(
    selection: IconThemeSelection,
    themes: IconThemeInfo[],
    loaded: boolean
): {
    summary: string;
    missing: boolean;
} {
    const selected =
        selection.mode === 'explicit'
            ? themes.find(theme => theme.id === selection.id)
            : undefined;
    const missing = loaded && selection.mode === 'explicit' && !selected;
    const summary =
        selection.mode === 'automatic'
            ? 'Automatic · Yaru match'
            : selected
              ? selected.name
              : missing
                ? `${selection.id} · Missing`
                : selection.id;
    return {summary, missing};
}
