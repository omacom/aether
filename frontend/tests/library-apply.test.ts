import {afterEach, beforeEach, expect, test, vi} from 'vitest';
import LibraryScreen from '../src/lib/components/screens/LibraryScreen.svelte';
import OmarchyThemes from '../src/lib/components/blueprints/OmarchyThemes.svelte';
import EditorTopBar from '../src/lib/components/layout/EditorTopBar.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {
    clearActive,
    forgetBlueprint,
    getActive,
} from '../src/lib/stores/activeTheme.svelte';
import {
    applyTheme,
    applyThemeLive,
    undoAction,
} from '../src/lib/actions/themeActions';
import {STORAGE_KEYS} from '../src/lib/constants/storage';
import {
    ApplyTheme,
    ListBlueprints,
    LoadOmarchyThemes,
    ApplyOmarchyThemeByName,
    DeleteBlueprint,
    ClearTheme,
} from '../bindings/aether/app';
import {button, render, settle} from './setup';

const NOW = new Date('2026-11-29T12:00:00Z').getTime();
const HOUR = 60 * 60 * 1000;
const DAY = 24 * HOUR;
const APPLY_FAILED = 'Couldn’t apply theme — see logs for details';

vi.mock('../bindings/aether/app', () => ({
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    ListBlueprints: vi.fn(),
    DeleteBlueprint: vi.fn(),
    LoadOmarchyThemes: vi.fn(),
    ApplyOmarchyThemeByName: vi.fn(),
    ClearTheme: vi.fn(),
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
        const v = (seed * 16 + i * 7) % 256;
        const hex = v.toString(16).padStart(2, '0');
        return `#${hex}${hex}${hex}`;
    });
}

function blueprint(name: string, seed: number, savedAgo: number) {
    return {
        name,
        filename: `${name}.json`,
        timestamp: NOW - savedAgo,
        palette: {colors: colors(seed), mode: 'dark'},
        appOverrides: {},
    };
}

const BLUEPRINTS = [
    blueprint('Dusk Ridge', 1, 0),
    blueprint('Forest Mist', 2, 1 * DAY),
    blueprint('Aether Night', 3, 2 * DAY),
    blueprint('Nord Snow', 4, 8 * DAY),
];

function card(target: HTMLElement, name: string): HTMLElement {
    const found = target.querySelector<HTMLElement>(
        `[data-theme-card="${name}"]`
    );
    if (!found) throw new Error(`Missing card: ${name}`);
    return found;
}

function inCard(target: HTMLElement, name: string, label: string) {
    const found = [...card(target, name).querySelectorAll('button')].find(
        el =>
            el.textContent?.trim() === label ||
            el.getAttribute('aria-label') === label
    );
    if (!found) throw new Error(`Missing ${label} in ${name}`);
    return found as HTMLButtonElement;
}

const order = (target: HTMLElement) =>
    [...target.querySelectorAll('[data-theme-card]')].map(el =>
        el.getAttribute('data-theme-card')
    );

const badges = (target: HTMLElement) =>
    [...target.querySelectorAll('[data-theme-card]')]
        .filter(el => el.querySelector('[data-active-badge]'))
        .map(el => el.getAttribute('data-theme-card'));

// A render waits for a few dynamic imports and list loads in a row.
async function settleAll() {
    for (let i = 0; i < 4; i++) await settle();
}

async function openLibrary() {
    ui.setScreen('library');
    const view = render(LibraryScreen, {});
    await settleAll();
    return view;
}

async function applyFromCard(target: HTMLElement, name: string) {
    inCard(target, name, 'Apply').click();
    await settleAll();
}

