import {beforeEach, expect, test, vi} from 'vitest';
import DetailsPanel from '../src/lib/components/wallpapers/DetailsPanel.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {resetPreviews} from '../src/lib/stores/previews.svelte';
import {resetWallhavenTags} from '../src/lib/stores/wallhaventags.svelte';
import {fromFavorite, fromWallhaven} from '../src/lib/utils/wallpaper-items';
import type * as wallhaven from '../bindings/aether/internal/wallhaven/models';
import {GetWallhavenTags} from '../bindings/aether/app';
import {render, settle as settleOnce} from './setup';

async function settle() {
    for (let i = 0; i < 6; i++) await settleOnce();
}

vi.mock('../bindings/aether/app', () => ({
    GetWallhavenTags: vi.fn(),
    PreviewExtractColors: vi.fn().mockRejectedValue('skip'),
    CacheWallhavenThumbnail: vi.fn().mockRejectedValue('skip'),
    GetFavorites: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
}));

const wh = (id: string) =>
    fromWallhaven({
        id,
        path: `https://w.wallhaven.cc/full/${id}.jpg`,
        resolution: '3840x2160',
        thumbs: {small: `https://th.wallhaven.cc/small/${id}.jpg`},
    } as unknown as wallhaven.WallpaperInfo);

const line = (target: HTMLElement) =>
    target
        .querySelector('[data-tags-line]')
        ?.textContent?.replace(/\s+/g, ' ')
        .trim();

beforeEach(async () => {
    vi.stubGlobal(
        'IntersectionObserver',
        class {
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    resetPreviews();
    resetWallhavenTags();
    wallpapers.clearSelection();
    wallpapers.setVisibleItems([]);
    vi.mocked(GetWallhavenTags).mockReset();
});

test('AC-W.29: the Tags line lists the Wallhaven tags and a second visit calls no method', async () => {
    vi.mocked(GetWallhavenTags).mockResolvedValue([
        'mountains',
        'sunset',
        'purple',
    ]);
    const abc = wh('abc123');
    const other = wh('zzz999');
    wallpapers.setVisibleItems([abc, other]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(GetWallhavenTags).toHaveBeenCalledExactlyOnceWith('abc123');
    expect(line(target)).toBe('Tags: mountains, sunset, purple');

    wallpapers.selectItem(other.key);
    await settle();
    expect(GetWallhavenTags).toHaveBeenCalledTimes(2);
    wallpapers.selectItem(abc.key);
    await settle();
    expect(GetWallhavenTags).toHaveBeenCalledTimes(2);
    expect(line(target)).toBe('Tags: mountains, sunset, purple');
});

test('AC-W.29: a rejected method shows no tags and no toast', async () => {
    vi.mocked(GetWallhavenTags).mockRejectedValue('wallhaven API returned 429');
    wallpapers.setVisibleItems([wh('abc123')]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(GetWallhavenTags).toHaveBeenCalledTimes(1);
    expect(line(target)).toBeUndefined();
    expect(ui.getToastQueueDepth()).toBe(0);
    // The failure is cached. A second visit does not ask again.
    wallpapers.setVisibleItems([wh('abc123'), wh('other')]);
    wallpapers.selectItem(wh('other').key);
    await settle();
    wallpapers.selectItem(wh('abc123').key);
    await settle();
    expect(GetWallhavenTags).toHaveBeenCalledTimes(2);
});

test('AC-W.30: a Wallhaven favorite shows the label picker, then the Wallhaven tags', async () => {
    vi.mocked(GetWallhavenTags).mockResolvedValue(['forest', 'fog']);
    const fav = fromFavorite({
        path: 'https://w.wallhaven.cc/full/f1.jpg',
        type: 'wallhaven',
        data: {
            id: 'f1',
            resolution: '2560x1440',
            thumbUrl: 'https://th.wallhaven.cc/small/f1.jpg',
        },
    } as never);
    wallpapers.setVisibleItems([fav]);
    const {target} = render(DetailsPanel, {});
    await settle();
    const el = target.querySelector('[data-tags-line]')!;
    const children = [...el.children].map(c => c.textContent?.trim());
    expect(children[0]).toBe('Tags:');
    expect(el.querySelector('button[aria-label="Add label"]')).not.toBeNull();
    expect(children[children.length - 1]).toBe('forest, fog');
});

test('a Local item with no label shows the picker and calls no tags method', async () => {
    wallpapers.setVisibleItems([
        {
            key: '/w/a.jpg',
            source: 'local',
            name: 'a.jpg',
            path: '/w/a.jpg',
            remote: false,
            thumb: {kind: 'local', path: '/w/a.jpg'},
            detail: '',
            favoriteType: 'local',
            favoriteData: {},
        },
    ]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(GetWallhavenTags).not.toHaveBeenCalled();
    expect(line(target)).toBe('Tags:');
});
