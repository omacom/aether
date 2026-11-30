import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import ThemeEditor from '../src/lib/components/editor/ThemeEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {STORAGE_KEYS} from '../src/lib/constants/storage';
import {PRESET_THEMES} from '../src/lib/constants/colors';
import {DEFAULT_PALETTE} from '../src/lib/types/theme';
import {
    ExtractColors,
    OpenFileDialog,
    ScanLocalWallpapers,
} from '../wailsjs/go/main/App';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    PreviewExtractColors: vi.fn(),
    GeneratePaletteFromColor: vi.fn(),
    GetOmarchyCapabilities: vi.fn().mockResolvedValue({
        available: true,
        overrideApps: ['kitty', 'btop'],
    }),
    GetTemplateColors: vi.fn().mockResolvedValue({}),
    ComputeVariables: vi.fn().mockResolvedValue({}),
    GetDominantColors: vi.fn().mockResolvedValue([]),
    OpenFileDialog: vi.fn(),
    ScanLocalWallpapers: vi.fn(),
    GetThumbnail: vi.fn().mockResolvedValue(''),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));

vi.mock('../src/lib/stores/imagecache.svelte', () => ({
    getCachedFullImage: () => '',
    getCachedThumbnail: (path: string) => `data:image/jpeg;base64,${path}`,
    isThumbnailCached: () => true,
    loadFullImage: vi.fn(),
    loadThumbnail: vi.fn(),
    isPending: () => false,
}));

const SAMPLE_LOCAL = [
    {name: 'forest.jpg', path: '/wallpapers/forest.jpg', size: 1024},
    {name: 'ocean.jpg', path: '/wallpapers/ocean.jpg', size: 2048},
    {
        name: 'aether-dark-2k.jpg',
        path: '/wallpapers/Aether/aether-dark-2k.jpg',
        size: 3072,
    },
    {
        name: 'aether-light-2k.jpg',
        path: '/wallpapers/Aether/aether-light-2k.jpg',
        size: 3072,
    },
    {name: 'extra.jpg', path: '/wallpapers/extra.jpg', size: 4096},
];

beforeEach(() => {
    vi.stubGlobal(
        'ResizeObserver',
        class {
            observe() {}
            unobserve() {}
            disconnect() {}
        }
    );
    localStorage.clear();
    theme.reset();
    theme.setIsExtracting(false);
    ui.setScreen('editor');
    ui.setWallpaperSource('all');
    ui.setLibraryTab('blueprints');
    ui.setOnboardingDismissed(false);
    localStorage.removeItem(STORAGE_KEYS.onboardingDismissed);
    ui.reloadOnboardingDismissed();
    vi.mocked(ExtractColors).mockReset().mockResolvedValue(DEFAULT_PALETTE);
    vi.mocked(OpenFileDialog).mockReset().mockResolvedValue('');
    vi.mocked(ScanLocalWallpapers).mockReset().mockResolvedValue(SAMPLE_LOCAL);
});

const button = (target: HTMLElement, text: string) =>
    [...target.querySelectorAll('button')].find(
        b => b.textContent?.trim() === text
    ) as HTMLButtonElement;

test('first open shows onboarding with Skip, starter wallpapers and starter presets', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    expect(target.querySelector('[data-onboarding]')).not.toBeNull();
    expect(target.querySelector('[data-skip-onboarding]')).not.toBeNull();
    expect(target.querySelector('#palette-heading')).toBeNull();

    const starters = [
        ...target.querySelectorAll<HTMLButtonElement>(
            '[data-starter-wallpaper]'
        ),
    ].map(b => b.dataset.starterWallpaper);
    expect(starters).toHaveLength(4);
    expect(starters.slice(0, 2)).toEqual([
        'aether-dark-2k.jpg',
        'aether-light-2k.jpg',
    ]);

    const presets = [
        ...target.querySelectorAll<HTMLButtonElement>('[data-starter-preset]'),
    ].map(b => b.dataset.starterPreset);
    expect(presets).toEqual([
        'Tokyo Night',
        'Catppuccin Mocha',
        'Gruvbox Dark',
        'Catppuccin Latte',
    ]);
});

