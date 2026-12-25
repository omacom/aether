import {beforeEach, expect, test, vi} from 'vitest';
import {createRawSnippet} from 'svelte';
import FilterChip from '../src/lib/components/wallpapers/FilterChip.svelte';
import {SearchWallhaven} from '../bindings/aether/app';
import type * as wallhaven from '../bindings/aether/internal/wallhaven/models';
import {button, render, settle} from './setup';

vi.mock('../bindings/aether/app', () => ({
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
    SetWallhavenAPIKey: vi.fn().mockResolvedValue(undefined),
    SaveWallhavenConfig: vi.fn().mockResolvedValue(undefined),
    SearchWallhaven: vi.fn(),
}));
vi.mock(
    '../src/lib/components/wallhaven/WallhavenFilters.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/wallhaven/WallpaperGrid.svelte',
    () => import('./Empty.svelte')
);
vi.mock('../src/lib/utils/intersection', () => ({
    observeIntersection: vi.fn(() => () => {}),
}));

function page(ids: string[], lastPage: number): wallhaven.SearchResult {
    return {
        data: ids.map(id => ({id})),
        meta: {last_page: lastPage, total: 99},
    } as wallhaven.SearchResult;
}

beforeEach(() => {
    vi.mocked(SearchWallhaven).mockReset();
});

test('AC-W.16: Load more shows while a next page exists and loads it', async () => {
    vi.mocked(SearchWallhaven)
        .mockResolvedValueOnce(page(['a'], 2))
        .mockResolvedValueOnce(page(['b'], 2));
    const {default: Browser} = await import(
        '../src/lib/components/wallhaven/WallhavenBrowser.svelte'
    );
    const store = await import('../src/lib/stores/wallhaven.svelte');
    await store.search();
    const {target} = render(Browser, {});
    await settle();
    await settle();
    button(target, 'Load more').click();
    await settle();
    await settle();
    expect(SearchWallhaven).toHaveBeenCalledTimes(2);
    expect(SearchWallhaven).toHaveBeenLastCalledWith(
        expect.objectContaining({page: 2})
    );
    expect(
        [...target.querySelectorAll('button')].some(
            el => el.textContent?.trim() === 'Load more'
        )
    ).toBe(false);
    expect(target.textContent).toContain('End of results');
});

test('a filter chip opens a popover and Esc closes it and returns the focus', async () => {
    const children = createRawSnippet(() => ({
        render: () => '<span>Options</span>',
    }));
    const {target} = render(FilterChip, {
        label: 'Sort: Latest',
        active: true,
        children,
    });
    const chip = button(target, 'Sort: Latest');
    expect(chip.getAttribute('aria-expanded')).toBe('false');
    expect(chip.getAttribute('aria-haspopup')).toBe('dialog');
    chip.focus();
    chip.click();
    await settle();
    expect(chip.getAttribute('aria-expanded')).toBe('true');
    expect(target.querySelector('[role="dialog"]')?.textContent).toBe(
        'Options'
    );
    chip.dispatchEvent(
        new KeyboardEvent('keydown', {key: 'Escape', bubbles: true})
    );
    await settle();
    expect(target.querySelector('[role="dialog"]')).toBeNull();
    expect(document.activeElement).toBe(chip);
});
