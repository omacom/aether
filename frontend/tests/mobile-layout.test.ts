import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import ColorPaletteGrid from '../src/lib/components/editor/ColorPaletteGrid.svelte';
import DetailsPanel from '../src/lib/components/wallpapers/DetailsPanel.svelte';
import EditorTopBar from '../src/lib/components/layout/EditorTopBar.svelte';
import LocalBrowser from '../src/lib/components/local/LocalBrowser.svelte';
import Rail from '../src/lib/components/layout/Rail.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as local from '../src/lib/stores/local.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {setCardSize} from '../src/lib/stores/cardsize.svelte';
import {computeGridWindow} from '../src/lib/utils/grid-window';
import {ScanLocalWallpapers} from '../wailsjs/go/main/App';
import {button, render, settle} from './setup';

vi.mock('../src/lib/components/layout/ReleaseIndicator.svelte', () =>
    import('./Empty.svelte')
);
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));
vi.mock('../wailsjs/go/main/App', () => ({
    ScanLocalWallpapers: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumb.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
    GetFavorites: vi.fn().mockResolvedValue([]),
}));

beforeEach(() => {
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
    theme.reset();
    ui.syncViewportSidebar(false);
    ui.setSidebarVisible(true);
    ui.setLiveApply(false);
    ui.setLivePending(false);
    ui.setScreen('editor');
    setCardSize('small');
    local.setLocalQuery('');
    wallpapers.setVisibleItems([]);
    vi.mocked(ScanLocalWallpapers).mockReset().mockResolvedValue([]);
});

test('syncViewportSidebar collapses on narrow screens and restores desktop preference', () => {
    ui.setSidebarVisible(true);
    ui.syncViewportSidebar(true);
    expect(ui.getSidebarVisible()).toBe(false);

    // User can still toggle the mobile sheet open without clobbering desktop pref.
    ui.toggleSidebar();
    expect(ui.getSidebarVisible()).toBe(true);
    ui.setSidebarVisible(false);
    expect(ui.getSidebarVisible()).toBe(false);

    ui.syncViewportSidebar(false);
    expect(ui.getSidebarVisible()).toBe(true);

    // Desktop preference of hidden is also preserved across a narrow round-trip.
    ui.setSidebarVisible(false);
    ui.syncViewportSidebar(true);
    expect(ui.getSidebarVisible()).toBe(false);
    ui.syncViewportSidebar(false);
    expect(ui.getSidebarVisible()).toBe(false);
});

test('narrow responsive classes keep Rail, Palette, and DetailsPanel usable under 640px', () => {
    const rail = render(Rail, {});
    const nav = rail.target.querySelector('nav')!;
    expect(nav.className).toContain('order-last');
    expect(nav.className).toContain('sm:order-first');
    expect(nav.className).toContain('flex-row');
    expect(nav.className).toContain('sm:flex-col');

    const palette = render(ColorPaletteGrid, {});
    const grid = palette.target.querySelector('[role="grid"]')!;
    expect(grid.className).toContain('grid-cols-4');
    expect(grid.className).toContain('sm:grid-cols-8');

    const details = render(DetailsPanel, {});
    const aside = details.target.querySelector('aside')!;
    expect(aside.className).toContain('w-full');
    expect(aside.className).toContain('sm:w-[280px]');
});

test('LocalBrowser shows folder filter chips only when multiple local sources exist', async () => {
    vi.mocked(ScanLocalWallpapers).mockResolvedValue([
        {path: '/home/u/Wallpapers/a.jpg', name: 'a.jpg', size: 100, modTime: 1},
    ]);
    const single = render(LocalBrowser, {});
    await settle();
    await settle();
    expect(
        single.target.querySelector('[aria-label="Filter by folder"]')
    ).toBeNull();

    vi.mocked(ScanLocalWallpapers).mockResolvedValue([
        {
            path: '/home/u/Pictures/Camera/IMG-1.jpg',
            name: 'Camera/IMG-1.jpg',
            size: 200,
            modTime: 3,
        },
        {
            path: '/home/u/Pictures/holiday.png',
            name: 'Pictures/holiday.png',
            size: 150,
            modTime: 2,
        },
        {path: '/home/u/Wallpapers/a.jpg', name: 'a.jpg', size: 100, modTime: 1},
    ]);
    const multi = render(LocalBrowser, {});
    await settle();
    await settle();
    const group = multi.target.querySelector('[aria-label="Filter by folder"]');
    expect(group).not.toBeNull();
    expect(group?.textContent).toContain('Camera (1)');
    expect(group?.textContent).toContain('Pictures (1)');
    expect(group?.textContent).toContain('Wallpapers (1)');

    button(multi.target, 'Camera (1)').click();
    flushSync();
    expect(wallpapers.getVisibleItems().map(i => i.path)).toEqual([
        '/home/u/Pictures/Camera/IMG-1.jpg',
    ]);
});

