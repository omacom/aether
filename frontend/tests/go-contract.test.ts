// The stores and actions against what Go really sends (go-bindings.json, which
// app_bindings_fixture_test.go writes), and the requests Go decodes
// (frontend-requests.json, which this file keeps).
import {readFileSync} from 'node:fs';
import {beforeEach, expect, test, vi} from 'vitest';
import {settle} from './setup';
import fixtures from './fixtures/go-bindings.json';

const app = vi.hoisted(() => ({
    GetOmarchyCapabilities: vi.fn(),
    PlanThemeOutput: vi.fn(),
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    AddPalette: vi.fn(),
    ExportTheme: vi.fn(),
    GetSettings: vi.fn().mockResolvedValue({}),
    SaveSettings: vi.fn().mockResolvedValue(undefined),
}));
vi.mock('../bindings/aether/app', () => app);

import * as theme from '../src/lib/stores/theme.svelte';
import {setLiveApply} from '../src/lib/stores/ui.svelte';
import {getThemeNotes} from '../src/lib/stores/themeDocument.svelte';
import {getDocumentData} from '../src/lib/stores/themeDocumentState.svelte';
import {
    normalizePlan,
    planThemeOutput,
    readThemeFiles,
    readThemeFileError,
} from '../src/lib/actions/themeBackend';
import * as actions from '../src/lib/actions/themeActions';
import {
    applyBlueprintFromLibrary,
    captureBlueprintRequest,
    loadBlueprintIntoEditor,
    type Blueprint,
} from '../src/lib/actions/blueprintActions';
import {
    answerWriteQuestion,
    getWriteQuestion,
} from '../src/lib/stores/writeGate.svelte';

// A copy each time, as a binding gives one.
const go = <K extends keyof typeof fixtures>(key: K) =>
    structuredClone(fixtures[key]);
const blueprint = (name: 'Plain' | 'Themed') =>
    go('blueprints')[name] as unknown as Blueprint;

beforeEach(() => {
    for (const mock of Object.values(app)) mock.mockReset();
    app.GetSettings.mockResolvedValue({});
    app.PlanThemeOutput.mockResolvedValue(go('plan'));
    app.ApplyTheme.mockResolvedValue({success: true});
    setLiveApply(false);
    theme.reset();
    theme.setIsApplying(false);
});

test('a listed theme.toml blueprint loads with its theme and notes', () => {
    loadBlueprintIntoEditor(blueprint('Themed'), {toast: false});
    const data = getDocumentData();
    expect(data.source?.toml).toContain('[neovim]');
    expect(data.source?.trusted).toBe(true);
    expect(data.parked?.palette).toHaveLength(16);
    expect(data.parked?.adjustments).toMatchObject({contrast: 3});
    expect(data.look).not.toBeNull();
    expect(data.terminalBlur).toEqual({dark: false, light: false});
    expect(getThemeNotes()).toMatchObject({
        keptSections: ['neovim', 'windows'],
        lookLeftOut: ['hyprland.gaps_in'],
        sourceDamaged: false,
        missing: [],
    });
    // Both palettes are as they were saved.
    expect(Object.keys(data.baselines)).toHaveLength(2);
});

test('gone pictures leave the editor and are named', () => {
    loadBlueprintIntoEditor(blueprint('Plain'), {toast: false});
    expect(theme.getWallpaperPath()).toBe('');
    expect(getThemeNotes().missing).toEqual(['/home/u/gone.png']);
});

test('Library Apply asks about gone pictures before it changes anything', async () => {
    theme.setWallpaperPath('/w/open.png');
    app.PlanThemeOutput.mockResolvedValue({
        ...go('plan'),
        ignoredPicks: [],
        missing: ['/home/u/gone.png'],
    });
    const cancelled = applyBlueprintFromLibrary(blueprint('Plain'));
    await vi.waitFor(() => expect(getWriteQuestion()).not.toBeNull());
    answerWriteQuestion('cancel');
    await cancelled;
    expect(theme.getWallpaperPath()).toBe('/w/open.png');
    expect(app.ApplyTheme).not.toHaveBeenCalled();

    const applied = applyBlueprintFromLibrary(blueprint('Plain'));
    await vi.waitFor(() => expect(getWriteQuestion()).not.toBeNull());
    answerWriteQuestion('continue');
    await applied;
    await settle();
    // Asked once, and the write does not name the gone picture.
    expect(getWriteQuestion()).toBeNull();
    expect(app.ApplyTheme.mock.calls[0][0].wallpaperPath).toBe('');
});

test('the events and the initial state restore the theme', () => {
    for (const payload of [go('loadEvent'), go('initialState')]) {
        theme.reset();
        const files = readThemeFiles(payload);
        theme.applyBackendState({
            ...(payload as object),
            ...files,
        } as theme.BackendStatePayload);
        expect(getDocumentData().source?.toml).toContain('[neovim]');
        expect(getDocumentData().parked?.palette).toHaveLength(16);
        expect(theme.getThemeSnapshot().palette).toEqual(payload.palette);
    }
    expect(readThemeFiles(go('loadEvent')).lookLeftOut).toEqual([
        'hyprland.gaps_in',
    ]);
});

test('an imported blueprint file and a loaded theme read the same way', () => {
    const imported = readThemeFiles(go('importResult'));
    // A file is untrusted, so its plugin is gone.
    expect(imported.keptSections).toEqual(['windows']);
    expect(imported.otherMode?.palette).toHaveLength(16);
    expect(
        theme.openThemeDocument(
            go('document') as unknown as Parameters<
                typeof theme.openThemeDocument
            >[0]
        )
    ).toBe(true);
    expect(getDocumentData().parked?.palette).toHaveLength(16);
    expect(normalizePlan(go('plan') as never).ignoredPicks).toEqual(['kitty']);
});

test('the refusals are read by their code', () => {
    const read = (cause: unknown) =>
        readThemeFileError(new Error('refused', {cause}));
    expect(read(go('recoveryFull'))).toEqual({
        code: 'recovery-full',
        path: '/home/u/recovery',
    });
    expect(read(go('unsafeEdit'))).toMatchObject({
        code: 'unsafe-edit',
        section: 'light.colors',
        key: 'accent',
        line: 12,
    });
});

// UPDATE_FIXTURES=1 writes the file again. Go decodes it with unknown fields
// refused.
test('the requests are what Go decodes', async () => {
    loadBlueprintIntoEditor(blueprint('Themed'), {toast: false});
    const apply = actions.captureApplyRequest();
    await planThemeOutput({...apply, name: 'mine', export: false});
    const requests = {
        apply,
        save: {...apply, name: 'mine', updateExisting: false},
        plan: app.PlanThemeOutput.mock.calls[0][0],
        export: {
            ...theme.getThemeSnapshot(),
            name: 'mine',
            installToOmarchy: false,
        },
        blueprint: captureBlueprintRequest('mine'),
        sync: theme.getThemeSnapshot(),
    };
    const file = 'tests/fixtures/frontend-requests.json';
    const got = JSON.stringify(requests, null, 4) + '\n';
    if (process.env.UPDATE_FIXTURES) {
        const {writeFileSync} = await import('node:fs');
        writeFileSync(file, got);
    }
    expect(JSON.parse(readFileSync(file, 'utf8'))).toEqual(JSON.parse(got));
});
