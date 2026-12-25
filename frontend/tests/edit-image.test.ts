import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import CropRatioRow from '../src/lib/components/wallpaper-editor/CropRatioRow.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {renderToCanvas} from '../src/lib/utils/canvas-filters';
import {ExtractColors, SaveDataURLToFile} from '../bindings/aether/app';
import {button, render, settle} from './setup';

vi.mock('../bindings/aether/app', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    SaveDataURLToFile: vi.fn(),
    ReadImageAsDataURL: vi.fn().mockResolvedValue(''),
    GetWallhavenConfig: vi.fn().mockResolvedValue({
        detectedResolution: '2560x1440',
    }),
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
const SAVED = '/cache/aether-dark-filtered.jpg';
const NATURAL = {width: 1920, height: 1200};

// A stand-in for Image. It reports the width of the canvas that made its
// data URL, so a test can check the size of the thumbnail copy.
let lastCanvasWidth = 0;
class FakeImage {
    onload: (() => void) | null = null;
    naturalWidth = 0;
    naturalHeight = 0;
    set src(_value: string) {
        this.naturalWidth = lastCanvasWidth;
        this.naturalHeight = 135;
        queueMicrotask(() => this.onload?.());
    }
}

beforeEach(() => {
    vi.useFakeTimers();
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setWallpaperPath(ORIGINAL);
    ui.setScreen('wallpapers');
    setCachedImage(ORIGINAL, 'data:image/png;base64,AA');
    vi.mocked(ExtractColors).mockReset();
    vi.mocked(SaveDataURLToFile).mockReset().mockResolvedValue(SAVED);
    vi.mocked(renderToCanvas).mockClear();
    vi.stubGlobal('Image', FakeImage);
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
        get: () => NATURAL.width,
    });
    Object.defineProperty(HTMLImageElement.prototype, 'naturalHeight', {
        configurable: true,
        get: () => NATURAL.height,
    });
    // Every drawing method is a no-op. The curve editor draws on this context.
    const context: Record<string, unknown> = {};
    const drawing = new Proxy(context, {
        get: (target, key: string) =>
            key in target ? target[key] : (target[key] = vi.fn(() => drawing)),
    });
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(
        drawing as unknown as CanvasRenderingContext2D
    );
    vi.spyOn(HTMLCanvasElement.prototype, 'toDataURL').mockImplementation(
        function (this: HTMLCanvasElement) {
            lastCanvasWidth = this.width;
            return 'data:image/jpeg;base64,THUMB';
        }
    );
});

async function openPage() {
    const onclose = vi.fn();
    const {target} = render(WallpaperEditor, {open: true, onclose});
    await settle();
    const decoded = target.querySelector<HTMLImageElement>('img.hidden')!;
    decoded.dispatchEvent(new Event('load'));
    await settle();
    return {
        target,
        onclose,
        page: target.querySelector<HTMLElement>('.fixed')!,
    };
}

// The view switch in the top bar. A look named Original also has this text.
function viewButton(target: HTMLElement, label: string) {
    const found = [
        ...target.querySelectorAll<HTMLButtonElement>(
            'button:not(section[aria-label="Looks"] button)'
        ),
    ].find(el => el.textContent?.trim() === label);
    if (!found) throw new Error(`Missing view button: ${label}`);
    return found;
}

function lookButton(target: HTMLElement, label: string) {
    const found = [
        ...target.querySelectorAll<HTMLButtonElement>(
            'section[aria-label="Looks"] button[aria-pressed]'
        ),
    ].find(el => el.getAttribute('title') === label);
    if (!found) throw new Error(`Missing look: ${label}`);
    return found;
}

function setSlider(target: HTMLElement, name: string, value: number) {
    const slider = target.querySelector<HTMLInputElement>(
        `input[aria-label="${name}"]`
    )!;
    slider.value = String(value);
    slider.dispatchEvent(new Event('input', {bubbles: true}));
    flushSync();
}

function pressKey(
    page: HTMLElement,
    init: KeyboardEventInit,
    type = 'keydown'
) {
    page.dispatchEvent(
        new KeyboardEvent(type, {bubbles: true, cancelable: true, ...init})
    );
    flushSync();
}

