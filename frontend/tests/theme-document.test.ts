import {afterEach, beforeEach, expect, test, vi} from 'vitest';
import type {
    OutputPlan,
    ThemeDocument,
    ThemeSource,
} from '../src/lib/types/themeToml';

const app = vi.hoisted(() => ({
    GetOmarchyCapabilities: vi.fn(),
    LoadThemeForEditing: vi.fn(),
    PlanThemeOutput: vi.fn(),
    AddPalette: vi.fn(),
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    AdjustPaletteColors: vi.fn(),
    ExportTheme: vi.fn(),
}));
vi.mock('../bindings/aether/app', () => app);
// The real runtime starts a timer that can fire after jsdom is gone.
vi.mock('@wailsio/runtime', () => ({Events: {On: () => () => {}}}));

import * as theme from '../src/lib/stores/theme.svelte';
import * as document_ from '../src/lib/stores/themeDocument.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {getCanUndo} from '../src/lib/stores/history.svelte';
import {
    answerWriteQuestion,
    getWriteQuestion,
} from '../src/lib/stores/writeGate.svelte';
import {refreshOmarchyCapabilities} from '../src/lib/stores/omarchy.svelte';
import * as actions from '../src/lib/actions/themeActions';
import {setNeovimConfig} from '../src/lib/stores/settings.svelte';
import {addOtherPalette} from '../src/lib/actions/paletteActions.svelte';
import {
    applyImportResult,
    editBase16Preset,
    loadSystemThemeIntoEditor,
} from '../src/lib/actions/importActions';
import {
    applyBlueprintFromLibrary,
    loadBlueprintIntoEditor,
} from '../src/lib/actions/blueprintActions';

const DARK = Array<string>(16).fill('#101010');
const LIGHT = Array<string>(16).fill('#f0f0f0');
const source: ThemeSource = {
    toml: '[colors]',
    dirs: ['/themes/two'],
    trusted: true,
    files: [],
    leftOut: [],
    neovimChanged: false,
};

function twoPaletteDocument(): ThemeDocument {
    const palette = (colors: string[], own: string) => ({
        palette: colors,
        // Go sends null for an empty map.
        extendedColors: null as unknown as Record<string, string>,
        nativeColors: {},
        wallpapers: [
            {path: own, shared: false},
            {path: '/w/shared.png', shared: true},
        ],
    });
    return {
        source,
        modes: ['dark', 'light'],
        shownMode: 'dark',
        palettes: {
            dark: palette(DARK, '/w/dark.png'),
            light: palette(LIGHT, '/w/light.png'),
        },
        look: {
            both: {'hyprland.gaps_in': {value: 4, state: 'ok'}},
            light: {},
            dark: {'hyprland.rounding': {value: 8, state: 'ok'}},
        },
        terminalBlur: {},
        keptSections: ['bar'],
        missing: [],
        hasFrame: false,
    };
}

function plan(patch: Partial<OutputPlan> = {}): OutputPlan {
    return {
        format: 'theme.toml',
        reason: '',
        ignoredPicks: [],
        lookOnly: false,
        lookLeftOut: [],
        leftOut: [],
        missing: [],
        needsNewer: false,
        updatesFolder: 'new',
        ...patch,
    };
}

async function capabilities(themeToml: boolean): Promise<void> {
    app.GetOmarchyCapabilities.mockResolvedValue({
        available: true,
        overrideApps: ['kitty', 'btop'],
        themeToml,
    });
    await refreshOmarchyCapabilities();
}

const load = () =>
    loadSystemThemeIntoEditor({
        name: 'two',
        hasThemeToml: true,
        canApply: true,
    } as never);

const settle = () => new Promise(done => setTimeout(done, 0));

beforeEach(async () => {
    vi.resetAllMocks();
    localStorage.clear();
    theme.reset();
    ui.setLiveApply(false);
    ui.setApplySaveDialogOpen(false);
    await capabilities(true);
    app.LoadThemeForEditing.mockImplementation(async () =>
        twoPaletteDocument()
    );
    app.PlanThemeOutput.mockResolvedValue(plan());
    app.ApplyTheme.mockResolvedValue({success: true});
    app.SaveAndApplyTheme.mockResolvedValue({success: true});
});
afterEach(() => answerWriteQuestion('cancel'));