beforeEach(async () => {
    await settle();
    theme.reset();
    theme.markApplied('');
    theme.setIsApplying(false);
    ui.setLiveApply(false);
    clearActive();
    // The stores are module state. Clear the records of the fixtures, then the key.
    for (const bp of BLUEPRINTS) forgetBlueprint(bp.name);
    localStorage.clear();
    while (ui.getToastQueueDepth() > 0) ui.dismissCurrentToast();
    vi.useFakeTimers({toFake: ['Date']});
    vi.setSystemTime(NOW);
    vi.mocked(ListBlueprints)
        .mockReset()
        .mockResolvedValue(BLUEPRINTS as never);
    vi.mocked(ApplyTheme).mockReset().mockResolvedValue({
        success: true,
        isOmarchy: false,
        themePath: '/theme',
    });
    vi.mocked(LoadOmarchyThemes).mockReset().mockResolvedValue([]);
    vi.mocked(ApplyOmarchyThemeByName).mockReset().mockResolvedValue();
    vi.mocked(ClearTheme).mockReset().mockResolvedValue();
    vi.mocked(DeleteBlueprint).mockReset().mockResolvedValue();
});

afterEach(() => {
    vi.useRealTimers();
});

// AC-L.14
test('Apply loads the blueprint, applies it once and keeps the Library', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');

    expect(ApplyTheme).toHaveBeenCalledTimes(1);
    expect(vi.mocked(ApplyTheme).mock.calls[0][0].palette).toEqual(colors(1));
    expect(ui.getScreen()).toBe('library');
    expect(inCard(target, 'Dusk Ridge', 'Applied').disabled).toBe(true);
    expect(badges(target)).toEqual(['Dusk Ridge']);
    expect(inCard(target, 'Forest Mist', 'Apply').disabled).toBe(false);
    const afterApply = theme.getThemeSignature();

    theme.reset();
    inCard(target, 'Dusk Ridge', 'Edit').click();
    await settle();
    expect(theme.getThemeSignature()).toBe(afterApply);
    expect(ui.getScreen()).toBe('editor');
});

// AC-L.15
test('Ctrl+Z after Apply restores the state before the click', async () => {
    const {target} = await openLibrary();
    theme.setPalette(colors(9), true);
    const before = theme.getHistorySnapshot();

    await applyFromCard(target, 'Dusk Ridge');
    expect(theme.getHistorySnapshot()).not.toEqual(before);
    undoAction();
    expect(theme.getHistorySnapshot()).toEqual(before);
});

// AC-L.16
test('a failed Apply shows the Apply only toast and marks no card', async () => {
    vi.mocked(ApplyTheme).mockRejectedValue(new Error('boom'));
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');

    expect(ui.getToastMessage()).toBe(APPLY_FAILED);
    expect(inCard(target, 'Dusk Ridge', 'Apply').disabled).toBe(false);
    expect(badges(target)).toEqual([]);
    expect(localStorage.getItem(STORAGE_KEYS.blueprintApplies)).toBeNull();
});

test('an apply that reports no success does not mark the card', async () => {
    vi.mocked(ApplyTheme).mockResolvedValue({
        success: false,
        isOmarchy: false,
        themePath: '/theme',
    });
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');
    expect(badges(target)).toEqual([]);
});

// AC-L.17
test('a changed palette color clears the mark on the next apply', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');
    expect(badges(target)).toEqual(['Dusk Ridge']);

    theme.setColor(1, '#abcdef');
    await applyTheme();
    await settle();
    expect(badges(target)).toEqual([]);
    expect(inCard(target, 'Dusk Ridge', 'Apply').disabled).toBe(false);
});

// AC-L.17
test('Edit and Apply theme with no change mark the blueprint', async () => {
    const {target} = await openLibrary();
    inCard(target, 'Forest Mist', 'Edit').click();
    await settle();
    await applyTheme();
    ui.setScreen('library');
    await settle();
    expect(badges(target)).toEqual(['Forest Mist']);
});

// AC-L.17
test('a live apply clears the mark and writes no record', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');
    expect(getActive()).not.toBeNull();

    ui.setLiveApply(true);
    expect(await applyThemeLive()).toBe('applied');
    await settle();
    expect(badges(target)).toEqual([]);
    const records = JSON.parse(
        localStorage.getItem(STORAGE_KEYS.blueprintApplies) ?? '{}'
    );
    expect(Object.keys(records)).toEqual(['Dusk Ridge']);
});

