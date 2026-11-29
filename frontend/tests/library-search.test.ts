import {beforeEach, expect, test, vi} from 'vitest';
import LibraryScreen from '../src/lib/components/screens/LibraryScreen.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setLibraryQuery} from '../src/lib/stores/library.svelte';
import {
    ListBase16Presets,
    ListBlueprints,
    LoadOmarchyThemes,
} from '../wailsjs/go/main/App';
import {render, settle} from './setup';

const {omarchy} = vi.hoisted(() => ({omarchy: {available: false}}));

vi.mock('../wailsjs/go/main/App', () => ({
    ListBlueprints: vi.fn(),
    LoadOmarchyThemes: vi.fn(),
    ListBase16Presets: vi.fn(),
    DeleteBlueprint: vi.fn(),
    BlueprintExists: vi.fn().mockResolvedValue(false),
    GetSettings: vi.fn().mockResolvedValue({}),
}));
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    refreshOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyAvailable: () => omarchy.available,
    getOmarchyCapabilities: () => ({overrideApps: [], themesDir: ''}),
}));

function colors(seed: number): string[] {
    return Array.from({length: 16}, (_, i) => {
        const hex = ((seed * 16 + i * 7) % 256).toString(16).padStart(2, '0');
        return `#${hex}${hex}${hex}`;
    });
}

const BLUEPRINTS = ['Dusk Ridge', 'Aether Night', 'Forest Mist'].map(
    (name, i) => ({
        name,
        filename: `${name}.json`,
        timestamp: 1000 - i,
        palette: {colors: colors(i + 1), mode: 'dark'},
        appOverrides: {},
    })
);
const SYSTEM = ['Dusk Harbor', 'Nord', 'Tokyo Night'].map((name, i) => ({
    name,
    colors: colors(i + 4),
    canApply: true,
}));
const BASE16 = [
    {id: 'dusk', name: 'Dusk', colors: colors(7)},
    {id: 'gruvbox-dark-hard', name: 'Gruvbox Dark Hard', colors: colors(8)},
    {id: 'nord', name: 'Nord', colors: colors(9)},
    {id: 'ocean', name: 'Ocean', colors: colors(10)},
];

async function settleAll() {
    for (let i = 0; i < 4; i++) await settle();
}

async function open(tab: ui.LibraryTab = 'blueprints') {
    ui.setScreen('library');
    ui.setLibraryTab(tab);
    const view = render(LibraryScreen, {});
    await settleAll();
    return view;
}

const names = (target: HTMLElement) =>
    [...target.querySelectorAll('[data-theme-card]')].map(el =>
        el.getAttribute('data-theme-card')
    );

function search(target: HTMLElement): HTMLInputElement {
    return target.querySelector('input[aria-label="Search themes"]')!;
}

async function type(target: HTMLElement, text: string) {
    const input = search(target);
    input.value = text;
    input.dispatchEvent(new Event('input', {bubbles: true}));
    await settleAll();
}

const tabs = (target: HTMLElement) => [
    ...target.querySelectorAll<HTMLElement>('[role="tab"]'),
];

beforeEach(() => {
    omarchy.available = false;
    setLibraryQuery('');
    vi.mocked(ListBlueprints)
        .mockReset()
        .mockResolvedValue(BLUEPRINTS as never);
    vi.mocked(LoadOmarchyThemes)
        .mockReset()
        .mockResolvedValue(SYSTEM as never);
    vi.mocked(ListBase16Presets)
        .mockReset()
        .mockResolvedValue(BASE16 as never);
});

// AC-L.3
test('Search themes filters My blueprints by name, with no regard to case', async () => {
    const {target} = await open();
    expect(names(target)).toHaveLength(3);

    await type(target, 'dusk');
    expect(names(target)).toEqual(['Dusk Ridge']);

    await type(target, 'DUSK');
    expect(names(target)).toEqual(['Dusk Ridge']);

    await type(target, '');
    expect(names(target)).toHaveLength(3);
});

test('a search with no match shows the text and Clear empties the field', async () => {
    const {target} = await open();
    await type(target, 'zzz');
    expect(names(target)).toEqual([]);
    expect(target.textContent).toContain('No themes match "zzz"');
    const clear = [...target.querySelectorAll('button')].find(
        b => b.textContent?.trim() === 'Clear'
    )!;
    clear.click();
    await settleAll();
    expect(search(target).value).toBe('');
    expect(names(target)).toHaveLength(3);
});

test('Search themes filters System themes and Base16 presets', async () => {
    omarchy.available = true;
    const {target} = await open('system');
    expect(names(target)).toEqual(['Dusk Harbor', 'Nord', 'Tokyo Night']);
    await type(target, 'nord');
    expect(names(target)).toEqual(['Nord']);
    await type(target, 'zzz');
    expect(target.textContent).toContain('No themes match "zzz"');

    tabs(target)[2].click();
    await settleAll();
    expect(target.textContent).toContain('No themes match "zzz"');
    await type(target, 'dusk');
    expect(names(target)).toEqual(['Dusk']);
    await type(target, '');
    expect(names(target)).toHaveLength(4);
});

// AC-L.2
test('the tabs have role tab, show their counts and mark the open one', async () => {
    omarchy.available = true;
    const {target} = await open();
    const list = tabs(target);
    expect(list.map(t => t.textContent?.trim())).toEqual([
        'My blueprints3',
        'System themes3',
        'Base16 presets4',
    ]);
    expect(list.map(t => t.getAttribute('aria-selected'))).toEqual([
        'true',
        'false',
        'false',
    ]);
    expect(target.querySelector('[role="tablist"]')).not.toBeNull();

    list[2].click();
    await settleAll();
    expect(tabs(target)[2].getAttribute('aria-selected')).toBe('true');
    expect(ui.getLibraryTab()).toBe('base16');
});

test('the count does not follow the search', async () => {
    const {target} = await open();
    await type(target, 'dusk');
    expect(tabs(target)[0].textContent?.trim()).toBe('My blueprints3');
});

test('System themes does not show without Omarchy', async () => {
    const {target} = await open();
    expect(tabs(target).map(t => t.textContent?.trim())).toEqual([
        'My blueprints3',
        'Base16 presets4',
    ]);
});

// AC-L.6
test('each tab shows its description', async () => {
    omarchy.available = true;
    const {target} = await open();
    expect(target.textContent).toContain(
        'Blueprints save the full theme: wallpaper, 16 colors, adjustments, per-app overrides and icon theme.'
    );
    tabs(target)[1].click();
    await settleAll();
    expect(target.textContent).toContain(
        'Themes installed by Omarchy. Apply one directly, or open it in the editor to remix.'
    );
    tabs(target)[2].click();
    await settleAll();
    expect(target.textContent).toContain(
        'Classic Base16 schemes. Import one into the editor as a starting point.'
    );
    expect(target.textContent).not.toContain('Sorted by last applied');
});