test('switching palettes keeps both sets of edits and is no edit itself', async () => {
    await load();
    const loaded = theme.getThemeSignature();
    expect(document_.switchPalette('light')).toBe(true);
    expect(theme.getPalette()).toEqual(LIGHT);
    expect(theme.getWallpaperPath()).toBe('/w/light.png');
    expect(theme.getThemeSignature()).toBe(loaded);
    expect(document_.isOtherPaletteEdited()).toBe(false);
    expect(document_.getWallpaperScope('/w/shared.png')).toBe('both');
    expect(document_.getWallpaperScope('/w/light.png')).toBe('light');

    theme.setColor(1, '#ff0000');
    theme.setLockedColor(2, true);
    theme.changePaletteMode(false);
    // The dark palette is its own, not a swap of the light one.
    expect(theme.getPalette()).toEqual(DARK);
    expect(theme.getLockedColors()[2]).toBeFalsy();
    expect(document_.isOtherPaletteEdited()).toBe(true);
    // Neither a preset nor a light background turns Dark into Light.
    theme.loadPreset(LIGHT);
    expect(theme.getLightMode()).toBe(false);

    const {otherMode, source: sent, look} = theme.getThemeSnapshot();
    expect(otherMode).toMatchObject({
        lightMode: true,
        edited: true,
        lockedColors: [2],
    });
    expect(otherMode!.palette[1]).toBe('#ff0000');
    expect(sent).toMatchObject({dirs: ['/themes/two']});
    expect(look!.both).toHaveProperty(['hyprland.gaps_in']);
});

test('a change follows the value in force and never adds a per-mode one', async () => {
    await load();
    expect(document_.getSettingState('hyprland.rounding')).toMatchObject({
        scope: 'dark',
        affects: ['dark'],
        other: {mode: 'light', value: undefined},
    });
    expect(document_.getSettingState('hyprland.gaps_in').affects).toEqual([
        'light',
        'dark',
    ]);

    document_.setSetting('hyprland.rounding', 12);
    document_.setSetting('hyprland.blur.size', 3);
    let {look} = theme.getThemeSnapshot();
    expect(look!.dark['hyprland.rounding']!.value).toBe(12);
    expect(look!.both['hyprland.blur.size']!.value).toBe(3);
    expect(look!.light).toEqual({});

    document_.clearSetting('hyprland.rounding');
    look = theme.getThemeSnapshot().look;
    expect(look!.dark).toEqual({});
    expect(document_.resolvedLook()['hyprland.rounding']).toBeUndefined();
});

test('a drag is one undo step, restored in the palette where it was made', async () => {
    await load();
    document_.beginSettingGesture();
    for (const value of [5, 6, 7])
        document_.setSetting('hyprland.gaps_in', value);
    document_.endSettingGesture();
    document_.switchPalette('light');
    theme.setColor(1, '#ff0000');
    document_.switchPalette('dark');

    actions.undoAction();
    expect(theme.getLightMode()).toBe(true);
    expect(theme.getPalette()[1]).toBe(LIGHT[1]);
    actions.undoAction();
    expect(theme.getLightMode()).toBe(false);
    expect(document_.resolvedLook()['hyprland.gaps_in']!.value).toBe(4);
    actions.redoAction();
    expect(document_.resolvedLook()['hyprland.gaps_in']!.value).toBe(7);
    actions.redoAction();
    expect(theme.getLightMode()).toBe(true);
    expect(theme.getPalette()[1]).toBe('#ff0000');
});

