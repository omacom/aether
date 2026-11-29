import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import AllSource from '../src/lib/components/wallpapers/AllSource.svelte';
import WallpapersScreen from '../src/lib/components/screens/WallpapersScreen.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as wallhavenStore from '../src/lib/stores/wallhaven.svelte';
import * as githubStore from '../src/lib/stores/github.svelte';
import * as favoritesStore from '../src/lib/stores/favorites.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {
    GetFavorites,
    ListGitHubImages,
    ScanLocalWallpapers,
    SearchWallhaven,
} from '../wailsjs/go/main/App';
import {button, render, settle as settleOnce} from './setup';

async function settle() {
    for (let i = 0; i < 4; i++) await settleOnce();
}

vi.mock('../wailsjs/go/main/App', () => ({
    SearchWallhaven: vi.fn(),
    ListGitHubImages: vi.fn(),
    ScanLocalWallpapers: vi.fn(),
    GetFavorites: vi.fn(),
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumbnail.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));
vi.mock(
    '../src/lib/components/layout/ReleaseIndicator.svelte',
    () => import('./Empty.svelte')
);

const local = (name: string) => ({
    path: `/home/user/Wallpapers/${name}`,
    name,
    size: 1024,
    modTime: 1,
});
const wh = (id: string) => ({
    id,
    path: `https://w.wallhaven.cc/full/${id}.jpg`,
    resolution: '3840x2160',
    file_size: 2_400_000,
    thumbs: {small: `https://th.wallhaven.cc/small/${id}.jpg`},
});
const whFavorite = {
    path: 'https://w.wallhaven.cc/full/w1.jpg',
    type: 'wallhaven',
    data: {id: 'w1', resolution: '3840x2160'},
};
const localFavorite = {
    path: '/home/user/Wallpapers/b.jpg',
    type: 'local',
    data: {name: 'b.jpg'},
};

const names = (target: HTMLElement) =>
    [...target.querySelectorAll('span.truncate[title]')].map(
        el => el.textContent
    );

function mockWallhaven(pages: ReturnType<typeof wh>[][]) {
    const mock = vi.mocked(SearchWallhaven);
    mock.mockReset();
    pages.forEach((data, i) =>
        mock.mockResolvedValueOnce({
            data,
            meta: {last_page: pages.length, total: 1000},
        } as never)
    );
}

beforeEach(async () => {
    vi.stubGlobal(
        'ResizeObserver',
        class {
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );
    vi.stubGlobal(
        'IntersectionObserver',
        class {
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    // Reset the Wallhaven store without leaving a call on the mock.
    mockWallhaven([[]]);
    await wallhavenStore.search();
    githubStore.setURL('');
    wallpapers.setAllQuery('');
    wallpapers.clearSelection();
    vi.mocked(SearchWallhaven).mockReset();
    vi.mocked(ListGitHubImages).mockReset();
    vi.mocked(ScanLocalWallpapers)
        .mockReset()
        .mockResolvedValue([local('a.jpg'), local('b.jpg')] as never);
    vi.mocked(GetFavorites)
        .mockReset()
        .mockResolvedValue([localFavorite, whFavorite] as never);
    await favoritesStore.refreshFavorites();
});

test('AC-W.19: All shows Local and Favorites, and sends no Wallhaven or GitHub request', async () => {
    const {target} = render(AllSource, {});
    await settle();
    expect(names(target)).toEqual(['a.jpg', 'b.jpg', 'w1']);
    expect(SearchWallhaven).not.toHaveBeenCalled();
    expect(ListGitHubImages).not.toHaveBeenCalled();
    expect(target.textContent).not.toContain('Load more');
});

test('AC-W.20: loaded Wallhaven items come first, and Load more appends', async () => {
    mockWallhaven([[wh('w2'), wh('w3')], [wh('w4')]]);
    await wallhavenStore.search();
    const {target} = render(AllSource, {});
    await settle();
    expect(names(target)).toEqual(['w2', 'w3', 'a.jpg', 'b.jpg', 'w1']);
    button(target, 'Load more').click();
    await settle();
    expect(names(target)).toEqual(['w2', 'w3', 'w4', 'a.jpg', 'b.jpg', 'w1']);
    expect(SearchWallhaven).toHaveBeenCalledTimes(2);
});

test('AC-W.21: a Local scan failure keeps Favorites and shows a toast', async () => {
    vi.mocked(ScanLocalWallpapers).mockRejectedValue(new Error('denied'));
    const {target} = render(AllSource, {});
    await settle();
    expect(names(target)).toEqual(['b.jpg', 'w1']);
    expect(ui.getToastMessage()).toBe('Couldn’t load Local wallpapers');
});

test('AC-W.4: the All search filters by file name without regard to case', async () => {
    const {target} = render(AllSource, {});
    await settle();
    wallpapers.setAllQuery('A.JP');
    await settle();
    expect(names(target)).toEqual(['a.jpg']);
});

test('AC-W.2, AC-W.3, AC-W.4: title, tabs, counts and the search field on All', async () => {
    mockWallhaven([[wh('w2'), wh('w3')]]);
    await wallhavenStore.search();
    ui.setWallpaperSource('all');
    const {target} = render(WallpapersScreen, {});
    await settle();
    const list = target.querySelector('[role="tablist"][aria-label="Source"]')!;
    const tabs = [...list.querySelectorAll('[role="tab"]')];
    expect(tabs.map(t => t.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
        'All 5',
        'Wallhaven 2',
        'GitHub',
        'Local 2',
        'Favorites 2',
    ]);
    expect(tabs.map(t => t.getAttribute('aria-selected'))).toEqual([
        'true',
        'false',
        'false',
        'false',
        'false',
    ]);
    expect(target.querySelector('header p')?.textContent?.trim()).toBe(
        '5 shown · 1,000 on Wallhaven'
    );
    const field = target.querySelector<HTMLInputElement>(
        'input[type="search"]'
    )!;
    expect(field.placeholder).toBe('Filter by name…');

    (tabs[3] as HTMLElement).click();
    await settle();
    expect(target.querySelector('header p')?.textContent?.trim()).toBe(
        '2 shown'
    );
    expect(
        target.querySelector<HTMLInputElement>('input[type="search"]')!
            .placeholder
    ).toBe('Search name or folder…');

    (tabs[4] as HTMLElement).click();
    await settle();
    expect(target.querySelector('input[type="search"]')).toBeNull();
    flushSync();
});
