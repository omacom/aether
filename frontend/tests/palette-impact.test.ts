import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {requestPreview, resetPreviews} from '../src/lib/stores/previews.svelte';
import {impactLabel, meanChannelDelta} from '../src/lib/utils/palette-impact';
import {
    PreviewExtractColors,
    PreviewExtractColorsFromData,
} from '../wailsjs/go/main/App';
import {button, deferred, render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    PreviewExtractColors: vi.fn(),
    PreviewExtractColorsFromData: vi.fn(),
    ReadImageAsDataURL: vi.fn().mockResolvedValue(''),
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
    SetWallhavenAPIKey: vi.fn(),
}));
vi.mock('../src/lib/utils/canvas-filters', async importOriginal => ({
    ...(await importOriginal<
        typeof import('../src/lib/utils/canvas-filters')
    >()),
    renderToCanvas: vi.fn(),
    computeHistogram: vi.fn(() => new Array(256).fill(0)),
}));

const ORIGINAL = '/home/u/w/aether-dark.jpg';
const gray = (v: number) =>
    Array(16).fill('#' + v.toString(16).padStart(2, '0').repeat(3));

test('meanChannelDelta is the mean of 48 absolute channel differences', () => {
    expect(meanChannelDelta(gray(0), gray(10))).toBe(10);
    const a = gray(0);
    const b = gray(0);
    b[0] = '#303030'; // 3 channels of 48 differ by 48
    expect(meanChannelDelta(a, b)).toBeCloseTo((48 * 3) / 48);
    expect(meanChannelDelta(gray(50), gray(40))).toBe(10);
});

test('AC-I.25: the impact text follows the limits 3 and 14', () => {
    expect(impactLabel(0)).toEqual({
        text: 'No meaningful change',
        strong: false,
    });
    expect(impactLabel(2.99).text).toBe('No meaningful change');
    expect(impactLabel(3)).toEqual({
        text: 'Subtle shift · 3 avg Δ',
        strong: false,
    });
    expect(impactLabel(13.4).text).toBe('Subtle shift · 13 avg Δ');
    expect(impactLabel(14)).toEqual({
        text: 'Strong shift · 14 avg Δ',
        strong: true,
    });
    expect(impactLabel(20.6).text).toBe('Strong shift · 21 avg Δ');
});

beforeEach(() => {
    vi.useFakeTimers();
    resetPreviews();
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setWallpaperPath(ORIGINAL);
    setCachedImage(ORIGINAL, 'data:image/png;base64,AA');
    vi.mocked(PreviewExtractColors).mockReset().mockResolvedValue(gray(0));
    vi.mocked(PreviewExtractColorsFromData)
        .mockReset()
        .mockResolvedValue(gray(10));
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
        'data:image/png;base64,EDIT'
    );
});

async function openPage() {
    const {target} = render(WallpaperEditor, {open: true, onclose: vi.fn()});
    await settle();
    target
        .querySelector<HTMLImageElement>('img.hidden')!
        .dispatchEvent(new Event('load'));
    await settle();
    await vi.advanceTimersByTimeAsync(0);
    await settle();
    return target;
}

function change(target: HTMLElement, value: number) {
    const slider = target.querySelector<HTMLInputElement>(
        'input[aria-label="Exposure"]'
    )!;
    slider.value = String(value);
    slider.dispatchEvent(new Event('input', {bubbles: true}));
    flushSync();
}

async function wait(ms: number) {
    await vi.advanceTimersByTimeAsync(ms);
    await settle();
}

function strip(target: HTMLElement, id: 'before' | 'after'): string[] {
    return [
        ...target.querySelectorAll<HTMLElement>(`[data-strip="${id}"] > span`),
    ].map(s => s.style.background);
}

const section = (target: HTMLElement) =>
    target.querySelector<HTMLElement>('section[aria-labelledby]')!;

test('AC-I.24: the section shows the heading, the text and 2 strips of 16 segments', async () => {
    const target = await openPage();
    const text = section(target).textContent ?? '';
    expect(text).toContain('Palette impact');
    expect(text).toContain('What extraction will find after these edits');
    expect(strip(target, 'before')).toHaveLength(16);
    expect(strip(target, 'after')).toHaveLength(16);
});

test('AC-I.26: with 0 changes After equals Before and no edit is extracted', async () => {
    const target = await openPage();
    await wait(600);

    expect(PreviewExtractColors).toHaveBeenCalledTimes(1);
    expect(vi.mocked(PreviewExtractColors).mock.calls[0][0]).toBe(ORIGINAL);
    expect(strip(target, 'before')).toEqual(strip(target, 'after'));
    expect(strip(target, 'before')[0]).toBe('rgb(0, 0, 0)');
    expect(section(target).textContent).toContain('No meaningful change');
    expect(PreviewExtractColorsFromData).not.toHaveBeenCalled();
});