test('adding a palette is one undo step that removes it again', async () => {
    theme.setPalette(DARK);
    theme.setWallpaperPath('/w/a.png');
    theme.setAdditionalImages(['/w/b.png']);
    app.AddPalette.mockResolvedValue({
        lightMode: true,
        palette: LIGHT,
        basePalette: null,
        wallpaperPath: '/w/a.png',
        additionalImages: ['/w/b.png'],
    });
    expect(await addOtherPalette()).toBe(true);
    expect(theme.getPalette()).toEqual(LIGHT);
    expect(document_.isOtherPaletteEdited()).toBe(false);
    theme.removeAdditionalImage('/w/b.png');

    actions.undoAction();
    expect(document_.hasTwoPalettes()).toBe(false);
    expect(theme.getPalette()).toEqual(DARK);
    expect(theme.getAdditionalImages()).toEqual(['/w/b.png']);
    expect(theme.getThemeSnapshot()).not.toHaveProperty('otherMode');
    actions.redoAction();
    expect(document_.hasTwoPalettes()).toBe(true);
});

test.each([
    ['reset', () => theme.reset()],
    ['a Base16 preset', () => editBase16Preset({colors: DARK} as never)],
    [
        'an older blueprint',
        () =>
            loadBlueprintIntoEditor({
                name: 'b',
                palette: {colors: DARK},
                timestamp: 0,
            }),
    ],
])('%s leaves nothing of the earlier theme', async (_, open) => {
    await load();
    open();
    const snapshot = theme.getThemeSnapshot();
    expect(snapshot).not.toHaveProperty('source');
    expect(snapshot).not.toHaveProperty('otherMode');
    expect(snapshot).not.toHaveProperty('look');
});

test('undo after another load brings back the whole earlier theme', async () => {
    await load();
    loadBlueprintIntoEditor({
        name: 'b',
        palette: {colors: LIGHT, lightMode: true},
        timestamp: 0,
    });
    expect(getCanUndo()).toBe(true);
    while (getCanUndo() && !document_.hasTwoPalettes()) actions.undoAction();
    expect(theme.getPalette()).toEqual(DARK);
    expect(theme.getAdditionalImages()).toEqual(['/w/shared.png']);
    expect(theme.getThemeSnapshot().source).toBeDefined();
});

test('a color import changes the shown palette only', async () => {
    await load();
    applyImportResult({colors: LIGHT, lightMode: true});
    expect(theme.getPalette()).toEqual(LIGHT);
    expect(theme.getLightMode()).toBe(false);
    expect(theme.getThemeSnapshot()).toHaveProperty('look');
    expect(theme.getThemeSnapshot()).toHaveProperty('otherMode');
});

test.each([
    [
        'an extraction',
        () => theme.setPaletteFromExtraction('/w/new.png', LIGHT),
    ],
    ['a preset', () => theme.loadPreset(LIGHT)],
    [
        'an adjustment',
        () => theme.setAdjustments({...theme.getAdjustments(), contrast: 10}),
    ],
])('%s changes no window setting', async (_, change) => {
    await load();
    const look = JSON.stringify(theme.getThemeSnapshot().look);
    change();
    expect(JSON.stringify(theme.getThemeSnapshot().look)).toBe(look);
});

test('a reset leaves no window setting behind', async () => {
    await load();
    theme.reset();
    expect(document_.resolvedLook()).toEqual({});
    expect(theme.getThemeSnapshot()).not.toHaveProperty('look');
});

test('a blueprint brings both palettes and its settings', () => {
    loadBlueprintIntoEditor({
        name: 'b',
        palette: {colors: LIGHT, lightMode: true},
        otherMode: {
            lightMode: false,
            palette: DARK,
            adjustments: {contrast: 5},
            lockedColors: [3],
        } as never,
        look: {both: {}, light: {}, dark: {}},
        timestamp: 0,
    });
    document_.switchPalette('dark');
    expect(theme.getPalette()).toEqual(DARK);
    expect(theme.getAdjustments().contrast).toBe(5);
    expect(theme.getLockedColors()[3]).toBe(true);
});

