import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import PreviewSection from '../src/lib/components/editor/PreviewSection.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {render, settle} from './setup';

const ApplyTheme = vi.fn();
vi.mock('../wailsjs/go/main/App', () => ({
    ApplyTheme: (...a: unknown[]) => ApplyTheme(...a),
}));

const PALETTE = [
    '#0e1226',
    '#f2557a',
    '#8ee07a',
    '#f5c451',
    '#5b8cff',
    '#c070f0',
    '#40d0d0',
    '#d9def0',
    '#2a2f55',
    ...Array(7).fill('#ffffff'),
];

const rgb = (hex: string) => {
    const n = parseInt(hex.slice(1), 16);
    return `rgb(${n >> 16}, ${(n >> 8) & 255}, ${n & 255})`;
};

beforeEach(() => {
    theme.reset();
    theme.setPalette([...PALETTE]);
    ui.setPreviewTab('desktop');
    ApplyTheme.mockReset();
});

const tabs = (t: HTMLElement) => [
    ...t.querySelectorAll<HTMLElement>('[role="tab"]'),
];

test('AC-E.37: heading, hint and 3 tabs with Desktop open first', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    expect(target.querySelector('h2')?.textContent?.trim()).toBe('Preview');
    expect(target.textContent).toContain('How the palette lands in your apps');
    expect(tabs(target).map(t => t.textContent?.trim())).toEqual([
        'Desktop',
        'Terminal',
        'Neovim',
    ]);
    expect(tabs(target).map(t => t.getAttribute('aria-selected'))).toEqual([
        'true',
        'false',
        'false',
    ]);
    expect(
        target.querySelector('[data-preview-sample="desktop"]')
    ).not.toBeNull();
});

test('AC-E.37: a tab click opens its sample and the choice stays in the store', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    tabs(target)[2].click();
    flushSync();
    expect(ui.getPreviewTab()).toBe('neovim');
    expect(tabs(target)[2].getAttribute('aria-selected')).toBe('true');
    expect(tabs(target)[0].getAttribute('aria-selected')).toBe('false');
    expect(
        target.querySelector('[data-preview-sample="neovim"]')
    ).not.toBeNull();
});

test('AC-E.38: each sample window uses color 0 and color 7', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    for (const [i, name] of ['desktop', 'terminal', 'neovim'].entries()) {
        tabs(target)[i].click();
        flushSync();
        const win = target.querySelector<HTMLElement>('[data-sample-window]')!;
        expect(win.style.backgroundColor).toBe(rgb(PALETTE[0]));
        expect(win.style.color).toBe(rgb(PALETTE[7]));
        expect(
            target.querySelector(`[data-preview-sample="${name}"]`)
        ).not.toBeNull();
    }
});

test('AC-E.38: the workspace label follows color 4 and no apply runs', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    const label = () =>
        target.querySelector<HTMLElement>('[data-workspace-active]')!;
    expect(label().style.backgroundColor).toBe(rgb('#5b8cff'));
    theme.setColor(4, '#86a9ff');
    flushSync();
    expect(label().style.backgroundColor).toBe(rgb('#86a9ff'));
    expect(ApplyTheme).not.toHaveBeenCalled();
});

test('AC-E.39: the cached wallpaper shows behind the windows, else color 0', async () => {
    theme.setWallpaperPath('/w/a.jpg');
    const {target} = render(PreviewSection, {});
    await settle();
    const sample = () =>
        target.querySelector<HTMLElement>('[data-preview-sample="desktop"]')!;
    expect(sample().style.backgroundImage).toBe('');
    expect(sample().style.backgroundColor).toBe(rgb(PALETTE[0]));
    setCachedImage('/w/a.jpg', 'data:image/png;base64,AAAA');
    flushSync();
    expect(sample().style.backgroundImage).toContain('data:image/png');
});
