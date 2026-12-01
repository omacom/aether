import {afterEach, beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {
    DEFAULT_FILTERS,
    applyToneCurves,
    buildCurveLUT,
    hasActiveFilters,
    renderToCanvas,
    type Filters,
} from '../src/lib/utils/canvas-filters';
import {button, render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ExtractColors: vi.fn(),
    ExtractColorsFromImages: vi.fn(),
    SetExtractionMode: vi.fn(),
    PreviewExtractColors: vi.fn().mockResolvedValue(Array(16).fill('#102030')),
    PreviewExtractColorsFromData: vi
        .fn()
        .mockResolvedValue(Array(16).fill('#102030')),
    ReadImageAsDataURL: vi.fn().mockResolvedValue(''),
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
    SetWallhavenAPIKey: vi.fn(),
}));

// The R curve maps 128 to 200. The 2 points keep the curve close to a line.
const R_128_TO_200: [number, number][] = [[128 / 255, 200 / 255]];
const RGB_128_TO_160: [number, number][] = [[128 / 255, 160 / 255]];
const R_160_TO_200: [number, number][] = [[160 / 255, 200 / 255]];

const luts = (f: Partial<Filters>) => ({
    rgb: buildCurveLUT(f.curvePoints ?? []),
    r: buildCurveLUT(f.curvePointsR ?? []),
    g: buildCurveLUT(f.curvePointsG ?? []),
    b: buildCurveLUT(f.curvePointsB ?? []),
});

test('AC-I.27: an R curve changes the red channel only', () => {
    expect(
        applyToneCurves(128, 128, 128, luts({curvePointsR: R_128_TO_200}))
    ).toEqual([200, 128, 128]);
});

test('AC-I.27: the RGB curve applies before the R curve', () => {
    expect(
        applyToneCurves(
            128,
            128,
            128,
            luts({curvePoints: RGB_128_TO_160, curvePointsR: R_160_TO_200})
        )
    ).toEqual([200, 160, 160]);
});

test('identity curves leave a pixel unchanged', () => {
    expect(applyToneCurves(10, 128, 250, luts({}))).toEqual([10, 128, 250]);
});

// Run the real pixel loop on 1 pixel.
function renderPixel(filters: Filters, pixel: number[]): number[] {
    const data = new Uint8ClampedArray([...pixel, 255]);
    let written: Uint8ClampedArray | null = null;
    const context: Record<string, unknown> = {};
    const ctx = new Proxy(context, {
        get: (target, key: string) => {
            if (key === 'getImageData') return () => ({data});
            if (key === 'putImageData')
                return (image: {data: Uint8ClampedArray}) => {
                    written = image.data;
                };
            return key in target
                ? target[key]
                : (target[key] = vi.fn(() => ctx));
        },
    });
    const canvas = document.createElement('canvas');
    vi.spyOn(canvas, 'getContext').mockReturnValue(
        ctx as unknown as CanvasRenderingContext2D
    );
    const img = {naturalWidth: 1, naturalHeight: 1} as HTMLImageElement;
    renderToCanvas(img, filters, canvas);
    const out = written ?? data;
    return [out[0], out[1], out[2]];
}

test('AC-I.27: the pixel loop applies the RGB curve, then R, G and B', () => {
    expect(
        renderPixel(
            {...DEFAULT_FILTERS, curvePointsR: R_128_TO_200},
            [128, 128, 128]
        )
    ).toEqual([200, 128, 128]);
    expect(
        renderPixel(
            {
                ...DEFAULT_FILTERS,
                curvePoints: RGB_128_TO_160,
                curvePointsR: R_160_TO_200,
            },
            [128, 128, 128]
        )
    ).toEqual([200, 160, 160]);
});

test('with no channel curve the pixel loop gives the main result', () => {
    // main applies 1 table to all channels, and then the other filters.
    const lut = buildCurveLUT(RGB_128_TO_160)!;
    expect(
        renderPixel(
            {...DEFAULT_FILTERS, curvePoints: RGB_128_TO_160},
            [128, 40, 250]
        )
    ).toEqual([lut[128], lut[40], lut[250]]);
    expect(
        renderPixel({...DEFAULT_FILTERS, brightness: 120}, [100, 50, 200])
    ).toEqual([120, 60, 240]);
});

// Recorded from the filter code of main at fd54ed6 for the same input.
const MAIN_PIXELS = [128, 128, 128, 30, 90, 200, 250, 10, 60];
const MAIN_RESULTS: {values: Partial<Filters>; out: number[]}[] = [
    {
        values: {brightness: 120, contrast: 90},
        out: [151, 151, 151, 45, 110, 229, 255, 24, 78],
    },
    {
        values: {exposure: 30, shadows: 20, highlights: -20, saturation: 130},
        out: [146, 146, 146, 47, 118, 217, 255, 26, 91],
    },
    {
        values: {temperature: 30, tint: -20, fade: 20, hueRotate: 90},
        out: [141, 138, 123, 166, 69, 170, 78, 108, 0],
    },
    {
        values: {
            curvePoints: [
                [0.3, 0.2],
                [0.7, 0.8],
            ],
            strength: 60,
            contrast: 110,
        },
        out: [128, 128, 128, 16, 74, 219, 255, 1, 40],
    },
];