test('a light/dark toggle from the CLI switches palettes without a swap', async () => {
    await load();
    const echo = theme.getThemeSnapshot();
    theme.applyBackendState({
        origin: '',
        palette: echo.palette,
        wallpaper: echo.wallpaperPath,
        lightMode: true,
    });
    expect(theme.getPalette()).toEqual(LIGHT);
    document_.switchPalette('dark');
    expect(theme.getPalette()).toEqual(DARK);
});

test('a write with nothing to ask makes no plan call', async () => {
    theme.setPalette(DARK);
    await actions.applyTheme();
    expect(app.PlanThemeOutput).not.toHaveBeenCalled();
    expect(app.ApplyTheme.mock.calls[0][0]).not.toHaveProperty('source');
    expect(app.ApplyTheme.mock.calls[0][0]).not.toHaveProperty('look');
});

test('ignored app picks are asked before anything is written', async () => {
    await load();
    theme.setAppOverride('kitty', 'background', '#000000');
    app.PlanThemeOutput.mockResolvedValue(plan({ignoredPicks: ['kitty']}));

    let done = actions.applyTheme();
    await settle();
    expect(app.ApplyTheme).not.toHaveBeenCalled();
    expect(getWriteQuestion()).toMatchObject({
        asks: ['ignored-picks'],
        canClearSettings: false,
    });
    answerWriteQuestion('cancel');
    await done;
    expect(app.ApplyTheme).not.toHaveBeenCalled();

    done = actions.applyTheme();
    await settle();
    answerWriteQuestion('continue');
    await done;
    expect(app.ApplyTheme).toHaveBeenCalledTimes(1);
});

test('clearing the window settings writes without them, in one undo step', async () => {
    await load();
    theme.setAppOverride('kitty', 'background', '#000000');
    app.PlanThemeOutput.mockResolvedValueOnce(
        plan({ignoredPicks: ['kitty'], lookOnly: true})
    );
    const done = actions.applyTheme();
    await settle();
    answerWriteQuestion('clear-settings');
    await done;
    expect(app.ApplyTheme.mock.calls[0][0].look).toEqual({
        both: {},
        light: {},
        dark: {},
    });
    actions.undoAction();
    expect(document_.resolvedLook()['hyprland.gaps_in']!.value).toBe(4);
});

test('live apply asks once, then only when the ignored picks change', async () => {
    await load();
    theme.setAppOverride('kitty', 'background', '#000000');
    app.PlanThemeOutput.mockResolvedValue(plan({ignoredPicks: ['kitty']}));
    ui.setLiveApply(true);

    let done = actions.applyThemeLive();
    await settle();
    answerWriteQuestion('continue');
    expect(await done).toBe('applied');

    theme.setColor(1, '#ff0000');
    expect(await actions.applyThemeLive()).toBe('applied');

    app.PlanThemeOutput.mockResolvedValue(
        plan({ignoredPicks: ['btop', 'kitty']})
    );
    done = actions.applyThemeLive();
    await settle();
    expect(getWriteQuestion()).not.toBeNull();
    answerWriteQuestion('cancel');
    expect(await done).toBe('canceled');
    expect(ui.getLiveApply()).toBe(false);
    expect(app.ApplyTheme).toHaveBeenCalledTimes(2);
});

test('the returned source replaces the held one and clears the edit marks', async () => {
    await load();
    document_.switchPalette('light');
    theme.setColor(1, '#ff0000');
    document_.switchPalette('dark');
    app.SaveAndApplyTheme.mockResolvedValue({
        success: true,
        source: {...source, toml: 'saved'},
    });
    await actions.saveAndApplyTheme('mine');
    expect(theme.getThemeSnapshot().source!.toml).toBe('saved');
    expect(document_.isOtherPaletteEdited()).toBe(false);
});

test('a quick update that would replace settings opens the dialog first', async () => {
    await load();
    localStorage.clear();
    const folders = await import('../src/lib/stores/themeFolders.svelte');
    folders.setSavedThemeFolder('/w/dark.png', 'mine');
    app.PlanThemeOutput.mockResolvedValue(
        plan({updatesFolder: 'replaces-settings'})
    );
    actions.requestThemeApply();
    await settle();
    expect(app.SaveAndApplyTheme).not.toHaveBeenCalled();
    expect(ui.getApplySaveUpdateTarget()?.name).toBe('mine');
});

