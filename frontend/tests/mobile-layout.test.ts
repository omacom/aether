import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import ColorPaletteGrid from '../src/lib/components/editor/ColorPaletteGrid.svelte';
import DetailsPanel from '../src/lib/components/wallpapers/DetailsPanel.svelte';
import LocalBrowser from '../src/lib/components/local/LocalBrowser.svelte';
import Rail from '../src/lib/components/layout/Rail.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as local from '../src/lib/stores/local.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {ScanLocalWallpapers} from '../wailsjs/go/main/App';
import {button, render, settle} from './setup';

vi.mock('../src/lib/components/layout/ReleaseIndicator.svelte', () =>
    import('./Empty.svelte')
);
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
    ui.setScreen('editor');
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
