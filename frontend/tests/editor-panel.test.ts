import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import LeftPanel from '../src/lib/components/sidebar/LeftPanel.svelte';
import ExtractionModeSelect from '../src/lib/components/sidebar/ExtractionModeSelect.svelte';
import ColorPaletteGrid from '../src/lib/components/editor/ColorPaletteGrid.svelte';
import WallpaperHero from '../src/lib/components/editor/WallpaperHero.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {ExtractColors, PreviewExtractColors} from '../wailsjs/go/main/App';
import {
    EXTRACTION_MODES,
    EXTRACTION_MODE_CARDS,
    PRESET_THEMES,
} from '../src/lib/constants/colors';
import {DEFAULT_PALETTE} from '../src/lib/types/theme';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    PreviewExtractColors: vi.fn(),
    GeneratePaletteFromColor: vi.fn(),
    GetOmarchyCapabilities: vi.fn(),
}));
vi.mock('../src/lib/stores/imagecache.svelte', () => ({
    getCachedFullImage: (path: string) => path,
    loadFullImage: vi.fn(),
    isPending: () => false,
}));

beforeEach(() => {
    theme.reset();
    theme.setIsExtracting(false);
    ui.setScreen('editor');
    vi.mocked(ExtractColors).mockReset();
    vi.mocked(PreviewExtractColors).mockReset().mockResolvedValue([]);
});

const tabs = (target: HTMLElement) => [
    ...target.querySelectorAll<HTMLElement>('[role="tab"]'),
];
const selectedTab = (target: HTMLElement) =>
    tabs(target).filter(t => t.getAttribute('aria-selected') === 'true');
const key = (el: HTMLElement, name: string) => {
    el.dispatchEvent(new KeyboardEvent('keydown', {key: name, bubbles: true}));
    flushSync();
};
const button = (target: HTMLElement, text: string) =>
    [...target.querySelectorAll('button')].find(b =>
        b.textContent?.trim().startsWith(text)
    ) as HTMLButtonElement;

test('AC-E.8: the left panel has 3 tabs and only the open tab is selected', () => {
    const {target} = render(LeftPanel, {});
    expect(target.querySelector('[role="tablist"]')).not.toBeNull();
    expect(tabs(target).map(t => t.textContent?.trim())).toEqual([
        'Extract',
        'Adjust',
        'Presets',
    ]);
    expect(selectedTab(target).map(t => t.textContent?.trim())).toEqual([
        'Extract',
    ]);
    expect(target.querySelector('[role="tabpanel"]')).not.toBeNull();
});

test('AC-E.8: the arrow keys, Home and End move the tab selection', () => {
    const {target} = render(LeftPanel, {});
    const open = () => selectedTab(target)[0].textContent?.trim();
    key(tabs(target)[0], 'ArrowRight');
    expect(open()).toBe('Adjust');
    expect(document.activeElement).toBe(tabs(target)[1]);
    key(tabs(target)[1], 'End');
    expect(open()).toBe('Presets');
    key(tabs(target)[2], 'ArrowRight');
    expect(open()).toBe('Extract');
    key(tabs(target)[0], 'ArrowLeft');
    expect(open()).toBe('Presets');
    key(tabs(target)[2], 'Home');
    expect(open()).toBe('Extract');
});

test('AC-E.10: the 8 mode cards show in order, with a title and a selected state', () => {
    const {target} = render(ExtractionModeSelect, {variant: 'cards'});
    const cards = [
        ...target.querySelectorAll<HTMLButtonElement>(
            'section[aria-label="Extraction mode"] > .grid button'
        ),
    ];
    expect(cards.map(c => c.textContent?.trim())).toEqual([
        'Auto Detect',
        'Pastel',
        'Muted',
        'Bright',
        'Monochromatic',
        'Analogous',
        'Material',
        'Colorful',
    ]);
    expect(EXTRACTION_MODE_CARDS).toHaveLength(8);
    cards.forEach((card, i) => {
        const mode = EXTRACTION_MODES.find(
            m => m.value === EXTRACTION_MODE_CARDS[i]
        )!;
        expect(card.title).toBe(mode.description);
    });
    expect(cards.map(c => c.getAttribute('aria-pressed'))).toEqual([
        'true',
        ...Array(7).fill('false'),
    ]);
});