test('AC-I.25: After shows the edit palette 300 ms after the last change, and Subtle shift shows the rounded number', async () => {
    const target = await openPage();
    change(target, 10);
    await wait(250);
    expect(PreviewExtractColorsFromData).not.toHaveBeenCalled();
    change(target, 12); // restarts the 300 ms
    await wait(250);
    expect(PreviewExtractColorsFromData).not.toHaveBeenCalled();
    await wait(100);

    expect(PreviewExtractColorsFromData).toHaveBeenCalledTimes(1);
    expect(vi.mocked(PreviewExtractColorsFromData).mock.calls[0][0]).toBe(
        'data:image/png;base64,EDIT'
    );
    expect(strip(target, 'before')[0]).toBe('rgb(0, 0, 0)');
    expect(strip(target, 'after')[0]).toBe('rgb(10, 10, 10)');
    expect(section(target).textContent).toContain('Subtle shift · 10 avg Δ');
});

test('AC-I.25: a small shift reads No meaningful change', async () => {
    vi.mocked(PreviewExtractColorsFromData).mockResolvedValue(gray(2));
    const target = await openPage();
    change(target, 10);
    await wait(400);
    expect(section(target).textContent).toContain('No meaningful change');
});

test('AC-I.25: a strong shift shows as a chip with the warning fill and ink', async () => {
    vi.mocked(PreviewExtractColorsFromData).mockResolvedValue(gray(30));
    const target = await openPage();
    change(target, 10);
    await wait(400);
    const chip = section(target).querySelector<HTMLElement>(
        '[data-impact="strong"]'
    )!;
    expect(chip.textContent).toBe('Strong shift · 30 avg Δ');
    expect(chip.className).toContain('bg-warning');
    expect(chip.className).toContain('text-warning-fg');
});

test('AC-I.26: the old After strip stays until the new one completes', async () => {
    const target = await openPage();
    change(target, 10);
    await wait(400);
    expect(strip(target, 'after')[0]).toBe('rgb(10, 10, 10)');

    const next = deferred<string[]>();
    vi.mocked(PreviewExtractColorsFromData).mockReturnValue(next.promise);
    change(target, 40);
    await wait(400);
    expect(PreviewExtractColorsFromData).toHaveBeenCalledTimes(2);
    expect(strip(target, 'after')[0]).toBe('rgb(10, 10, 10)');
    expect(section(target).getAttribute('aria-busy')).toBe('true');

    next.resolve(gray(20));
    await wait(0);
    expect(strip(target, 'after')[0]).toBe('rgb(20, 20, 20)');
    expect(section(target).getAttribute('aria-busy')).toBe('false');
});

test('an edit that went back to the same values uses the session result', async () => {
    const target = await openPage();
    change(target, 10);
    await wait(400);
    change(target, 40);
    await wait(400);
    expect(PreviewExtractColorsFromData).toHaveBeenCalledTimes(2);
    change(target, 10);
    await wait(400);
    expect(PreviewExtractColorsFromData).toHaveBeenCalledTimes(2);
});

test('a failed preview shows the message and Try again, and no toast', async () => {
    vi.mocked(PreviewExtractColorsFromData).mockRejectedValue(
        new Error('decode failed')
    );
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    const target = await openPage();
    change(target, 10);
    await wait(400);

    expect(section(target).textContent).toContain(
        'Could not preview the palette.'
    );
    expect(ui.getToastMessage()).toBe('');

    vi.mocked(PreviewExtractColorsFromData).mockResolvedValue(gray(10));
    button(section(target), 'Try again').click();
    await wait(400);
    expect(strip(target, 'after')[0]).toBe('rgb(10, 10, 10)');
    expect(section(target).textContent).not.toContain('Could not preview');
});

test('T-5: closing the page drops the Before job that waits behind a running job', async () => {
    const blocker = deferred<string[]>();
    requestPreview('blocker', () => blocker.promise);
    const {target, destroy} = render(WallpaperEditor, {
        open: true,
        onclose: vi.fn(),
    });
    await settle();
    target
        .querySelector<HTMLImageElement>('img.hidden')!
        .dispatchEvent(new Event('load'));
    await settle();
    await vi.advanceTimersByTimeAsync(0);
    await settle();
    expect(PreviewExtractColors).not.toHaveBeenCalled();

    await destroy();
    blocker.resolve(gray(0));
    await wait(500);

    expect(PreviewExtractColors).not.toHaveBeenCalled();
});