// AC-L.17
test('a system theme Apply clears the mark', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');
    expect(badges(target)).toEqual(['Dusk Ridge']);

    vi.mocked(LoadOmarchyThemes).mockResolvedValue([
        {name: 'Tokyo Night', colors: colors(5), canApply: true},
    ] as never);
    const system = render(OmarchyThemes, {});
    await settle();
    inCard(system.target, 'Tokyo Night', 'Apply').click();
    await settle();

    expect(ApplyOmarchyThemeByName).toHaveBeenCalledWith('Tokyo Night');
    expect(badges(target)).toEqual([]);
});

// AC-L.17
test('Revert system theme clears the mark', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Dusk Ridge');
    expect(badges(target)).toEqual(['Dusk Ridge']);

    const bar = render(EditorTopBar, {});
    button(bar.target, 'More actions').click();
    await settle();
    [...bar.target.querySelectorAll<HTMLElement>('[role="menuitem"]')]
        .find(el => el.textContent?.includes('Revert system theme'))!
        .click();
    await settle();
    button(document.body, 'Revert').click();
    await settle();

    expect(ClearTheme).toHaveBeenCalledTimes(1);
    expect(badges(target)).toEqual([]);
});

// AC-L.19
test('blueprints sort by the last apply, then by the save time', async () => {
    const {target} = await openLibrary();
    expect(order(target)).toEqual([
        'Dusk Ridge',
        'Forest Mist',
        'Aether Night',
        'Nord Snow',
    ]);

    // Aether Night was active 2 days ago, Forest Mist 1 hour ago.
    vi.setSystemTime(NOW - 2 * DAY);
    await applyFromCard(target, 'Aether Night');
    vi.setSystemTime(NOW - HOUR);
    await applyFromCard(target, 'Forest Mist');
    vi.setSystemTime(NOW);
    expect(order(target)).toEqual([
        'Forest Mist',
        'Aether Night',
        'Dusk Ridge',
        'Nord Snow',
    ]);

    await applyFromCard(target, 'Nord Snow');
    expect(order(target)).toEqual([
        'Nord Snow',
        'Forest Mist',
        'Aether Night',
        'Dusk Ridge',
    ]);
    expect(
        JSON.parse(localStorage.getItem(STORAGE_KEYS.blueprintApplies)!)
    ).toEqual({
        'Aether Night': {appliedAt: NOW - 2 * DAY},
        'Forest Mist': {appliedAt: NOW - HOUR},
        'Nord Snow': {appliedAt: NOW},
    });
});

// AC-L.18, AC-L.19
test('after a restart the order stays and an old app count is dropped and no card is active', async () => {
    localStorage.setItem(
        STORAGE_KEYS.blueprintApplies,
        JSON.stringify({
            'Aether Night': {appliedAt: NOW - 2 * DAY, appCount: 12},
            'Forest Mist': {appliedAt: NOW - HOUR, appCount: 18},
        })
    );
    vi.resetModules();
    const fresh = await import('../src/lib/stores/activeTheme.svelte');
    expect(fresh.getActive()).toBeNull();
    expect(fresh.getApplyRecord('Forest Mist')).toEqual({
        appliedAt: NOW - HOUR,
    });
    expect(fresh.sortBlueprints(BLUEPRINTS).map(b => b.name)).toEqual([
        'Forest Mist',
        'Aether Night',
        'Dusk Ridge',
        'Nord Snow',
    ]);
});

test('a missing or broken records key gives an empty list', async () => {
    for (const raw of [null, '{broken', '[]', '{"A":{"appliedAt":"x"}}']) {
        localStorage.clear();
        if (raw !== null) {
            localStorage.setItem(STORAGE_KEYS.blueprintApplies, raw);
        }
        vi.resetModules();
        const fresh = await import('../src/lib/stores/activeTheme.svelte');
        expect(fresh.getApplyRecord('A')).toBeUndefined();
        expect(fresh.sortBlueprints(BLUEPRINTS)[0].name).toBe('Dusk Ridge');
    }
});