test('with no channel curve the filters give the pixels that main gave', () => {
    for (const {values, out} of MAIN_RESULTS) {
        const got: number[] = [];
        for (let i = 0; i < MAIN_PIXELS.length; i += 3) {
            got.push(
                ...renderPixel(
                    {...DEFAULT_FILTERS, ...values},
                    MAIN_PIXELS.slice(i, i + 3)
                )
            );
        }
        expect(got, JSON.stringify(values)).toEqual(out);
    }
});

test('the master strength scales the channel curves toward identity', () => {
    const half = renderPixel(
        {...DEFAULT_FILTERS, curvePointsR: R_128_TO_200, strength: 50},
        [128, 128, 128]
    );
    expect(half[0]).toBeGreaterThan(128);
    expect(half[0]).toBeLessThan(200);
    expect(half.slice(1)).toEqual([128, 128]);
});

test('a channel curve counts as an active filter', () => {
    expect(hasActiveFilters(DEFAULT_FILTERS)).toBe(false);
    for (const key of ['curvePointsR', 'curvePointsG', 'curvePointsB']) {
        expect(
            hasActiveFilters({...DEFAULT_FILTERS, [key]: R_128_TO_200})
        ).toBe(true);
    }
});

// The page
const ORIGINAL = '/home/u/w/aether-dark.jpg';

beforeEach(() => {
    vi.useFakeTimers();
    theme.reset();
    theme.setWallpaperPath(ORIGINAL);
    setCachedImage(ORIGINAL, 'data:image/png;base64,AA');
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

afterEach(() => {
    vi.unstubAllGlobals();
});

async function openPage() {
    const {target} = render(WallpaperEditor, {open: true, onclose: vi.fn()});
    await settle();
    target
        .querySelector<HTMLImageElement>('img.hidden')!
        .dispatchEvent(new Event('load'));
    await settle();
    return {target, page: target.querySelector<HTMLElement>('.fixed')!};
}

function channelButton(target: HTMLElement, label: string) {
    return [
        ...target.querySelectorAll<HTMLButtonElement>(
            '[aria-label="Curve channel"] button'
        ),
    ].find(b => b.textContent?.trim() === label)!;
}

function pressed(target: HTMLElement) {
    return [
        ...target.querySelectorAll<HTMLButtonElement>(
            '[aria-label="Curve channel"] button'
        ),
    ]
        .filter(b => b.getAttribute('aria-pressed') === 'true')
        .map(b => b.textContent?.trim());
}

// Click on the curve plot to add a point.
function addPoint(target: HTMLElement) {
    const plot = target
        .querySelector('[aria-label="Curve channel"]')!
        .closest('section')!
        .querySelector('canvas')!;
    vi.spyOn(plot, 'getBoundingClientRect').mockReturnValue({
        left: 0,
        top: 0,
        width: 256,
        height: 120,
        right: 256,
        bottom: 120,
        x: 0,
        y: 0,
        toJSON: () => ({}),
    });
    plot.dispatchEvent(
        new MouseEvent('mousedown', {
            bubbles: true,
            clientX: 128,
            clientY: 30,
            button: 0,
        })
    );
    plot.dispatchEvent(new MouseEvent('mouseup', {bubbles: true}));
    flushSync();
}

test('AC-I.28: the channel switch has RGB, R, G and B with aria-pressed, and RGB is on at open', async () => {
    const {target} = await openPage();
    for (const label of ['RGB', 'R', 'G', 'B']) {
        expect(channelButton(target, label)).toBeTruthy();
    }
    expect(pressed(target)).toEqual(['RGB']);

    channelButton(target, 'R').click();
    flushSync();
    expect(pressed(target)).toEqual(['R']);
    channelButton(target, 'B').click();
    flushSync();
    expect(pressed(target)).toEqual(['B']);
});

test('AC-I.28: each open of the page starts on RGB', async () => {
    const first = await openPage();
    channelButton(first.target, 'G').click();
    flushSync();
    expect(pressed(first.target)).toEqual(['G']);
    first.target.remove();

    const second = await openPage();
    expect(pressed(second.target)).toEqual(['RGB']);
});

test('AC-I.28: Reset all clears the 4 curves, and Ctrl+Z undoes a channel change', async () => {
    const {target, page} = await openPage();
    channelButton(target, 'R').click();
    flushSync();
    addPoint(target);
    // A channel curve is an edit: the subtitle counts it.
    expect(target.querySelector('header p')!.textContent).toContain(
        '1 adjustment'
    );

    vi.advanceTimersByTime(500); // The history commits after 400 ms.
    flushSync();
    page.dispatchEvent(
        new KeyboardEvent('keydown', {
            key: 'z',
            ctrlKey: true,
            bubbles: true,
            cancelable: true,
        })
    );
    flushSync();
    expect(target.querySelector('header p')!.textContent).toContain(
        'no changes'
    );

    addPoint(target);
    expect(target.querySelector('header p')!.textContent).toContain(
        '1 adjustment'
    );
    button(target, 'Reset all').click();
    flushSync();
    expect(target.querySelector('header p')!.textContent).toContain(
        'no changes'
    );
});
