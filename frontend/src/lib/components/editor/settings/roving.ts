import {isRightToLeft} from '$lib/i18n/i18n.svelte';

// Arrow, Home and End keys in a tab list or radio group. Returns the index to
// move to, or -1 for another key.
export function rovingIndex(
    e: KeyboardEvent,
    current: number,
    count: number
): number {
    if (e.key === 'Home') return 0;
    if (e.key === 'End') return count - 1;
    const rtl = isRightToLeft();
    if (e.key === 'ArrowDown') return (current + 1) % count;
    if (e.key === 'ArrowUp') return (current - 1 + count) % count;
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return -1;
    const forward = (e.key === 'ArrowRight') !== rtl;
    return (current + (forward ? 1 : -1) + count) % count;
}