test('AC-I.7: Ctrl+Enter saves the edit, sets the wallpaper, shows the Editor and extracts 1 time', async () => {
    const palette = Array(16).fill('#224466');
    vi.mocked(ExtractColors).mockResolvedValue(palette);
    const {target, page, onclose} = await openPage();
    setSlider(target, 'Exposure', 20);

    pressKey(page, {key: 'Enter', ctrlKey: true});
    await settle();

    expect(SaveDataURLToFile).toHaveBeenCalledWith(
        'data:image/jpeg;base64,FULL',
        ORIGINAL
    );
    expect(theme.getWallpaperPath()).toBe(SAVED);
    expect(onclose).toHaveBeenCalledTimes(1);
    expect(ui.getScreen()).toBe('editor');
    expect(ExtractColors).toHaveBeenCalledTimes(1);
    expect(vi.mocked(ExtractColors).mock.calls[0][0]).toBe(SAVED);
    expect(theme.getPalette()).toEqual(palette);
});

test('AC-I.7: the Apply and re-extract button does the same as Ctrl+Enter', async () => {
    vi.mocked(ExtractColors).mockResolvedValue(Array(16).fill('#224466'));
    const {target} = await openPage();
    setSlider(target, 'Exposure', 20);

    button(target, 'Apply and re-extract Ctrl ↵').click();
    await settle();

    expect(theme.getWallpaperPath()).toBe(SAVED);
    expect(ExtractColors).toHaveBeenCalledTimes(1);
});

test('AC-I.8: a failed extraction keeps the new wallpaper and the old palette, and shows the main toast', async () => {
    vi.mocked(ExtractColors).mockRejectedValue('decode image: unknown format');
    const before = [...theme.getPalette()];
    const {target, page} = await openPage();
    setSlider(target, 'Exposure', 20);

    pressKey(page, {key: 'Enter', ctrlKey: true});
    await settle();

    expect(theme.getWallpaperPath()).toBe(SAVED);
    expect(ExtractColors).toHaveBeenCalledTimes(1);
    expect(theme.getPalette()).toEqual(before);
    expect(ui.getToastMessage()).toBe(
        'Couldn’t extract colors from that image'
    );
});

test('F-7: a failed save keeps the page open with the edits and shows the main toast', async () => {
    vi.mocked(SaveDataURLToFile).mockRejectedValue(
        new Error('permission denied')
    );
    const {target, page, onclose} = await openPage();
    setSlider(target, 'Exposure', 20);

    pressKey(page, {key: 'Enter', ctrlKey: true});
    await settle();

    expect(onclose).not.toHaveBeenCalled();
    expect(theme.getWallpaperPath()).toBe(ORIGINAL);
    expect(ExtractColors).not.toHaveBeenCalled();
    expect(ui.getToastMessage()).toBe('Failed to apply: permission denied');
});

test('F-7: a plain string error gives the main toast text, with no cause', async () => {
    vi.mocked(SaveDataURLToFile).mockRejectedValue('permission denied');
    const {target, page} = await openPage();
    setSlider(target, 'Exposure', 20);

    pressKey(page, {key: 'Enter', ctrlKey: true});
    await settle();

    expect(ui.getToastMessage()).toBe('Failed to apply: ');
});

test('AC-I.19: each look thumbnail renders 1 time from 1 copy of 240 px or less', async () => {
    const {target} = await openPage();
    const thumbCalls = () =>
        vi
            .mocked(renderToCanvas)
            .mock.calls.filter(([source]) => source instanceof FakeImage);
    expect(thumbCalls()).toHaveLength(19);
    const sources = new Set(thumbCalls().map(([source]) => source));
    expect(sources.size).toBe(1);
    const copy = [...sources][0] as unknown as FakeImage;
    expect(copy.naturalWidth).toBeGreaterThan(0);
    expect(copy.naturalWidth).toBeLessThanOrEqual(240);

    for (const value of [5, 10, 15, 20, 25]) {
        setSlider(target, 'Exposure', value);
        await vi.advanceTimersByTimeAsync(500);
    }
    await settle();

    expect(thumbCalls()).toHaveLength(19);
});

test('AC-I.23: the Crop tab shows Match my monitor, and a click sets the ratio of the screen', async () => {
    const {target} = await openPage();
    button(target, 'Crop').click();
    await settle();

    const matches = [...target.querySelectorAll('button')].filter(
        el => el.textContent?.trim() === 'Match my monitor · 2560 × 1440'
    );
    // 1 in the tab and 1 below the canvas.
    expect(matches).toHaveLength(2);

    matches[0].click();
    await settle();

    // 1920 x 1200 at 2560 : 1440 crops to 1920 x 1080.
    expect(target.textContent).toContain('1920 x 1080');
    expect(matches[0].getAttribute('aria-pressed')).toBe('true');
});

