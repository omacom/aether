import {beforeEach, expect, test, vi} from 'vitest';
import FoundInWallpaper from '../src/lib/components/sidebar/FoundInWallpaper.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {resetPreviews} from '../src/lib/stores/previews.svelte';
import {render, settle} from './setup';

const GetDominantColors = vi.fn();
vi.mock('../wailsjs/go/main/App', () => ({
    GetDominantColors: (...args: unknown[]) => GetDominantColors(...args),
}));

const DOMINANT = [
    {hex: '#0f183d', weight: 46},
    {hex: '#112359', weight: 16},
    {hex: '#e43ca0', weight: 9},
];

beforeEach(() => {
    theme.reset();
    resetPreviews();
    GetDominantColors.mockReset();
    GetDominantColors.mockResolvedValue(DOMINANT);
});

const segments = (target: HTMLElement) => [
    ...target.querySelectorAll<HTMLElement>('[data-found-segment]'),
];

test('AC-E.35: the segments keep the order and the weight ratio', async () => {
    theme.setWallpaperPath('/w/a.jpg');
    const {target} = render(FoundInWallpaper, {});
    await settle();
    await vi.waitFor(() => expect(segments(target)).toHaveLength(3));
    const segs = segments(target);
    expect(segs.map(s => s.title)).toEqual(['#0f183d', '#112359', '#e43ca0']);
    expect(segs.map(s => Number(s.style.flexGrow))).toEqual([46, 16, 9]);
    expect(GetDominantColors).toHaveBeenCalledTimes(1);
    expect(GetDominantColors).toHaveBeenCalledWith('/w/a.jpg');
    expect(target.textContent).toContain('dominant');
    expect(target.textContent).toContain('accents');
});

test('AC-E.35: a return to the tab calls no method again, a new wallpaper calls it once', async () => {
    theme.setWallpaperPath('/w/a.jpg');
    const first = render(FoundInWallpaper, {});
    await settle();
    await vi.waitFor(() => expect(segments(first.target)).toHaveLength(3));
    await first.destroy();

    const second = render(FoundInWallpaper, {});
    await settle();
    expect(segments(second.target)).toHaveLength(3);
    expect(GetDominantColors).toHaveBeenCalledTimes(1);

    theme.setWallpaperPath('/w/b.jpg');
    await settle();
    await vi.waitFor(() => expect(GetDominantColors).toHaveBeenCalledTimes(2));
    expect(GetDominantColors).toHaveBeenLastCalledWith('/w/b.jpg');
});

test('AC-E.34: with no wallpaper the block does not show', async () => {
    const {target} = render(FoundInWallpaper, {});
    await settle();
    expect(target.textContent).not.toContain('Found in wallpaper');
    expect(GetDominantColors).not.toHaveBeenCalled();
});

test('a failed call shows an empty bar and no segments', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    GetDominantColors.mockRejectedValue(new Error('no'));
    theme.setWallpaperPath('/w/a.jpg');
    const {target} = render(FoundInWallpaper, {});
    await settle();
    await vi.waitFor(() => expect(warn).toHaveBeenCalled());
    expect(target.querySelector('[data-found-bar]')).not.toBeNull();
    expect(segments(target)).toHaveLength(0);
    warn.mockRestore();
});
