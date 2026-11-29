import {beforeEach, expect, test, vi} from 'vitest';
import LocalBrowser from '../src/lib/components/local/LocalBrowser.svelte';
import GitHubBrowser from '../src/lib/components/github/GitHubBrowser.svelte';
import * as hue from '../src/lib/stores/huefilter.svelte';
import * as local from '../src/lib/stores/local.svelte';
import * as github from '../src/lib/stores/github.svelte';
import * as wallpapers from '../src/lib/stores/wallpapers.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {resetPreviews} from '../src/lib/stores/previews.svelte';
import {HUES, matchesHue} from '../src/lib/utils/hue-filter';
import {
    GetDominantColors,
    GetGitHubThumbnail,
    ListGitHubImages,
    PreviewExtractColors,
    ScanLocalWallpapers,
} from '../wailsjs/go/main/App';
import {button, render, settle as settleOnce} from './setup';

async function settle() {
    for (let i = 0; i < 6; i++) await settleOnce();
}

vi.mock('../wailsjs/go/main/App', () => ({
    GetDominantColors: vi.fn(),
    PreviewExtractColors: vi.fn(),
    ScanLocalWallpapers: vi.fn(),
    ListGitHubImages: vi.fn(),
    GetGitHubThumbnail: vi.fn(),
    GetFavorites: vi.fn().mockResolvedValue([]),
    GetWallpaperTags: vi.fn().mockResolvedValue({labels: [], assignments: {}}),
    GetThumbnail: vi.fn().mockResolvedValue('/thumbnail.png'),
    ReadImageAsDataURL: vi.fn().mockResolvedValue('data:image/png;base64,AA=='),
}));

const file = (name: string) => ({
    path: `/w/${name}`,
    name,
    size: 1024,
    modTime: 1,
});
const names = (target: HTMLElement) =>
    [...target.querySelectorAll('span.block.truncate[title]')].map(
        el => el.textContent
    );

beforeEach(async () => {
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
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
    theme.reset();
    theme.setIsExtracting(false);
    resetPreviews();
    hue.setHue('');
    local.setLocalQuery('');
    wallpapers.clearSelection();
    vi.mocked(GetDominantColors).mockReset();
    vi.mocked(PreviewExtractColors).mockReset();
    vi.mocked(ScanLocalWallpapers).mockReset();
});

test('AC-W.22: a dominant color matches a hue only with weight 10, chroma 0.05 and the hue range', () => {
    const colors = {
        red: {hex: '#e0607e', weight: 40},
        blue: {hex: '#7aa2f7', weight: 50},
        gray: {hex: '#808080', weight: 90},
    };
    expect(matchesHue([colors.red], 'red')).toBe(true);
    expect(matchesHue([colors.blue], 'blue')).toBe(true);
    expect(matchesHue([colors.blue], 'red')).toBe(false);
    // A gray has no chroma, whatever its weight.
    for (const h of HUES) expect(matchesHue([colors.gray], h.id)).toBe(false);
    // A weight under 10 matches nothing.
    expect(matchesHue([{hex: '#7aa2f7', weight: 9}], 'blue')).toBe(false);
    expect(matchesHue([{hex: '#7aa2f7', weight: 10}], 'blue')).toBe(true);
    // A missing or failed result matches nothing.
    expect(matchesHue(undefined, 'blue')).toBe(false);
    expect(matchesHue(null, 'blue')).toBe(false);
    // 1 entry of the list is enough.
    expect(matchesHue([colors.red, colors.blue, colors.gray], 'blue')).toBe(
        true
    );
});

