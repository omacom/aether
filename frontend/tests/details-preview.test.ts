import {beforeEach, expect, test, vi} from 'vitest';
import DetailsPanel from '../src/lib/components/wallpapers/DetailsPanel.svelte';
import PaletteTerminal from '../src/lib/components/wallpapers/PaletteTerminal.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {resetPreviews} from '../src/lib/stores/previews.svelte';
import {
    fromGitHub,
    fromLocal,
    fromWallhaven,
} from '../src/lib/utils/wallpaper-items';
import type * as wallhaven from '../bindings/aether/internal/wallhaven/models';
import type * as wallpaper from '../bindings/aether/internal/wallpaper/models';
import {
    CacheWallhavenThumbnail,
    ExtractColors,
    GetGitHubThumbnail,
    PreviewExtractColors,
    PreviewExtractColorsFromData,
} from '../bindings/aether/app';
import {button, deferred, render, settle as settleOnce} from './setup';

async function settle() {
    for (let i = 0; i < 6; i++) await settleOnce();
}

vi.mock('../bindings/aether/app', () => ({
    PreviewExtractColors: vi.fn(),
    PreviewExtractColorsFromData: vi.fn(),
    CacheWallhavenThumbnail: vi.fn(),
    GetGitHubThumbnail: vi.fn(),
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    DownloadWallpaper: vi.fn(),
    GetWallhavenTags: vi.fn().mockResolvedValue([]),
    GetFavorites: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumbnail.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));

const PALETTE = [
    '#18111c',
    '#c25669',
    '#70cb7f',
    '#cbb470',
    '#708ecb',
    '#c256a2',
    '#70cbc4',
    '#dcd5e0',
    ...Array.from({length: 8}, (_, i) => `#${i + 1}${i + 1}${i + 1}aaa`),
];

const localWallpaper = {
    path: '/home/user/Wallpapers/a.jpg',
    name: 'a.jpg',
    size: 1024,
    modTime: 1,
} as wallpaper.WallpaperInfo;
const wallhavenWallpaper = {
    id: 'w1',
    path: 'https://w.wallhaven.cc/full/w1.jpg',
    resolution: '3840x2160',
    file_size: 2_400_000,
    thumbs: {large: 'https://th.wallhaven.cc/lg/w1.jpg'},
} as unknown as wallhaven.WallpaperInfo;

const swatches = (target: HTMLElement) => [
    ...target.querySelectorAll<HTMLElement>('[data-palette-swatch]'),
];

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
    resetPreviews();
    wallpapers.clearSelection();
    wallpapers.setVisibleItems([]);
    wallpapers.setUseBusy(false);
    vi.mocked(PreviewExtractColors)
        .mockReset()
        .mockResolvedValue(PALETTE as never);
    vi.mocked(PreviewExtractColorsFromData)
        .mockReset()
        .mockResolvedValue(PALETTE as never);
    vi.mocked(CacheWallhavenThumbnail)
        .mockReset()
        .mockResolvedValue('/cache/w1.jpg');
    vi.mocked(GetGitHubThumbnail)
        .mockReset()
        .mockResolvedValue({
            dataURL: 'data:image/png;base64,AA==',
            width: 2,
            height: 1,
        } as never);
    vi.mocked(ExtractColors)
        .mockReset()
        .mockResolvedValue(PALETTE as never);
});

test('AC-W.26: Palette preview shows 16 swatches in 8 columns with the mode label, and Use makes the same palette', async () => {
    theme.setExtractionMode('pastel');
    theme.setLightMode(true);
    wallpapers.setVisibleItems([fromLocal(localWallpaper)]);
    const {target} = render(DetailsPanel, {});
    await settle();

    expect(PreviewExtractColors).toHaveBeenCalledExactlyOnceWith(
        localWallpaper.path,
        true,
        'pastel'
    );
    const grid = target.querySelector('[data-palette-grid]')!;
    expect(grid.className).toContain('grid-cols-8');
    const cells = swatches(target);
    expect(cells).toHaveLength(16);
    expect(cells.map(c => c.title)).toEqual(PALETTE);
    expect(target.querySelector('[data-preview-mode]')!.textContent).toBe(
        'Pastel · light'
    );
    expect(target.textContent).toContain('Palette preview');

    button(target, 'Use and extract palette').click();
    await settle();
    expect(theme.getPalette()).toEqual(PALETTE);
});

