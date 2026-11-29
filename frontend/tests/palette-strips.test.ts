import {beforeEach, expect, test, vi} from 'vitest';
import WallpaperCard from '../src/lib/components/wallpapers/WallpaperCard.svelte';
import LocalBrowser from '../src/lib/components/local/LocalBrowser.svelte';
import * as hue from '../src/lib/stores/huefilter.svelte';
import * as local from '../src/lib/stores/local.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import {resetPreviews} from '../src/lib/stores/previews.svelte';
import {fromGitHub} from '../src/lib/utils/wallpaper-items';
import {
    GetGitHubThumbnail,
    PreviewExtractColors,
    PreviewExtractColorsFromData,
    ScanLocalWallpapers,
} from '../wailsjs/go/main/App';
import {render, settle as settleOnce} from './setup';

async function settle() {
    for (let i = 0; i < 6; i++) await settleOnce();
}

vi.mock('../wailsjs/go/main/App', () => ({
    PreviewExtractColors: vi.fn(),
    PreviewExtractColorsFromData: vi.fn(),
    GetGitHubThumbnail: vi.fn(),
    ScanLocalWallpapers: vi.fn(),
    GetFavorites: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumbnail.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));

// An observer that the test drives. Each observed element reports on request.
type Entry = {element: Element; callback: IntersectionObserverCallback};
let observed: Entry[] = [];
class FakeObserver {
    constructor(private callback: IntersectionObserverCallback) {}
    observe(element: Element) {
        observed.push({element, callback: this.callback});
    }
    unobserve() {}
    disconnect() {
        observed = observed.filter(e => e.callback !== this.callback);
    }
}

function cardRoots(target: HTMLElement): Element[] {
    const roots = observed
        .map(e => e.element)
        .filter(el => el.querySelector('[data-palette-strip]'));
    // Keep the order of the grid.
    return [...target.querySelectorAll('[data-palette-strip]')]
        .map(strip => roots.find(r => r.contains(strip))!)
        .filter(Boolean);
}

function setInView(element: Element, isIntersecting: boolean) {
    for (const e of observed.filter(o => o.element === element))
        e.callback(
            [{target: element, isIntersecting}] as IntersectionObserverEntry[],
            {} as IntersectionObserver
        );
}

const file = (name: string) => ({
    path: `/w/${name}`,
    name,
    size: 1024,
    modTime: 1,
});
const palette = (seed: number) =>
    Array.from(
        {length: 16},
        (_, i) => `#${(seed * 16 + i).toString(16).padStart(6, '0')}`
    );
const segments = (strip: Element) => [
    ...strip.querySelectorAll<HTMLElement>('[data-strip-segment]'),
];

// jsdom has no layout. A grid of 1000 x 2000 px mounts all 12 cards.
for (const [name, value] of [
    ['clientWidth', 1000],
    ['clientHeight', 2000],
] as const) {
    Object.defineProperty(HTMLElement.prototype, name, {
        configurable: true,
        get: () => value,
    });
}

beforeEach(async () => {
    observed = [];
    vi.stubGlobal('IntersectionObserver', FakeObserver);
    vi.stubGlobal(
        'ResizeObserver',
        class {
            observe() {}
            disconnect() {}
            unobserve() {}
        }
    );
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setIsExtracting(false);
    resetPreviews();
    hue.setHue('');
    local.setLocalQuery('');
    wallpapers.clearSelection();
    vi.mocked(PreviewExtractColors).mockReset();
    vi.mocked(PreviewExtractColorsFromData).mockReset();
    vi.mocked(GetGitHubThumbnail).mockReset();
    vi.mocked(ScanLocalWallpapers)
        .mockReset()
        .mockResolvedValue(
            Array.from({length: 12}, (_, i) =>
                file(`w${String(i).padStart(2, '0')}.jpg`)
            ) as never
        );
});

test('AC-W.24: 4 of 12 cards in view call the preview method, 1 at a time, and each strip shows colors 0 to 6', async () => {
    let running = 0;
    let peak = 0;
    vi.mocked(PreviewExtractColors).mockImplementation((async (
        path: string
    ) => {
        running++;
        peak = Math.max(peak, running);
        await Promise.resolve();
        running--;
        return palette(Number(path.match(/w(\d+)/)![1]));
    }) as never);

    const {target} = render(LocalBrowser, {});
    await settle();
    const roots = cardRoots(target);
    expect(roots.length).toBeGreaterThanOrEqual(12);
    // Nothing is in view yet. No call runs, and each strip is empty.
    expect(PreviewExtractColors).not.toHaveBeenCalled();
    const strips = () => [...target.querySelectorAll('[data-palette-strip]')];
    for (const strip of strips()) {
        expect(segments(strip)).toHaveLength(0);
        expect(strip.className).toContain('bg-bg-elevated');
    }

    roots.slice(0, 4).forEach(root => setInView(root, true));
    await settle();
    await vi.waitFor(() =>
        expect(PreviewExtractColors).toHaveBeenCalledTimes(4)
    );
    expect(peak).toBe(1);
    expect(
        vi
            .mocked(PreviewExtractColors)
            .mock.calls.map(c => c[0])
            .sort()
    ).toEqual(['/w/w00.jpg', '/w/w01.jpg', '/w/w02.jpg', '/w/w03.jpg']);
    // The call uses the current mode and Base.
    expect(vi.mocked(PreviewExtractColors).mock.calls[0].slice(1)).toEqual([
        theme.getLightMode(),
        theme.getPendingExtractionMode() ?? theme.getExtractionMode(),
    ]);

    await settle();
    const all = strips();
    for (let i = 0; i < 4; i++) {
        expect(segments(all[i]).map(s => s.style.backgroundColor)).toHaveLength(
            7
        );
    }
    const first = segments(all[0]).map(s => s.style.backgroundColor);
    const expected = palette(0)
        .slice(0, 7)
        .map(hex => {
            const probe = document.createElement('span');
            probe.style.backgroundColor = hex;
            return probe.style.backgroundColor;
        });
    expect(first).toEqual(expected);
    // A card out of view keeps the empty strip.
    expect(segments(all[5])).toHaveLength(0);

    // A card that leaves the view and returns makes no new call.
    setInView(roots[0], false);
    await settle();
    setInView(roots[0], true);
    await settle();
    expect(PreviewExtractColors).toHaveBeenCalledTimes(4);
});

test('AC-W.24: a card that leaves the view cancels its waiting job', async () => {
    const gates: (() => void)[] = [];
    vi.mocked(PreviewExtractColors).mockImplementation((async () => {
        await new Promise<void>(resolve => gates.push(resolve));
        return palette(1);
    }) as never);
    const {target} = render(LocalBrowser, {});
    await settle();
    const roots = cardRoots(target);
    roots.slice(0, 3).forEach(root => setInView(root, true));
    await settle();
    await vi.waitFor(() => expect(gates.length).toBe(1));
    // Card 3 leaves before its turn.
    setInView(roots[2], false);
    await settle();
    gates[0]();
    await vi.waitFor(() => expect(gates.length).toBe(2));
    gates[1]();
    await settle();
    await settle();
    expect(PreviewExtractColors).toHaveBeenCalledTimes(2);
});

test('AC-W.25: a rejected preview keeps the empty strip and shows no toast', async () => {
    vi.mocked(PreviewExtractColors).mockRejectedValue('decode image: bad');
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const {target} = render(LocalBrowser, {});
    await settle();
    const roots = cardRoots(target);
    setInView(roots[0], true);
    await settle();
    await vi.waitFor(() =>
        expect(PreviewExtractColors).toHaveBeenCalledTimes(1)
    );
    await settle();
    const strip = target.querySelector('[data-palette-strip]')!;
    expect(segments(strip)).toHaveLength(0);
    expect(strip.className).toContain('bg-bg-elevated');
    expect(ui.getToastQueueDepth()).toBe(0);
    expect(warn).toHaveBeenCalled();
    warn.mockRestore();
});

test('a main extraction holds the strips', async () => {
    vi.mocked(PreviewExtractColors).mockResolvedValue(palette(2) as never);
    theme.setIsExtracting(true);
    const {target} = render(LocalBrowser, {});
    await settle();
    setInView(cardRoots(target)[0], true);
    await settle();
    expect(PreviewExtractColors).not.toHaveBeenCalled();
    theme.setIsExtracting(false);
    await vi.waitFor(() =>
        expect(PreviewExtractColors).toHaveBeenCalledTimes(1)
    );
});

test('T-7: Retry preview on a GitHub card with a failed thumbnail loads the thumbnail again and shows the strip', async () => {
    const url = 'https://raw.githubusercontent.com/o/r/main/retry.png';
    vi.mocked(GetGitHubThumbnail)
        .mockRejectedValueOnce(new Error('network'))
        .mockResolvedValue({
            dataURL: 'data:image/png;base64,AA==',
            width: 10,
            height: 10,
        } as never);
    vi.mocked(PreviewExtractColorsFromData).mockResolvedValue(
        palette(3) as never
    );
    const item = fromGitHub({
        name: 'retry.png',
        path: 'retry.png',
        type: 'file',
        size: 1,
        url,
    } as never);
    const {target} = render(WallpaperCard, {item, onselect: () => {}});
    await settle();
    setInView(cardRoots(target)[0], true);
    await settle();
    // The thumbnail failed, so the palette job failed and the strip is empty.
    const stripEl = () => target.querySelector('[data-palette-strip]')!;
    expect(segments(stripEl())).toHaveLength(0);
    expect(PreviewExtractColorsFromData).not.toHaveBeenCalled();

    [...target.querySelectorAll('button')]
        .find(b => b.textContent?.trim() === 'Retry preview')!
        .click();
    await settle();

    expect(GetGitHubThumbnail).toHaveBeenCalledTimes(2);
    expect(PreviewExtractColorsFromData).toHaveBeenCalledTimes(1);
    expect(segments(stripEl())).toHaveLength(7);
});