test('AC-W.22: Filter blue keeps the blue card, and a second click shows all 3', async () => {
    vi.mocked(ScanLocalWallpapers).mockResolvedValue([
        file('a.jpg'),
        file('b.jpg'),
        file('c.jpg'),
    ] as never);
    const results: Record<string, {hex: string; weight: number}[]> = {
        '/w/a.jpg': [{hex: '#e0607e', weight: 40}],
        '/w/b.jpg': [{hex: '#7aa2f7', weight: 50}],
        '/w/c.jpg': [{hex: '#808080', weight: 90}],
    };
    vi.mocked(GetDominantColors).mockImplementation(
        (async (path: string) => results[path]) as never
    );
    const {target} = render(LocalBrowser, {});
    await settle();
    expect(names(target)).toEqual(['b.jpg', 'a.jpg', 'c.jpg'].sort());

    button(target, 'Filter blue').click();
    await settle();
    expect(button(target, 'Filter blue').getAttribute('aria-pressed')).toBe(
        'true'
    );
    expect(names(target)).toEqual(['b.jpg']);
    // The selection and the details panel read the same list.
    expect(wallpapers.getVisibleItems().map(i => i.name)).toEqual(['b.jpg']);

    button(target, 'Filter blue').click();
    await settle();
    expect(names(target)).toEqual(['a.jpg', 'b.jpg', 'c.jpg']);
});

test('AC-W.23: a hue scans each card with no result, 1 at a time, and a card with no result does not show', async () => {
    const files = Array.from({length: 20}, (_, i) => file(`w${i}.jpg`));
    vi.mocked(ScanLocalWallpapers).mockResolvedValue(files as never);
    let running = 0;
    let peak = 0;
    const gates: (() => void)[] = [];
    vi.mocked(GetDominantColors).mockImplementation((async (path: string) => {
        running++;
        peak = Math.max(peak, running);
        await new Promise<void>(resolve => gates.push(resolve));
        running--;
        // Only w3 is red.
        return [
            {hex: path.endsWith('/w3.jpg') ? '#e0607e' : '#7aa2f7', weight: 60},
        ];
    }) as never);

    const {target} = render(LocalBrowser, {});
    await settle();
    expect(GetDominantColors).not.toHaveBeenCalled();

    button(target, 'Filter red').click();
    await settle();
    // No card shows while no result exists.
    expect(names(target)).toEqual([]);
    expect(target.textContent).toContain('Scanning colors 0 / 20');

    let finished = 0;
    while (finished < 20) {
        await vi.waitFor(() => expect(gates.length).toBeGreaterThan(finished));
        expect(GetDominantColors).toHaveBeenCalledTimes(finished + 1);
        gates[finished]();
        finished++;
        await settle();
    }
    expect(GetDominantColors).toHaveBeenCalledTimes(20);
    expect(peak).toBe(1);
    expect(names(target)).toEqual(['w3.jpg']);
    // The scan is not a card preview. No preview palette call runs.
    expect(PreviewExtractColors).not.toHaveBeenCalled();
});

test('AC-W.23: a hue off cancels the jobs that wait', async () => {
    const files = Array.from({length: 6}, (_, i) => file(`w${i}.jpg`));
    vi.mocked(ScanLocalWallpapers).mockResolvedValue(files as never);
    const gates: (() => void)[] = [];
    vi.mocked(GetDominantColors).mockImplementation((async () => {
        await new Promise<void>(resolve => gates.push(resolve));
        return [{hex: '#7aa2f7', weight: 60}];
    }) as never);
    const {target} = render(LocalBrowser, {});
    await settle();
    button(target, 'Filter blue').click();
    await settle();
    await vi.waitFor(() => expect(gates.length).toBe(1));
    // The hue goes off. The first job runs on and the other 5 never start.
    button(target, 'Filter blue').click();
    await settle();
    gates[0]();
    await settle();
    await settle();
    expect(GetDominantColors).toHaveBeenCalledTimes(1);
    expect(wallpapers.getVisibleItems()).toHaveLength(6);
});

test('AC-W.23: a main extraction holds the scan', async () => {
    vi.mocked(ScanLocalWallpapers).mockResolvedValue([file('a.jpg')] as never);
    vi.mocked(GetDominantColors).mockResolvedValue([
        {hex: '#7aa2f7', weight: 60},
    ] as never);
    theme.setIsExtracting(true);
    const {target} = render(LocalBrowser, {});
    await settle();
    button(target, 'Filter blue').click();
    await settle();
    expect(GetDominantColors).not.toHaveBeenCalled();
    theme.setIsExtracting(false);
    await vi.waitFor(() => expect(GetDominantColors).toHaveBeenCalledTimes(1));
    await settle();
    expect(names(target)).toEqual(['a.jpg']);
});