test('AC-E.11: All 23 opens the grouped list with every mode', () => {
    const {target} = render(ExtractionModeSelect, {variant: 'cards'});
    expect(target.querySelector('ul')).toBeNull();
    const all = button(target, 'All 23');
    expect(all).toBeTruthy();
    all.click();
    flushSync();
    expect(all.getAttribute('aria-expanded')).toBe('true');
    expect(target.querySelectorAll('ul button')).toHaveLength(
        EXTRACTION_MODES.length
    );
});

test('AC-E.12: Re-extract is disabled with no wallpaper and while extracting', async () => {
    const {target} = render(LeftPanel, {});
    const reextract = () =>
        button(target, 'Extract from wallpaper') ??
        button(target, 'Re-extract') ??
        button(target, 'Extracting');
    expect(theme.getWallpaperPath()).toBe('');
    expect(reextract().disabled).toBe(true);

    theme.setWallpaperPath('/wall.png');
    flushSync();
    expect(reextract().disabled).toBe(false);

    theme.setIsExtracting(true);
    flushSync();
    expect(reextract().disabled).toBe(true);
    theme.setIsExtracting(false);
    flushSync();

    vi.mocked(ExtractColors).mockResolvedValue(DEFAULT_PALETTE);
    expect(reextract().disabled).toBe(false);
    reextract().click();
    await vi.waitFor(() => expect(ExtractColors).toHaveBeenCalledTimes(1));
    expect(vi.mocked(ExtractColors).mock.calls[0][0]).toBe('/wall.png');
    expect(button(target, 'Re-extract from wallpaper')).toBeTruthy();
});

test('AC-E.14 and AC-E.15: the Adjust tab keeps Fine-tune mounted and the Presets tab lists 40 presets', () => {
    const {target} = render(LeftPanel, {});
    tabs(target)[1].click();
    flushSync();
    const fine = target.querySelector<HTMLElement>('#fine-tune-content')!;
    expect(fine.hidden).toBe(true);
    const text = (el: Element) => el.textContent?.replace(/\s+/g, ' ');
    expect(
        [...fine.querySelectorAll('label, span')]
            .map(text)
            .filter(t => /^[A-Za-z ]+$/.test(t ?? ''))
    ).toEqual(
        expect.arrayContaining([
            'Saturation',
            'Brightness',
            'Shadows',
            'Highlights',
            'Tint',
            'Black point',
            'White point',
            'Gamma',
        ])
    );
    expect(text(target)).toContain(
        'Shift-click colors to adjust them together. Locked colors stay the same.'
    );
    button(target, 'Fine-tune').click();
    flushSync();
    expect(fine.hidden).toBe(false);

    tabs(target)[2].click();
    flushSync();
    const presets = target.querySelectorAll<HTMLButtonElement>(
        'button[data-preset]'
    );
    expect(presets).toHaveLength(Object.keys(PRESET_THEMES).length);
    expect(presets).toHaveLength(40);
    expect(presets[0].querySelectorAll('[data-strip-segment]')).toHaveLength(
        16
    );
    presets[1].click();
    flushSync();
    expect(theme.getPalette()).toEqual(
        PRESET_THEMES[presets[1].dataset.preset!]
    );
});

