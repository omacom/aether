import {beforeEach, expect, test, vi} from 'vitest';
import LibraryScreen from '../src/lib/components/screens/LibraryScreen.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {clearActive} from '../src/lib/stores/activeTheme.svelte';
import {setLibraryQuery} from '../src/lib/stores/library.svelte';
import {importThemeFile} from '../src/lib/actions/importActions';
import {
    ApplyTheme,
    ImportFileDialog,
    ListBase16Presets,
    ListBlueprints,
    SaveBlueprint,
} from '../bindings/aether/app';
import {render, settle} from './setup';

vi.mock('../bindings/aether/app', () => ({
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    SaveBlueprint: vi.fn(),
    ImportFileDialog: vi.fn(),
    ListBlueprints: vi.fn(),
    ListBase16Presets: vi.fn(),
    LoadOmarchyThemes: vi.fn().mockResolvedValue([]),
    BlueprintExists: vi.fn().mockResolvedValue(false),
    GetSettings: vi.fn().mockResolvedValue({}),
    SaveSettings: vi.fn().mockResolvedValue(undefined),
}));
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    refreshOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyCapabilities: () => ({overrideApps: [], themesDir: ''}),
}));

function colors(seed: number): string[] {
    return Array.from({length: 16}, (_, i) => {
        const hex = ((seed * 16 + i * 7) % 256).toString(16).padStart(2, '0');
        return `#${hex}${hex}${hex}`;
    });
}

const PRESETS = [
    {id: 'ember', name: 'Ember', colors: colors(3), lightMode: false},
    {
        id: 'gruvbox-dark-hard',
        name: 'Gruvbox Dark Hard',
        colors: colors(5),
        lightMode: false,
    },
    {id: 'zen', name: 'Zen', colors: colors(6), lightMode: false},
    {
        id: 'latte',
        name: 'Latte',
        colors: ['#eff1f5', ...colors(3).slice(1)],
        lightMode: true,
    },
    // The "variant:" line of a scheme wins over a dark background.
    {id: 'dusk', name: 'Dusk', colors: colors(2), lightMode: true},
];

async function settleAll() {
    for (let i = 0; i < 4; i++) await settle();
}

async function openBase16() {
    ui.setScreen('library');
    ui.setLibraryTab('base16');
    const view = render(LibraryScreen, {});
    await settleAll();
    return view;
}

function card(target: HTMLElement, name: string): HTMLElement {
    const found = target.querySelector<HTMLElement>(
        `[data-theme-card="${name}"]`
    );
    if (!found) throw new Error(`Missing card: ${name}`);
    return found;
}

function inCard(target: HTMLElement, name: string, label: string) {
    const found = [...card(target, name).querySelectorAll('button')].find(
        el => el.textContent?.trim() === label
    );
    if (!found) throw new Error(`Missing ${label} in ${name}`);
    return found as HTMLButtonElement;
}

beforeEach(async () => {
    await settle();
    theme.reset();
    theme.markApplied('');
    theme.setIsApplying(false);
    ui.setLiveApply(false);
    clearActive();
    setLibraryQuery('');
    localStorage.clear();
    while (ui.getToastQueueDepth() > 0) ui.dismissCurrentToast();
    vi.mocked(ListBlueprints)
        .mockReset()
        .mockResolvedValue([] as never);
    vi.mocked(ListBase16Presets)
        .mockReset()
        .mockResolvedValue(PRESETS as never);
    vi.mocked(SaveBlueprint).mockReset();
    vi.mocked(ImportFileDialog).mockReset();
    vi.mocked(ApplyTheme).mockReset().mockResolvedValue({
        success: true,
        isOmarchy: false,
        themePath: '/theme',
    });
});

// AC-L.21
test('each card shows the sample, the strip, an h2, the meta and 2 buttons', async () => {
    const {target} = await openBase16();
    const cards = target.querySelectorAll('[data-theme-card]');
    expect(cards).toHaveLength(PRESETS.length);
    const first = card(target, 'Ember');
    expect(first.querySelector('[data-terminal-art]')).not.toBeNull();
    expect(first.querySelectorAll('[data-color-strip] span')).toHaveLength(16);
    expect(first.querySelector('h2')?.textContent?.trim()).toBe('Ember');
    expect(first.textContent).toContain('Base16 · import to edit');
    expect(
        [...first.querySelectorAll('button')].map(b => b.textContent?.trim())
    ).toEqual(['Edit', 'Apply']);
    expect(
        target.querySelector('[role="tab"][aria-selected="true"]')?.textContent
    ).toContain(`${PRESETS.length}`);
});