test('EditorTopBar keeps Live apply visible and toggleable in More actions on narrow viewports', async () => {
    ui.setLiveApply(true);
    ui.syncViewportSidebar(true);
    const {target} = render(EditorTopBar, {});
    const moreBtn = button(target, 'More actions');
    expect(moreBtn.getAttribute('title')).toContain('Live apply is on');

    moreBtn.click();
    await settle();
    const toggle = target.querySelector<HTMLButtonElement>(
        '[role="menuitemcheckbox"]'
    );
    expect(toggle).not.toBeNull();
    expect(toggle?.getAttribute('aria-checked')).toBe('true');
    expect(toggle?.textContent).toContain('Live apply');
    expect(toggle?.textContent).toContain('On');

    toggle?.click();
    flushSync();
    expect(ui.getLiveApply()).toBe(false);
    expect(toggle?.getAttribute('aria-checked')).toBe('false');
    expect(toggle?.textContent).toContain('Off');
});

test('ColorPaletteGrid keyboard navigation follows 4-column visual rows on narrow viewports', async () => {
    ui.syncViewportSidebar(true);
    const {target} = render(ColorPaletteGrid, {});
    const grid = target.querySelector<HTMLElement>('[role="grid"]')!;

    const press = async (fromIdx: number, key: string): Promise<number> => {
        const swatch = target.querySelector<HTMLElement>(
            `[data-swatch-idx="${fromIdx}"]`
        )!;
        swatch.focus();
        swatch.dispatchEvent(
            new KeyboardEvent('keydown', {key, bubbles: true, cancelable: true})
        );
        await settle();
        const active = document.activeElement as HTMLElement | null;
        return Number(active?.dataset?.swatchIdx ?? -1);
    };

    // Row 0 is [0, 1, 2, 3]: ArrowRight from 3 wraps to 0 (not 4 two rows below).
    expect(await press(3, 'ArrowRight')).toBe(0);
    expect(await press(0, 'ArrowLeft')).toBe(3);
    // Vertical traversal along column 0 walks 0 -> 8 -> 4 -> 12 -> 0.
    expect(await press(0, 'ArrowDown')).toBe(8);
    expect(await press(8, 'ArrowDown')).toBe(4);
    expect(await press(4, 'ArrowDown')).toBe(12);
    expect(await press(12, 'ArrowDown')).toBe(0);
    expect(await press(0, 'ArrowUp')).toBe(12);
    // Home/End stay on the current visual row ([4, 5, 6, 7]).
    expect(await press(5, 'Home')).toBe(4);
    expect(await press(5, 'End')).toBe(7);

    // Desktop 8-column mode preserves [0..7] / [8..15].
    ui.syncViewportSidebar(false);
    flushSync();
    expect(grid.className).toContain('sm:grid-cols-8');
    expect(await press(3, 'ArrowRight')).toBe(4);
    expect(await press(5, 'Home')).toBe(0);
    expect(await press(5, 'End')).toBe(7);
});

test('LocalBrowser aligns grid windowing padding with narrow p-3 breakpoint', async () => {
    ui.syncViewportSidebar(true);
    const many = Array.from({length: 30}, (_, i) => ({
        path: `/home/u/Wallpapers/w-${i}.jpg`,
        name: `w-${i}.jpg`,
        size: 100,
        modTime: 100 - i,
    }));
    vi.mocked(ScanLocalWallpapers).mockResolvedValue(many);

    let resizeCb: ResizeObserverCallback | null = null;
    vi.stubGlobal(
        'ResizeObserver',
        class {
            constructor(cb: ResizeObserverCallback) {
                resizeCb = cb;
            }
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );

    const {target} = render(LocalBrowser, {});
    await settle();
    await settle();

    const scroller = target.querySelector<HTMLDivElement>(
        '.flex-1.overflow-y-auto'
    )!;
    Object.defineProperty(scroller, 'clientWidth', {
        configurable: true,
        value: 520,
    });
    Object.defineProperty(scroller, 'clientHeight', {
        configurable: true,
        value: 600,
    });
    resizeCb?.([], {} as ResizeObserver);
    await settle();

    const expectedTwoCol = computeGridWindow({
        containerWidth: 520,
        containerHeight: 600,
        scrollTop: 0,
        itemCount: 30,
        minCardWidth: 240,
        gap: 14,
        padding: 12,
        metaRowHeight: 64,
        cardBorder: 1,
        bufferRows: 3,
    });
    expect(expectedTwoCol.columns).toBe(2);
    const spacers = scroller.querySelectorAll<HTMLDivElement>('[aria-hidden="true"]');
    const bottomSpacer = spacers[spacers.length - 1];
    expect(bottomSpacer.style.height).toBe(`${expectedTwoCol.bottomSpacer}px`);
});