test('AC-E.19 and AC-E.20: the palette grid has 8 labeled columns and named swatches', () => {
    theme.setPalette([...DEFAULT_PALETTE]);
    const {target} = render(ColorPaletteGrid, {});
    const column = (el: Element) =>
        el.querySelector(':scope > span')?.getAttribute('title');
    expect(
        [...target.querySelectorAll('[aria-label="Palette colors"] > div')].map(
            column
        )
    ).toEqual([
        'Background',
        'Red',
        'Green',
        'Yellow',
        'Blue',
        'Magenta',
        'Cyan',
        'Foreground',
    ]);
    const swatches = [
        ...target.querySelectorAll<HTMLElement>('[data-swatch-idx]'),
    ].sort((a, b) => Number(a.dataset.swatchIdx) - Number(b.dataset.swatchIdx));
    expect(swatches).toHaveLength(16);
    swatches.forEach((s, i) => {
        expect(s.getAttribute('aria-label')).toMatch(
            new RegExp(`#${DEFAULT_PALETTE[i].slice(1).toUpperCase()}`)
        );
    });
    expect(swatches[4].getAttribute('aria-label')).toMatch(
        /^Blue #[0-9A-F]{6}/
    );
    expect(
        swatches.map(s =>
            s.querySelector('span.font-mono')?.textContent?.trim()
        )
    ).toEqual([
        'BG',
        'RD',
        'GR',
        'YL',
        'BL',
        'MG',
        'CY',
        'FG',
        'DIM',
        'RD+',
        'GR+',
        'YL+',
        'BL+',
        'MG+',
        'CY+',
        'FG+',
    ]);
    const header =
        target.querySelector('#palette-heading')!.parentElement!.parentElement!;
    expect(header.textContent?.replace(/\s+/g, ' ')).toContain(
        'Palette 16 colors · Click to edit Shuffle Randomize'
    );
});

test('AC-E.21: a swatch shows the low-contrast marker only for a failing ratio', () => {
    const palette = [...DEFAULT_PALETTE];
    palette[0] = '#000000';
    palette[1] = '#050505';
    palette[2] = '#ffffff';
    theme.setPalette(palette);
    const {target} = render(ColorPaletteGrid, {});
    const label = (i: number) =>
        target
            .querySelector(`[data-swatch-idx="${i}"]`)!
            .getAttribute('aria-label');
    expect(label(1)).toMatch(/low contrast$/);
    expect(label(2)).not.toMatch(/low contrast/);
    expect(label(0)).not.toMatch(/low contrast/);
});

test('AC-E.16, AC-E.17 and AC-E.33: the hero shows the file name, the size text and the overlay buttons', async () => {
    theme.setWallpaperPath('/pictures/aether-dark.jpg');
    const onedit = vi.fn();
    const {target} = render(WallpaperHero, {onedit});
    await settle();
    expect(target.querySelector('span.font-mono')?.textContent?.trim()).toBe(
        'aether-dark.jpg'
    );
    expect(target.textContent).toContain('Wallpaper only');
    theme.setLastExtractedPath(theme.getWallpaperPath());
    flushSync();
    expect(target.textContent).toContain('Palette source');
    expect(button(target, 'Extract')).toBeUndefined();
    const edit = button(target, 'Edit image');
    const change = button(target, 'Change');
    expect(edit.className).toContain('bg-overlay');
    expect(edit.className).toContain('text-overlay-fg');
    expect(change.className).toContain('bg-overlay');
    edit.click();
    expect(onedit).toHaveBeenCalledTimes(1);
});

test('AC-E.18 and N-19: Change opens the Wallpapers screen and keeps the source', () => {
    theme.setWallpaperPath('/pictures/aether-dark.jpg');
    ui.setWallpaperSource('local');
    ui.setScreen('editor');
    const {target} = render(WallpaperHero, {});
    button(target, 'Change').click();
    expect(ui.getScreen()).toBe('wallpapers');
    expect(ui.getWallpaperSource()).toBe('local');
    ui.setWallpaperSource('all');
});

test('the Extract all button shows only with additional images', async () => {
    theme.setWallpaperPath('/pictures/aether-dark.jpg');
    const {target} = render(WallpaperHero, {});
    await settle();
    expect(button(target, 'Extract all')).toBeUndefined();
    theme.setAdditionalImages(['/pictures/b.jpg']);
    flushSync();
    expect(button(target, 'Extract all')).toBeTruthy();
    expect(
        target.querySelector('[aria-label="View full-size"]')
    ).not.toBeNull();
});