test('AC-I.23: without a detected resolution the button does not show', () => {
    const {target} = render(CropRatioRow, {
        ratio: 0,
        monitor: null,
        onselect: () => {},
    });
    expect(target.textContent).not.toContain('Match my monitor');
    expect(
        [...target.querySelectorAll('button')].map(b => b.textContent?.trim())
    ).toEqual([
        'Free',
        '1:1',
        '16:9',
        '21:9',
        '4:3',
        '3:2',
        '9:16',
        '3:4',
        '2:3',
    ]);
});

test('the Crop tab turns crop mode on, and Escape turns it off before it closes the page', async () => {
    const {target, page, onclose} = await openPage();
    button(target, 'Crop').click();
    await settle();
    expect(
        target.querySelector('[role="tab"][aria-selected="true"]')?.textContent
    ).toContain('Crop');

    pressKey(page, {key: 'Escape'});
    expect(onclose).not.toHaveBeenCalled();
    expect(
        target.querySelector('[role="tab"][aria-selected="true"]')?.textContent
    ).toContain('Adjust');

    pressKey(page, {key: 'Escape'});
    expect(onclose).toHaveBeenCalledTimes(1);
});

test('Split and Original are disabled with 0 changes', async () => {
    const {target} = await openPage();
    expect(viewButton(target, 'Split').disabled).toBe(true);
    expect(viewButton(target, 'Original').disabled).toBe(true);
    setSlider(target, 'Exposure', 20);
    expect(viewButton(target, 'Split').disabled).toBe(false);
    expect(viewButton(target, 'Original').disabled).toBe(false);
});

test('holding \\ shows the original and the release shows the edit again', async () => {
    const {target, page} = await openPage();
    setSlider(target, 'Exposure', 20);
    const canvas = () =>
        target.querySelector<HTMLCanvasElement>('canvas.absolute')!;
    expect(canvas().classList.contains('hidden')).toBe(false);

    pressKey(page, {key: '\\'});
    expect(canvas().classList.contains('hidden')).toBe(true);
    expect(viewButton(target, 'Edited').getAttribute('aria-pressed')).toBe(
        'true'
    );

    pressKey(page, {key: '\\'}, 'keyup');
    expect(canvas().classList.contains('hidden')).toBe(false);
});

test('B and Space toggle Original, and return to the view before', async () => {
    const {target, page} = await openPage();
    setSlider(target, 'Exposure', 20);
    viewButton(target, 'Split').click();
    flushSync();

    pressKey(page, {key: 'b'});
    expect(viewButton(target, 'Original').getAttribute('aria-pressed')).toBe(
        'true'
    );
    pressKey(page, {key: ' '});
    expect(viewButton(target, 'Split').getAttribute('aria-pressed')).toBe(
        'true'
    );
});

test('AC-I.2: the subtitle counts the adjustments and names the look', async () => {
    const {target} = await openPage();
    const subtitle = () => target.querySelector('header p')!.textContent;
    expect(subtitle()).toBe('aether-dark.jpg · 1920 × 1200 · no changes');

    button(target, 'Cinematic').click();
    flushSync();
    expect(subtitle()).toBe(
        'aether-dark.jpg · 1920 × 1200 · 5 adjustments · Cinematic'
    );
    expect(button(target, 'Cinematic').getAttribute('aria-pressed')).toBe(
        'true'
    );

    setSlider(target, 'Exposure', 20);
    expect(subtitle()).toBe('aether-dark.jpg · 1920 × 1200 · 6 adjustments');
});

test('AC-I.30: Original is the first look, Poster stays, and the count reads 19', async () => {
    const {target} = await openPage();
    const names = [
        ...target.querySelectorAll<HTMLButtonElement>(
            'section[aria-label="Looks"] button[aria-pressed]'
        ),
    ].map(b => b.getAttribute('title'));
    expect(names[0]).toBe('Original');
    expect(names).toContain('Poster');
    expect(names).toHaveLength(19);
    expect(
        target.querySelector('section[aria-label="Looks"] h2')?.textContent
    ).toMatch(/Looks\s+19/);
    // With 0 changes, Original is selected, and the subtitle ends with no changes.
    expect(lookButton(target, 'Original').getAttribute('aria-pressed')).toBe(
        'true'
    );
    expect(lookButton(target, 'Original').className).toContain('border-accent');
    expect(target.querySelector('header p')!.textContent).toMatch(
        /no changes$/
    );
});