test('AC-W.26: the label says dark in dark mode and the panel keeps its order', async () => {
    theme.setLightMode(false);
    wallpapers.setVisibleItems([fromLocal(localWallpaper)]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(target.querySelector('[data-preview-mode]')!.textContent).toMatch(
        / · dark$/
    );
    const text = target.textContent!;
    const order = [
        'a.jpg',
        'Palette preview',
        'Use and extract palette',
        'Set as wallpaper only',
    ].map(t => text.indexOf(t));
    expect(order).toEqual([...order].sort((a, b) => a - b));
    expect(order.every(i => i >= 0)).toBe(true);
    // The terminal sample follows the swatches.
    expect(target.querySelector('[data-palette-terminal]')).not.toBeNull();
});

test('AC-W.27: a Wallhaven item shows 16 empty swatches until the preview loads, from a cached thumbnail', async () => {
    const thumb = deferred<string>();
    vi.mocked(CacheWallhavenThumbnail).mockReturnValue(thumb.promise);
    wallpapers.setVisibleItems([fromWallhaven(wallhavenWallpaper)]);
    const {target} = render(DetailsPanel, {});
    await settle();
    let cells = swatches(target);
    expect(cells).toHaveLength(16);
    expect(
        cells.every(c => c.className.includes('bg-bg-elevated') && !c.title)
    ).toBe(true);
    expect(target.querySelector('[data-palette-terminal]')).toBeNull();

    thumb.resolve('/cache/th-1.jpg');
    await settle();
    expect(CacheWallhavenThumbnail).toHaveBeenCalledExactlyOnceWith(
        'https://th.wallhaven.cc/lg/w1.jpg'
    );
    expect(PreviewExtractColors).toHaveBeenCalledExactlyOnceWith(
        '/cache/th-1.jpg',
        theme.getLightMode(),
        theme.getExtractionMode()
    );
    cells = swatches(target);
    expect(cells.map(c => c.title)).toEqual(PALETTE);
});

test('a GitHub item previews from its thumbnail data URL', async () => {
    const item = fromGitHub({
        name: 'g.png',
        path: 'g.png',
        type: 'file',
        size: 10,
        url: 'https://raw.githubusercontent.com/o/r/main/g.png',
    } as never);
    wallpapers.setVisibleItems([item]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(PreviewExtractColorsFromData).toHaveBeenCalledExactlyOnceWith(
        'data:image/png;base64,AA==',
        theme.getLightMode(),
        theme.getExtractionMode()
    );
    // The card and the preview share 1 thumbnail download.
    expect(GetGitHubThumbnail).toHaveBeenCalledTimes(1);
    expect(swatches(target).map(c => c.title)).toEqual(PALETTE);
});

test('a failed preview keeps the empty swatches and shows no toast', async () => {
    vi.mocked(PreviewExtractColors).mockRejectedValue('decode image: bad');
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    wallpapers.setVisibleItems([fromLocal(localWallpaper)]);
    const {target} = render(DetailsPanel, {});
    await settle();
    expect(swatches(target)).toHaveLength(16);
    expect(swatches(target).every(c => !c.title)).toBe(true);
    expect(ui.getToastQueueDepth()).toBe(0);
    warn.mockRestore();
});

test('AC-W.28: the terminal sample uses colors 0, 2, 3, 4, 5 and 7', async () => {
    const colors = Array.from({length: 16}, () => '#000001');
    colors[0] = '#18111c';
    colors[2] = '#70cb7f';
    colors[3] = '#cbb470';
    colors[4] = '#708ecb';
    colors[5] = '#c256a2';
    colors[7] = '#dcd5e0';
    const {target} = render(PaletteTerminal, {colors});
    const box = target.querySelector<HTMLElement>('[data-palette-terminal]')!;
    const rgb = (hex: string) => {
        const probe = document.createElement('span');
        probe.style.color = hex;
        return probe.style.color;
    };
    const bg = (hex: string) => {
        const probe = document.createElement('span');
        probe.style.backgroundColor = hex;
        return probe.style.backgroundColor;
    };
    expect(box.style.backgroundColor).toBe(bg(colors[0]));
    expect(box.style.color).toBe(rgb(colors[7]));
    const color = (kind: string) =>
        [...box.querySelectorAll<HTMLElement>(`[data-term="${kind}"]`)].map(
            el => el.style.color
        );
    expect(color('path')).toEqual([rgb(colors[4])]);
    expect(color('prompt')).toEqual([rgb(colors[2])]);
    expect(color('check')).toEqual([
        rgb(colors[2]),
        rgb(colors[2]),
        rgb(colors[2]),
    ]);
    expect(color('warn')).toEqual([rgb(colors[3])]);
    expect(color('branch')).toEqual([rgb(colors[5])]);
    expect(box.querySelectorAll('div')).toHaveLength(3);
});
