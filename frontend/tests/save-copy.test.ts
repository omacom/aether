import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {
    ExtractColors,
    SaveDataURLToFile,
    SaveImageCopy,
} from '../wailsjs/go/main/App';
import {button, deferred, render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    SaveDataURLToFile: vi.fn(),
    SaveImageCopy: vi.fn(),
    PreviewExtractColors: vi.fn().mockResolvedValue(Array(16).fill('#102030')),
    PreviewExtractColorsFromData: vi
        .fn()
        .mockResolvedValue(Array(16).fill('#102030')),
    ReadImageAsDataURL: vi.fn().mockResolvedValue(''),
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
    SetWallhavenAPIKey: vi.fn(),
}));
vi.mock('../src/lib/utils/canvas-filters', async importOriginal => ({
    ...(await importOriginal<
        typeof import('../src/lib/utils/canvas-filters')
    >()),
    applyFilters: vi.fn(() => 'data:image/jpeg;base64,FULL'),
    renderToCanvas: vi.fn(),
    computeHistogram: vi.fn(() => new Array(256).fill(0)),
}));

const ORIGINAL = '/home/u/w/aether-dark.jpg';
const COPY = '/home/u/Pictures/aether-dark_filtered.jpg';

beforeEach(() => {
    vi.useFakeTimers();
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setWallpaperPath(ORIGINAL);
    setCachedImage(ORIGINAL, 'data:image/png;base64,AA');
    vi.mocked(ExtractColors).mockReset();
    vi.mocked(SaveDataURLToFile).mockReset();
    vi.mocked(SaveImageCopy).mockReset().mockResolvedValue(COPY);
    vi.stubGlobal(
        'ResizeObserver',
        class {
            observe() {}
            unobserve() {}
            disconnect() {}
        }
    );
    Object.defineProperty(HTMLImageElement.prototype, 'naturalWidth', {
        configurable: true,
        get: () => 1920,
    });
    Object.defineProperty(HTMLImageElement.prototype, 'naturalHeight', {
        configurable: true,
        get: () => 1200,
    });
    const context: Record<string, unknown> = {};
    const drawing = new Proxy(context, {
        get: (target, key: string) =>
            key in target ? target[key] : (target[key] = vi.fn(() => drawing)),
    });
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(
        drawing as unknown as CanvasRenderingContext2D
    );
    vi.spyOn(HTMLCanvasElement.prototype, 'toDataURL').mockReturnValue(
        'data:image/jpeg;base64,X'
    );
});

async function openPage() {
    const onclose = vi.fn();
    const {target} = render(WallpaperEditor, {open: true, onclose});
    await settle();
    target
        .querySelector<HTMLImageElement>('img.hidden')!
        .dispatchEvent(new Event('load'));
    await settle();
    return {target, onclose};
}

function change(target: HTMLElement) {
    const slider = target.querySelector<HTMLInputElement>(
        'input[aria-label="Exposure"]'
    )!;
    slider.value = '20';
    slider.dispatchEvent(new Event('input', {bubbles: true}));
    flushSync();
}

test('AC-I.1: Save as copy sits between Reset all and Apply and re-extract', async () => {
    const {target} = await openPage();
    const labels = [...target.querySelectorAll('header button')].map(b =>
        b.textContent?.trim()
    );
    const reset = labels.indexOf('Reset all');
    const save = labels.indexOf('Save as copy');
    const apply = labels.findIndex(l => l?.startsWith('Apply and re-extract'));
    expect(reset).toBeGreaterThan(-1);
    expect(save).toBe(reset + 1);
    expect(apply).toBe(save + 2); // The More menu button sits between.
});

test('AC-I.16: Save as copy is disabled with 0 changes and enabled after a change', async () => {
    const {target} = await openPage();
    expect(button(target, 'Save as copy').disabled).toBe(true);
    change(target);
    expect(button(target, 'Save as copy').disabled).toBe(false);
});

test('AC-I.16: a saved copy shows the path and keeps the page, the wallpaper and the edits', async () => {
    const {target, onclose} = await openPage();
    change(target);

    button(target, 'Save as copy').click();
    await settle();

    expect(SaveImageCopy).toHaveBeenCalledWith(
        'data:image/jpeg;base64,FULL',
        ORIGINAL
    );
    expect(ui.getToastMessage()).toContain(COPY);
    expect(onclose).not.toHaveBeenCalled();
    expect(theme.getWallpaperPath()).toBe(ORIGINAL);
    expect(SaveDataURLToFile).not.toHaveBeenCalled();
    expect(ExtractColors).not.toHaveBeenCalled();
    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Exposure"]')!
            .value
    ).toBe('20');
});

test('AC-I.16: a cancel writes nothing and shows no toast', async () => {
    vi.mocked(SaveImageCopy).mockResolvedValue('');
    const {target, onclose} = await openPage();
    change(target);

    button(target, 'Save as copy').click();
    await settle();

    expect(SaveImageCopy).toHaveBeenCalledTimes(1);
    expect(ui.getToastMessage()).toBe('');
    expect(onclose).not.toHaveBeenCalled();
});

test('AC-I.17: a rejected save shows a toast with the cause, and the page stays open with the edits', async () => {
    vi.mocked(SaveImageCopy).mockRejectedValue('permission denied');
    const {target, onclose} = await openPage();
    change(target);

    button(target, 'Save as copy').click();
    await settle();

    expect(ui.getToastMessage()).toContain('permission denied');
    expect(onclose).not.toHaveBeenCalled();
    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Exposure"]')!
            .value
    ).toBe('20');
    expect(button(target, 'Save as copy').disabled).toBe(false);
});

test('Save as copy and Apply are disabled while the save dialog is open', async () => {
    const pending = deferred<string>();
    vi.mocked(SaveImageCopy).mockReturnValue(pending.promise);
    const {target} = await openPage();
    change(target);

    button(target, 'Save as copy').click();
    await settle();

    expect(button(target, 'Saving…').disabled).toBe(true);
    expect(button(target, 'Apply and re-extract Ctrl ↵').disabled).toBe(true);
    button(target, 'Saving…').click();
    expect(SaveImageCopy).toHaveBeenCalledTimes(1);

    pending.resolve(COPY);
    await settle();
    expect(button(target, 'Save as copy').disabled).toBe(false);
});
