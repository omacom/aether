import {N_} from '$lib/i18n/i18n.svelte';
import type {LookScope} from '$lib/types/themeToml';

// The chip on a wallpaper of a theme with two palettes.
export function scopeLabel(scope: LookScope): string {
    return scope === 'both'
        ? N_('Both modes')
        : scope === 'dark'
          ? N_('Dark only')
          : N_('Light only');
}