test('AC-I.30: a click on Original equals Reset all, and Ctrl+Z restores the change', async () => {
    const {target, page} = await openPage();
    setSlider(target, 'Exposure', 20);
    await vi.advanceTimersByTimeAsync(500);
    expect(target.querySelector('header p')!.textContent).toMatch(
        /1 adjustment$/
    );
    expect(lookButton(target, 'Original').getAttribute('aria-pressed')).toBe(
        'false'
    );

    lookButton(target, 'Original').click();
    await vi.advanceTimersByTimeAsync(500);
    flushSync();
    expect(target.querySelector('header p')!.textContent).toBe(
        'aether-dark.jpg · 1920 × 1200 · no changes'
    );
    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Exposure"]')!
            .value
    ).toBe('0');

    pressKey(page, {key: 'z', ctrlKey: true});
    await vi.advanceTimersByTimeAsync(500);
    flushSync();
    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Exposure"]')!
            .value
    ).toBe('20');
});

test('AC-I.31: the save prompt, the import toast and the delete title say look', async () => {
    const prompt = vi.fn(() => 'Mine');
    vi.stubGlobal('prompt', prompt);
    const {target} = await openPage();
    setSlider(target, 'Exposure', 20);
    button(target, 'Looks menu').click();
    await settle();
    const item = [
        ...document.querySelectorAll<HTMLElement>('[role="menuitem"]'),
    ].find(el => el.textContent?.trim() === 'Save current look')!;
    item.click();
    await settle();
    expect(prompt).toHaveBeenCalledWith('Look name:', 'My look');
    expect(lookButton(target, 'Mine')).toBeTruthy();
    expect(
        target
            .querySelector(
                'section[aria-label="Looks"] [aria-label="Delete Mine"]'
            )
            ?.getAttribute('title')
    ).toBe('Delete look');
});

test('a custom look from main loads and applies', async () => {
    localStorage.setItem(
        'aether.customPresets',
        JSON.stringify([
            {name: 'Old Custom', values: {brightness: 120, sepia: 20}},
        ])
    );
    const {target} = await openPage();
    expect(
        target.querySelector('section[aria-label="Looks"] h2')?.textContent
    ).toMatch(/Looks\s+20/);
    button(target, 'Old Custom').click();
    flushSync();
    expect(target.querySelector('header p')!.textContent).toBe(
        'aether-dark.jpg · 1920 × 1200 · 2 adjustments · Old Custom'
    );
});

test('each value button resets its slider and has the label Reset <name>', async () => {
    const {target} = await openPage();
    setSlider(target, 'Contrast', 120);
    const reset = button(target, 'Reset Contrast');
    expect(reset.textContent?.trim()).toBe('+20');
    reset.click();
    flushSync();
    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Contrast"]')!
            .value
    ).toBe('100');
});

test('the groups hold the sliders of AC-I.11', async () => {
    const {target} = await openPage();
    for (const open of ['Detail', 'Effects']) {
        const header = [
            ...target.querySelectorAll('button[aria-expanded]'),
        ].find(el => el.textContent?.trim() === open) as HTMLButtonElement;
        expect(header.getAttribute('aria-expanded')).toBe('false');
        header.click();
        flushSync();
    }
    const groups = [...target.querySelectorAll('aside section')].map(
        section => ({
            title: section
                .querySelector('button[aria-expanded]')
                ?.textContent?.trim(),
            sliders: [...section.querySelectorAll('input[type="range"]')].map(
                el => el.getAttribute('aria-label')
            ),
        })
    );
    const byTitle = Object.fromEntries(groups.map(g => [g.title, g.sliders]));
    expect(byTitle.Light).toEqual([
        'Exposure',
        'Brightness',
        'Contrast',
        'Highlights',
        'Shadows',
    ]);
    expect(byTitle.Color).toEqual([
        'Saturation',
        'Temperature',
        'Tint',
        'Hue Shift',
        'Fade',
    ]);
    expect(byTitle.Detail).toEqual([
        'Blur',
        'Sharpen',
        'Clarity',
        'Grain',
        'Vignette',
        'Color Noise',
    ]);
    expect(byTitle.Effects).toEqual([
        'Sepia',
        'Posterize',
        'Pixelate',
        'Oil Paint',
        'Invert',
    ]);
});

test('Super with Z or Enter does not undo or apply the edit', async () => {
    const {target, page, onclose} = await openPage();
    setSlider(target, 'Exposure', 20);
    await vi.advanceTimersByTimeAsync(500);
    flushSync();

    pressKey(page, {key: 'z', metaKey: true});
    pressKey(page, {key: 'Enter', metaKey: true});
    await vi.advanceTimersByTimeAsync(500);
    flushSync();

    expect(
        target.querySelector<HTMLInputElement>('input[aria-label="Exposure"]')!
            .value
    ).toBe('20');
    expect(SaveDataURLToFile).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
});
