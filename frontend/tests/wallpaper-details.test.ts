import {beforeEach, expect, test, vi} from 'vitest';
import DetailsPanel from '../src/lib/components/wallpapers/DetailsPanel.svelte';
import WallpaperCard from '../src/lib/components/wallpapers/WallpaperCard.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {extractColors, undoAction} from '../src/lib/actions/themeActions';
import {
    filterByName,
    fromFavorite,
    fromGitHub,
    fromLocal,
    fromWallhaven,
    mergeAllSources,
} from '../src/lib/utils/wallpaper-items';
import {
    ApplyWallpaperOnly,
    DownloadWallpaper,
    ExtractColors,
} from '../bindings/aether/app';
import type * as wallhaven from '../bindings/aether/internal/wallhaven/models';
import type * as wallpaper from '../bindings/aether/internal/wallpaper/models';
import {button, render, settle as settleOnce} from './setup';

// The action awaits a few dynamic imports in a row.
async function settle() {
    for (let i = 0; i < 4; i++) await settleOnce();
}

vi.mock('../bindings/aether/app', () => ({
    DownloadWallpaper: vi.fn(),
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    ApplyWallpaperOnly: vi.fn(),
    GetFavorites: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumbnail.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));

const PALETTE = Array.from(
    {length: 16},
    (_, i) => `#${i.toString(16).repeat(6)}`
);

const wallhavenWallpaper = {
    id: 'w1',
    path: 'https://w.wallhaven.cc/full/w1.jpg',
    resolution: '3840x2160',
    file_size: 2_400_000,
    thumbs: {small: 'https://th.wallhaven.cc/small/w1.jpg'},
} as unknown as wallhaven.WallpaperInfo;
const localWallpaper = {
    path: '/home/user/Wallpapers/a.jpg',
    name: 'a.jpg',
    size: 1024,
    modTime: 1,
} as wallpaper.WallpaperInfo;

function usePanel(items: ReturnType<typeof fromLocal>[]) {
    wallpapers.setVisibleItems(items);
    return render(DetailsPanel, {});
}

beforeEach(async () => {
    vi.stubGlobal(
        'IntersectionObserver',
        class {
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setIsExtracting(false);
    ui.setScreen('wallpapers');
    wallpapers.clearSelection();
    wallpapers.setVisibleItems([]);
    wallpapers.setUseBusy(false);
    vi.mocked(DownloadWallpaper).mockReset().mockResolvedValue('/cache/w1.jpg');
    vi.mocked(ExtractColors).mockReset().mockResolvedValue(PALETTE);
    vi.mocked(ApplyWallpaperOnly).mockReset().mockResolvedValue(undefined);
    await settle();
});

test('AC-W.10: a Wallhaven item downloads, opens the Editor and extracts once', async () => {
    const view = usePanel([fromWallhaven(wallhavenWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    expect(DownloadWallpaper).toHaveBeenCalledExactlyOnceWith(
        wallhavenWallpaper.path
    );
    expect(theme.getWallpaperPath()).toBe('/cache/w1.jpg');
    expect(ui.getScreen()).toBe('editor');
    expect(ExtractColors).toHaveBeenCalledExactlyOnceWith(
        '/cache/w1.jpg',
        theme.getLightMode(),
        theme.getExtractionMode()
    );
    expect(theme.getPalette()).toEqual(PALETTE);
});

test('AC-W.11: a Local item does not download', async () => {
    const view = usePanel([fromLocal(localWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    expect(DownloadWallpaper).not.toHaveBeenCalled();
    expect(theme.getWallpaperPath()).toBe(localWallpaper.path);
    expect(ui.getScreen()).toBe('editor');
    expect(ExtractColors).toHaveBeenCalledExactlyOnceWith(
        localWallpaper.path,
        theme.getLightMode(),
        theme.getExtractionMode()
    );
    expect(theme.getPalette()).toEqual(PALETTE);
});

test('AC-W.12: a failed extraction keeps the palette and shows the main toast', async () => {
    const before = [...theme.getPalette()];
    vi.mocked(ExtractColors).mockRejectedValue('decode image: unknown format');
    const view = usePanel([fromLocal(localWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    expect(theme.getWallpaperPath()).toBe(localWallpaper.path);
    expect(theme.getPalette()).toEqual(before);
    expect(ui.getToastMessage()).toBe(
        'Couldn’t extract colors from that image'
    );
});

test('AC-W.13: Ctrl+Z after the action equals Ctrl+Z after Use and then Extract', async () => {
    const snapshot = () => ({
        palette: [...theme.getPalette()],
        wallpaper: theme.getWallpaperPath(),
        overrides: JSON.stringify(theme.getAppOverrides()),
    });

    // The `main` flow: Use, then Extract.
    theme.setAppOverride('kitty', 'background', '#123456');
    theme.setLastExtractedPath('/previous.png');
    theme.setWallpaperPath(localWallpaper.path);
    await extractColors();
    undoAction();
    const expected = snapshot();

    theme.reset();
    theme.setIsExtracting(false);
    theme.setAppOverride('kitty', 'background', '#123456');
    theme.setLastExtractedPath('/previous.png');
    const view = usePanel([fromLocal(localWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    undoAction();
    expect(snapshot()).toEqual(expected);
});

test('a late download does not replace a newer wallpaper choice', async () => {
    let resolve!: (path: string) => void;
    vi.mocked(DownloadWallpaper).mockReturnValue(
        new Promise<string>(res => (resolve = res))
    );
    const view = usePanel([fromWallhaven(wallhavenWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    theme.setWallpaperPath('/newer.png');
    resolve('/old.png');
    await settle();
    expect(theme.getWallpaperPath()).toBe('/newer.png');
    expect(ExtractColors).not.toHaveBeenCalled();
    expect(ui.getScreen()).toBe('wallpapers');
});

test('a failed download keeps the wallpaper and shows a toast', async () => {
    vi.mocked(DownloadWallpaper).mockRejectedValue('offline');
    const view = usePanel([fromWallhaven(wallhavenWallpaper)]);
    await settle();
    button(view.target, 'Use and extract palette').click();
    await settle();
    expect(theme.getWallpaperPath()).toBe('');
    expect(ui.getToastMessage()).toBe('Failed to download wallpaper');
    expect(ExtractColors).not.toHaveBeenCalled();
});

test('AC-W.14: Set as wallpaper only applies the wallpaper and leaves the Editor alone', async () => {
    const view = usePanel([fromLocal(localWallpaper)]);
    await settle();
    button(view.target, 'Set as wallpaper only').click();
    await settle();
    expect(ApplyWallpaperOnly).toHaveBeenCalledExactlyOnceWith(
        localWallpaper.path
    );
    expect(ui.getScreen()).toBe('wallpapers');
    expect(ExtractColors).not.toHaveBeenCalled();
});

test('AC-W.15: the details panel has no Download button', async () => {
    const view = usePanel([fromWallhaven(wallhavenWallpaper)]);
    await settle();
    const labels = [...view.target.querySelectorAll('button')].map(
        el => el.textContent?.trim() || el.getAttribute('aria-label')
    );
    expect(labels).toEqual([
        'Use and extract palette',
        'Set as wallpaper only',
        'Preview full-size',
        'Add to additional images',
        'Open source page',
    ]);
    expect(labels.some(label => /download/i.test(label ?? ''))).toBe(false);
});

test('Open source page shows only for an item that has a source page', async () => {
    const view = usePanel([fromLocal(localWallpaper)]);
    await settle();
    expect(
        view.target.querySelector('button[aria-label="Open source page"]')
    ).toBeNull();
});

test('the details panel shows the size, the source and the file size', async () => {
    const view = usePanel([fromWallhaven(wallhavenWallpaper)]);
    await settle();
    expect(view.target.textContent).toContain('w1');
    expect(view.target.textContent).toContain(
        '3840 × 2160 · Wallhaven · 2.3 MB'
    );
});

test('AC-W.8: the first card is selected, and a click selects another card without a wallpaper change', async () => {
    const a = fromLocal(localWallpaper);
    const b = fromLocal({...localWallpaper, path: '/b.jpg', name: 'b.jpg'});
    const panel = usePanel([a, b]);
    const selection = (key: string) =>
        render(WallpaperCard, {
            item: key === a.key ? a : b,
            selected: wallpapers.getSelectedKey() === key,
            onselect: () => wallpapers.selectItem(key),
        });
    const cardB = selection(b.key);
    await settle();
    expect(wallpapers.getSelectedKey()).toBe(a.key);
    expect(panel.target.querySelector('h2')?.textContent?.trim()).toBe('a.jpg');
    cardB.target.querySelector<HTMLButtonElement>('button')!.click();
    await settle();
    expect(wallpapers.getSelectedKey()).toBe(b.key);
    expect(panel.target.querySelector('h2')?.textContent?.trim()).toBe('b.jpg');
    expect(theme.getWallpaperPath()).toBe('');
    expect(ApplyWallpaperOnly).not.toHaveBeenCalled();
});

test('the panel is empty when the grid has no card', async () => {
    const view = usePanel([]);
    await settle();
    expect(view.target.textContent).toContain('Select a wallpaper');
    expect(view.target.querySelectorAll('button')).toHaveLength(0);
});

test('the adapters keep the key, the source and the favorite shape', () => {
    const wh = fromWallhaven(wallhavenWallpaper);
    expect(wh).toMatchObject({
        key: wallhavenWallpaper.path,
        source: 'wallhaven',
        remote: true,
        favoriteType: 'wallhaven',
        sourcePage: 'https://wallhaven.cc/w/w1',
        width: 3840,
        height: 2160,
    });
    expect(wh.favoriteData).toEqual({
        id: 'w1',
        thumbUrl: 'https://th.wallhaven.cc/small/w1.jpg',
        resolution: '3840x2160',
    });
    expect(fromLocal(localWallpaper)).toMatchObject({
        key: localWallpaper.path,
        remote: false,
        favoriteData: {name: 'a.jpg'},
    });
    const gh = fromGitHub({
        name: 'wall.png',
        url: 'https://raw.githubusercontent.com/o/r/main/wall.png',
        size: 10,
        type: 'file',
        path: 'wall.png',
        htmlURL: '',
    });
    expect(gh).toMatchObject({source: 'github', thumb: {kind: 'github'}});
    const fav = fromFavorite({
        path: wallhavenWallpaper.path,
        type: 'wallhaven',
        data: {id: 'w1', thumbUrl: 'https://th.wallhaven.cc/small/w1.jpg'},
    });
    expect(fav.thumb).toEqual({
        kind: 'wallhaven',
        url: 'https://th.wallhaven.cc/small/w1.jpg',
    });
    expect(fav.key).toBe(wh.key);
});

test('mergeAllSources keeps the switch order and drops a repeated key', () => {
    const local = fromLocal(localWallpaper);
    const wh = fromWallhaven(wallhavenWallpaper);
    const favorite = {...wh, source: 'favorites' as const};
    expect(
        mergeAllSources({
            wallhaven: [wh],
            github: [],
            local: [local],
            favorites: [favorite, {...local, source: 'favorites'}],
        }).map(item => item.key)
    ).toEqual([wh.key, local.key]);
    expect(filterByName([wh, local], ' A.JPG ')).toEqual([local]);
});