test('a delete asks first and then removes the card and its record', async () => {
    const {target} = await openLibrary();
    await applyFromCard(target, 'Aether Night');
    expect(
        JSON.parse(localStorage.getItem(STORAGE_KEYS.blueprintApplies)!)
    ).toHaveProperty('Aether Night');

    inCard(target, 'Aether Night', 'Delete Aether Night').click();
    await settle();
    expect(target.textContent).toContain('Delete "Aether Night"?');
    expect(document.activeElement?.textContent?.trim()).toBe('Cancel');
    expect(DeleteBlueprint).not.toHaveBeenCalled();

    button(card(target, 'Aether Night'), 'Delete').click();
    await settle();
    expect(DeleteBlueprint).toHaveBeenCalledWith('Aether Night.json');
    expect(order(target)).not.toContain('Aether Night');
    expect(
        JSON.parse(localStorage.getItem(STORAGE_KEYS.blueprintApplies)!)
    ).not.toHaveProperty('Aether Night');
    expect(badges(target)).toEqual([]);
});

test('2 blueprints with the same name stay 2 separate cards', async () => {
    const twins = [1, 2].map(seed => ({
        ...blueprint('Twin', seed, seed * DAY),
        filename: `twin-${seed}.json`,
    }));
    vi.mocked(ListBlueprints).mockResolvedValue(twins as never);
    const {target} = await openLibrary();
    const cards = () => [
        ...target.querySelectorAll<HTMLElement>('[data-theme-card="Twin"]'),
    ];
    const within = (el: HTMLElement, label: string) =>
        [...el.querySelectorAll('button')].find(
            b =>
                (b.getAttribute('aria-label') ?? b.textContent?.trim()) ===
                label
        )!;

    within(cards()[1], 'Apply').click();
    await settle();
    expect(vi.mocked(ApplyTheme).mock.calls[0][0].palette).toEqual(colors(2));
    // Only the applied card has the mark, so the other one stays usable.
    expect(badges(target)).toEqual(['Twin']);
    expect(within(cards()[1], 'Applied').disabled).toBe(true);
    expect(within(cards()[0], 'Apply').disabled).toBe(false);

    within(cards()[0], 'Delete Twin').click();
    await settle();
    within(cards()[0], 'Delete').click();
    await settle();
    expect(DeleteBlueprint).toHaveBeenCalledWith('twin-1.json');
    expect(cards()).toHaveLength(1);
    expect(within(cards()[0], 'Applied')).toBeDefined();
});

test('Cancel in the delete confirmation keeps the card', async () => {
    const {target} = await openLibrary();
    inCard(target, 'Nord Snow', 'Delete Nord Snow').click();
    await settle();
    button(card(target, 'Nord Snow'), 'Cancel').click();
    await settle();
    expect(DeleteBlueprint).not.toHaveBeenCalled();
    expect(order(target)).toContain('Nord Snow');
    expect(target.textContent).not.toContain('Delete "Nord Snow"?');
});

test('a failed list shows the empty state with Save current theme and Import', async () => {
    vi.mocked(ListBlueprints).mockRejectedValue(new Error('no'));
    const {target} = await openLibrary();
    expect(target.textContent).toContain('No blueprints yet');
    expect(
        [...target.querySelectorAll('button')].map(b => b.textContent?.trim())
    ).toEqual(expect.arrayContaining(['Save current theme', 'Import']));
});

test('the top bar has Import with 3 types and Save current theme', async () => {
    const {target} = await openLibrary();
    button(target, 'Import').click();
    await settle();
    expect(
        [...target.querySelectorAll('[role="menuitem"]')].map(el =>
            el.textContent?.replace(/\s+/g, ' ').trim()
        )
    ).toEqual(['Base16 .yaml', 'Colors .toml', 'Blueprint .json']);
    button(target, 'Save current theme').click();
    await settle();
    expect(document.body.textContent).toContain('Save blueprint');
    expect(target.textContent).toContain('Sorted by last applied');
});