test('clicking Skip dismisses onboarding, opens the editor and persists across reloads', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    target.querySelector<HTMLButtonElement>('[data-skip-onboarding]')!.click();
    flushSync();

    expect(target.querySelector('[data-onboarding]')).toBeNull();
    expect(target.querySelector('#palette-heading')).not.toBeNull();
    expect(target.querySelector('#preview-heading')).not.toBeNull();
    expect(localStorage.getItem(STORAGE_KEYS.onboardingDismissed)).toBe('1');

    // A fresh launch reads localStorage and opens straight into the editor.
    ui.reloadOnboardingDismissed();
    const second = render(ThemeEditor, {});
    await settle();
    expect(second.target.querySelector('[data-onboarding]')).toBeNull();
    expect(second.target.querySelector('#palette-heading')).not.toBeNull();
});

test('clicking a starter wallpaper extracts colors and completes onboarding', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    const card = target.querySelector<HTMLButtonElement>(
        '[data-starter-wallpaper="aether-dark-2k.jpg"]'
    )!;
    card.click();

    await vi.waitFor(() => expect(ExtractColors).toHaveBeenCalledTimes(1));
    expect(vi.mocked(ExtractColors).mock.calls[0][0]).toBe(
        '/wallpapers/Aether/aether-dark-2k.jpg'
    );
    expect(theme.getWallpaperPath()).toBe(
        '/wallpapers/Aether/aether-dark-2k.jpg'
    );
    expect(ui.getOnboardingDismissed()).toBe(true);
    expect(target.querySelector('[data-onboarding]')).toBeNull();
});

test('Choose image extracts on pick and stays on onboarding on cancel', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    vi.mocked(OpenFileDialog).mockResolvedValueOnce('');
    button(target, 'Choose image…').click();
    await settle();
    expect(target.querySelector('[data-onboarding]')).not.toBeNull();
    expect(ExtractColors).not.toHaveBeenCalled();

    vi.mocked(OpenFileDialog).mockResolvedValueOnce('/pictures/picked.png');
    button(target, 'Choose image…').click();
    await vi.waitFor(() => expect(ExtractColors).toHaveBeenCalledTimes(1));
    expect(theme.getWallpaperPath()).toBe('/pictures/picked.png');
    expect(ui.getOnboardingDismissed()).toBe(true);
});

test('clicking a starter preset loads its palette, sets light mode and dismisses onboarding', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    target
        .querySelector<HTMLButtonElement>(
            '[data-starter-preset="Catppuccin Latte"]'
        )!
        .click();
    flushSync();

    expect(theme.getPalette()).toEqual(PRESET_THEMES['Catppuccin Latte']);
    expect(theme.getLightMode()).toBe(true);
    expect(ui.getOnboardingDismissed()).toBe(true);
    expect(target.querySelector('[data-onboarding]')).toBeNull();
    expect(target.querySelector('#palette-heading')).not.toBeNull();
});

test('navigation shortcuts open Wallpapers and Library, and editing a color dismisses onboarding', async () => {
    const {target} = render(ThemeEditor, {});
    await settle();

    button(target, 'Browse Wallpapers').click();
    expect(ui.getScreen()).toBe('wallpapers');
    expect(ui.getWallpaperSource()).toBe('all');

    ui.setScreen('editor');
    button(target, 'Open Library').click();
    expect(ui.getScreen()).toBe('library');
    expect(ui.getLibraryTab()).toBe('system');

    ui.setScreen('editor');
    theme.setColor(4, '#123456');
    flushSync();
    expect(ui.getOnboardingDismissed()).toBe(true);
    expect(target.querySelector('[data-onboarding]')).toBeNull();
});