test('a failed scan result shows no card and no toast', async () => {
    vi.mocked(ScanLocalWallpapers).mockResolvedValue([file('a.jpg')] as never);
    vi.mocked(GetDominantColors).mockRejectedValue('decode image: bad');
    const {target} = render(LocalBrowser, {});
    await settle();
    button(target, 'Filter blue').click();
    await settle();
    expect(names(target)).toEqual([]);
    expect(ui.getToastQueueDepth()).toBe(0);
});

test('AC-W.6: the GitHub source shows 6 hue swatches and hides folders while a hue is on', async () => {
    github.setURL('https://github.com/owner/repo');
    vi.mocked(ListGitHubImages).mockResolvedValue({
        items: [
            {name: 'sub', path: 'sub', type: 'dir', size: 0, url: ''},
            {
                name: 'x.png',
                path: 'x.png',
                type: 'file',
                size: 1,
                url: 'https://raw.githubusercontent.com/owner/repo/main/x.png',
            },
        ],
    } as never);
    await github.fetchImages();
    const {target} = render(GitHubBrowser, {});
    await settle();
    const labels = [...target.querySelectorAll('button[aria-pressed]')]
        .map(b => b.getAttribute('aria-label'))
        .filter(l => l?.startsWith('Filter '));
    expect(labels).toEqual(HUES.map(h => h.label));
    expect(target.textContent).toContain('Palette preview on every card');
    expect(
        target.querySelector('[aria-label="Open directory sub"]')
    ).not.toBeNull();
    button(target, 'Filter red').click();
    await settle();
    expect(
        target.querySelector('[aria-label="Open directory sub"]')
    ).toBeNull();
});

test('H-1: on GitHub a hue scans only the images with a loaded thumbnail and downloads nothing', async () => {
    const base = 'https://raw.githubusercontent.com/owner/repo/main/';
    github.setURL('https://github.com/owner/repo');
    vi.mocked(ListGitHubImages).mockResolvedValue({
        items: ['seen-red.png', 'seen-blue.png', 'unseen.png'].map(name => ({
            name,
            path: name,
            type: 'file',
            size: 1,
            url: base + name,
        })),
    } as never);
    await github.fetchImages();
    // 2 cards loaded their thumbnail in this session. The third did not.
    setCachedImage('thumb:' + base + 'seen-red.png', 'data:image/png;base64,R');
    setCachedImage(
        'thumb:' + base + 'seen-blue.png',
        'data:image/png;base64,B'
    );
    vi.mocked(GetGitHubThumbnail).mockReset();
    vi.mocked(GetDominantColors).mockImplementation((async (source: string) => [
        {hex: source.endsWith('R') ? '#e0607e' : '#7aa2f7', weight: 60},
    ]) as never);

    const {target} = render(GitHubBrowser, {});
    await settle();
    button(target, 'Filter red').click();
    await settle();

    // 1 read for each loaded thumbnail, from the data URL. No full image.
    expect(GetDominantColors).toHaveBeenCalledTimes(2);
    for (const [source] of vi.mocked(GetDominantColors).mock.calls)
        expect(source).toMatch(/^data:image\/png/);
    expect(GetGitHubThumbnail).not.toHaveBeenCalled();
    expect(wallpapers.getVisibleItems().map(i => i.name)).toEqual([
        'seen-red.png',
    ]);

    // A blue hue never shows the unseen image, and it never downloads it.
    button(target, 'Filter blue').click();
    await settle();
    expect(wallpapers.getVisibleItems().map(i => i.name)).toEqual([
        'seen-blue.png',
    ]);
    expect(GetGitHubThumbnail).not.toHaveBeenCalled();
    expect(GetDominantColors).toHaveBeenCalledTimes(2);

    // With the hue off, the unseen image shows again.
    button(target, 'Filter blue').click();
    await settle();
    expect(wallpapers.getVisibleItems()).toHaveLength(3);
});