test('without theme.toml support, settings are read only and named before a write', async () => {
    await capabilities(false);
    await load();
    expect(document_.getLookAvailability()).toBe('readonly');
    expect(document_.canAddPalette()).toBe(false);
    document_.setSetting('hyprland.gaps_in', 9);
    expect(document_.resolvedLook()['hyprland.gaps_in']!.value).toBe(4);
    app.PlanThemeOutput.mockResolvedValue(
        plan({format: 'colors.toml', lookLeftOut: ['hyprland.gaps_in']})
    );
    const done = actions.applyTheme();
    await settle();
    expect(getWriteQuestion()!.asks).toEqual(['settings-left-out']);
    answerWriteQuestion('cancel');
    await done;
    expect(app.ApplyTheme).not.toHaveBeenCalled();
});

test('a remote extraction of the other mode goes to the other palette', async () => {
    await load();
    const colors = Array<string>(16).fill('#abcdef');
    theme.applyBackendState({
        origin: 'extract',
        palette: colors,
        wallpaper: '/w/new.png',
        lightMode: true,
    });
    expect(theme.getPalette()).toEqual(colors);
    expect(theme.getLightMode()).toBe(true);
    document_.switchPalette('dark');
    expect(theme.getPalette()).toEqual(DARK);
    expect(theme.getWallpaperPath()).toBe('/w/dark.png');
});

const REFUSED =
    'Omarchy couldn’t read the new theme.toml, so Aether left it out and wrote colors.toml.';

// The queued toasts, taken off the queue.
function toasts(): string[] {
    const seen: string[] = [];
    while (ui.getToastVisible()) {
        seen.push(ui.getToastMessage());
        ui.dismissCurrentToast();
    }
    return seen;
}

test.each([
    ['apply', () => actions.applyTheme()],
    ['save new', () => actions.saveAndApplyTheme('mine')],
    ['update', () => actions.saveAndApplyTheme('mine', true)],
    [
        'Library Apply',
        () =>
            applyBlueprintFromLibrary({
                name: 'b',
                palette: {colors: DARK},
                timestamp: 0,
            }),
    ],
])('%s says that theme.toml was left out', async (_, write) => {
    const refused = {success: true, reason: 'check-failed'};
    app.ApplyTheme.mockResolvedValue(refused);
    app.SaveAndApplyTheme.mockResolvedValue(refused);
    theme.setPalette(DARK);
    toasts();
    await write();
    const seen = toasts();
    expect(seen).toHaveLength(2);
    expect(seen[1]).toBe(REFUSED);
});

test('live apply says it one time until it is turned on again', async () => {
    app.ApplyTheme.mockResolvedValue({success: true, reason: 'check-failed'});
    theme.setPalette(DARK);
    ui.setLiveApply(true);
    toasts();
    const refusals = async () => {
        await actions.applyThemeLive();
        return toasts().filter(message => message === REFUSED).length;
    };
    expect(await refusals()).toBe(1);
    theme.setColor(1, '#ff0000');
    expect(await refusals()).toBe(0);
    ui.setLiveApply(false);
    ui.setLiveApply(true);
    expect(await refusals()).toBe(1);
});

test('an export hands on why theme.toml was left out', async () => {
    app.ExportTheme.mockResolvedValue({
        themePath: '/tmp/omarchy-dusk-theme',
        reason: 'check-failed',
    });
    expect(await actions.exportTheme('dusk', false)).toEqual({
        path: '/tmp/omarchy-dusk-theme',
        reason: 'check-failed',
    });
});

test('a new colorscheme on an open theme is marked for the write', async () => {
    await load();
    expect(theme.getThemeSnapshot().source!.neovimChanged).toBe(false);
    setNeovimConfig('return {}');
    expect(theme.getThemeSnapshot().source!.neovimChanged).toBe(true);
    setNeovimConfig('');
});