// AC-L.22
test('Edit gives the editor state of the main file import and shows the Editor', async () => {
    // The file import path, with the result of the same scheme.
    const preset = PRESETS[1];
    vi.mocked(ImportFileDialog).mockResolvedValue({
        colors: preset.colors,
        extendedColors: {},
        nativeColors: {},
        name: preset.id,
        path: '/blueprints/x.json',
        wallpaperPath: '',
        wallpaperBlur: false,
        lightMode: false,
    } as never);
    theme.reset();
    await importThemeFile('base16');
    const fromFile = theme.getThemeSignature();
    const paletteFromFile = [...theme.getPalette()];

    theme.reset();
    const {target} = await openBase16();
    inCard(target, 'Gruvbox Dark Hard', 'Edit').click();
    await settleAll();

    expect([...theme.getPalette()]).toEqual(paletteFromFile);
    expect(theme.getThemeSignature()).toBe(fromFile);
    expect(ui.getScreen()).toBe('editor');
    expect(ImportFileDialog).toHaveBeenCalledTimes(1);
});

test('Edit and Apply write no blueprint file', async () => {
    const {target} = await openBase16();
    inCard(target, 'Ember', 'Edit').click();
    await settleAll();
    ui.setScreen('library');
    const second = render(LibraryScreen, {});
    await settleAll();
    inCard(second.target, 'Zen', 'Apply').click();
    await settleAll();
    expect(SaveBlueprint).not.toHaveBeenCalled();
    expect(ImportFileDialog).not.toHaveBeenCalled();
});

test('Edit keeps the wallpaper and turns blur and light mode off', async () => {
    theme.setWallpaperPath('/pics/a.png');
    theme.setWallpaperBlur(true, true);
    theme.setLightMode(true);
    const {target} = await openBase16();
    inCard(target, 'Ember', 'Edit').click();
    await settleAll();
    expect(theme.getWallpaperPath()).toBe('/pics/a.png');
    expect(theme.getWallpaperBlur()).toBe(false);
    expect(theme.getLightMode()).toBe(false);
});

test('the card takes the mode from the preset, not from the colors', async () => {
    const {target} = await openBase16();
    inCard(target, 'Dusk', 'Edit').click();
    await settleAll();
    expect(theme.getLightMode()).toBe(true);
});

test('a light preset turns light mode on for Edit and for Apply', async () => {
    const {target} = await openBase16();
    inCard(target, 'Latte', 'Edit').click();
    await settleAll();
    expect(theme.getLightMode()).toBe(true);

    theme.reset();
    const library = await openBase16();
    inCard(library.target, 'Latte', 'Apply').click();
    await settleAll();
    expect(vi.mocked(ApplyTheme).mock.calls[0][0].lightMode).toBe(true);
});

test('Apply loads the preset, applies it once and keeps the Library', async () => {
    const {target} = await openBase16();
    inCard(target, 'Zen', 'Apply').click();
    await settleAll();

    expect(ApplyTheme).toHaveBeenCalledTimes(1);
    expect(vi.mocked(ApplyTheme).mock.calls[0][0].palette).toEqual(
        PRESETS[2].colors
    );
    expect(ui.getScreen()).toBe('library');
    // AC-L.11: the same badge as a blueprint, on this card only.
    expect(inCard(target, 'Zen', 'Applied').disabled).toBe(true);
    const badged = [...target.querySelectorAll('[data-theme-card]')]
        .filter(el => el.querySelector('[data-active-badge]'))
        .map(el => el.getAttribute('data-theme-card'));
    expect(badged).toEqual(['Zen']);
    expect(inCard(target, 'Ember', 'Apply').disabled).toBe(false);
});

test('a failed Apply marks no card', async () => {
    vi.mocked(ApplyTheme).mockRejectedValue(new Error('boom'));
    const {target} = await openBase16();
    inCard(target, 'Zen', 'Apply').click();
    await settleAll();
    expect(target.querySelector('[data-active-badge]')).toBeNull();
    expect(inCard(target, 'Zen', 'Apply').disabled).toBe(false);
});
