import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import type {OutputPlan} from '../src/lib/types/themeToml';
import {button, render, settle} from './setup';

const app = vi.hoisted(() => ({
    GetOmarchyCapabilities: vi.fn(),
    PlanThemeOutput: vi.fn(),
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    ThemeFolderExists: vi.fn(),
    ExportTheme: vi.fn(),
    GetSettings: vi.fn().mockResolvedValue({}),
    SaveSettings: vi.fn().mockResolvedValue(undefined),
    LoadTemplateColors: vi.fn(),
}));
vi.mock('../bindings/aether/app', () => app);
vi.mock('@wailsio/runtime', () => ({Events: {On: () => () => {}}}));

import ConfirmDialog from '../src/lib/components/shared/ConfirmDialog.svelte';
import WriteGateDialogs from '../src/lib/components/shared/WriteGateDialogs.svelte';
import ApplySaveDialog from '../src/lib/components/layout/ApplySaveDialog.svelte';
import ExportThemeDialog from '../src/lib/components/layout/ExportThemeDialog.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {refreshOmarchyCapabilities} from '../src/lib/stores/omarchy.svelte';
import {
    getWriteError,
    getWriteQuestion,
    setWriteError,
} from '../src/lib/stores/writeGate.svelte';
import * as actions from '../src/lib/actions/themeActions';
import AppColorOverrides from '../src/lib/components/editor/AppColorOverrides.svelte';
import {leftOutList, sectionList} from '../src/lib/utils/themeText';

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

const writes = [app.ApplyTheme, app.SaveAndApplyTheme, app.ExportTheme];
const wroteNothing = () =>
    writes.forEach(write => expect(write).not.toHaveBeenCalled());
const escape = () => {
    window.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}));
    flushSync();
};
const dialog = () => document.querySelector('[role="dialog"]');

beforeEach(async () => {
    for (const mock of Object.values(app)) mock.mockReset();
    app.GetSettings.mockResolvedValue({});
    app.GetOmarchyCapabilities.mockResolvedValue({
        themeToml: true,
        overrideApps: ['alacritty', 'kitty'],
    });
    app.PlanThemeOutput.mockResolvedValue(plan());
    app.ThemeFolderExists.mockResolvedValue(false);
    app.ApplyTheme.mockResolvedValue({success: true});
    app.SaveAndApplyTheme.mockResolvedValue({success: true});
    app.ExportTheme.mockResolvedValue({
        themePath: '/tmp/omarchy-dusk-theme',
    });
    await refreshOmarchyCapabilities();
    setWriteError(null);
    ui.setLiveApply(false);
    ui.setApplySaveDialogOpen(false);
    theme.reset();
    theme.setIsApplying(false);
    theme.setWallpaperPath('/w/dusk.png');
});

function pickAlacritty() {
    theme.setAppOverride('alacritty', 'background', '#123456');
}

test('a theme with nothing to ask applies without a dialog', async () => {
    render(WriteGateDialogs, {});
    await actions.applyTheme();
    expect(dialog()).toBeNull();
    expect(app.ApplyTheme).toHaveBeenCalledTimes(1);
});

test('nothing is written before the answer, and Escape writes nothing', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockResolvedValue(
        plan({ignoredPicks: ['alacritty'], lookOnly: true})
    );
    render(WriteGateDialogs, {});
    const applying = actions.applyTheme();
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    await settle();
    wroteNothing();
    expect(dialog()?.textContent).toContain('Alacritty colors will be ignored');
    expect(document.activeElement?.textContent).toBe('Apply anyway');
    escape();
    await applying;
    expect(dialog()).toBeNull();
    wroteNothing();
});

test('several reasons share one dialog', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockResolvedValue(
        plan({
            ignoredPicks: ['alacritty'],
            missing: ['/w/a.png'],
            lookLeftOut: ['hyprland.gaps_in'],
        })
    );
    render(WriteGateDialogs, {});
    const applying = actions.applyTheme();
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    await settle();
    expect(document.querySelectorAll('[role="dialog"]')).toHaveLength(1);
    const text = dialog()!.textContent!;
    expect(text).toContain('Before you apply');
    expect(text).toContain('Alacritty');
    expect(text).toContain('a.png');
    expect(text).toContain('Gaps between windows');
    button(document.body, 'Apply anyway').click();
    await applying;
    expect(app.ApplyTheme).toHaveBeenCalledTimes(1);
});

test('a question of live apply takes no focus, and Cancel turns it off', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockResolvedValue(plan({ignoredPicks: ['alacritty']}));
    render(WriteGateDialogs, {});
    ui.setLiveApply(true);
    const applying = actions.applyThemeLive();
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    await settle();
    expect(document.activeElement?.tagName).not.toBe('BUTTON');
    expect(dialog()?.textContent).toContain('Cancel turns live apply off.');
    button(document.body, 'Cancel').click();
    await applying;
    expect(ui.getLiveApply()).toBe(false);
    wroteNothing();
});

test('the save dialog shows the plan first and does not ask again', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockResolvedValue(plan({ignoredPicks: ['alacritty']}));
    const onclose = vi.fn();
    render(WriteGateDialogs, {});
    render(ApplySaveDialog, {open: true, onclose});
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain('Omarchy will ignore')
    );
    wroteNothing();
    button(document.body, 'Save and Apply').click();
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled());
    expect(getWriteQuestion()).toBeNull();
    expect(app.SaveAndApplyTheme).toHaveBeenCalledTimes(1);
});

test('a folder that Aether did not make blocks the save', async () => {
    app.ThemeFolderExists.mockResolvedValue(true);
    app.PlanThemeOutput.mockResolvedValue(plan({updatesFolder: 'unmanaged'}));
    render(ApplySaveDialog, {open: true, onclose: vi.fn()});
    button(document.body, 'Save and Apply').click();
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain('Aether didn’t make the folder')
    );
    expect(button(document.body, 'Save and Apply').disabled).toBe(true);
    wroteNothing();
});

test('`Apply theme` over other settings opens the update step on the safe button', async () => {
    ui.openApplySaveUpdate('dusk', plan({updatesFolder: 'replaces-settings'}));
    const onclose = vi.fn();
    render(ApplySaveDialog, {open: true, onclose});
    await settle();
    await settle();
    expect(dialog()?.textContent).toContain('Its settings will be replaced.');
    expect(document.activeElement?.textContent?.trim()).toBe('Cancel');
    escape();
    expect(onclose).toHaveBeenCalledTimes(1);
    wroteNothing();
});

test('a failed plan blocks the save until a retry works', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockRejectedValueOnce(new Error('no'));
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    render(ApplySaveDialog, {open: true, onclose: vi.fn()});
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain('Couldn’t check')
    );
    expect(button(document.body, 'Save and Apply').disabled).toBe(true);
    button(document.body, 'Try again').click();
    await vi.waitFor(() =>
        expect(button(document.body, 'Save and Apply').disabled).toBe(false)
    );
    wroteNothing();
});

test('the export dialog names the format and writes nothing on cancel', async () => {
    const onclose = vi.fn();
    render(ExportThemeDialog, {open: true, onclose});
    await settle();
    expect(dialog()?.textContent).toContain(
        'Exports theme.toml, with a colors.toml for older Omarchy.'
    );
    escape();
    expect(onclose).toHaveBeenCalled();
    wroteNothing();
});

test('a refused new theme.toml has its own text and turns live apply off', async () => {
    render(WriteGateDialogs);
    ui.setLiveApply(true);
    actions.showWriteRefusal(
        new Error('refused', {cause: {code: 'refused-new'}})
    );
    await settle();
    expect(dialog()?.textContent).toContain(
        'Omarchy couldn’t read the new theme.toml, so nothing was saved.'
    );
    expect(dialog()?.textContent).not.toContain('this theme’s theme.toml');
    expect(ui.getLiveApply()).toBe(false);
});

test('a full recovery folder is explained and turns live apply off', async () => {
    ui.setLiveApply(true);
    app.ApplyTheme.mockRejectedValue(
        new Error('the recovery folder is full', {
            cause: {code: 'recovery-full', path: '/home/u/theme-recovery'},
        })
    );
    render(WriteGateDialogs, {});
    await actions.applyThemeLive();
    await settle();
    expect(dialog()?.textContent).toContain('Nothing was changed');
    expect(dialog()?.textContent).toContain('/home/u/theme-recovery');
    expect(dialog()?.textContent).toContain('Live apply is off.');
    expect(ui.getLiveApply()).toBe(false);
    escape();
    expect(getWriteError()).toBeNull();
});

test('a dropped second palette is named as what it is', async () => {
    app.PlanThemeOutput.mockResolvedValue(
        plan({droppedPalette: 'light', needsNewer: true})
    );
    theme.setAppOverride('alacritty', 'background', '#123456');
    render(ApplySaveDialog, {open: true, onclose: vi.fn()});
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain('the light palette is left out')
    );
    expect(dialog()?.textContent).not.toContain('came from someone else');
});

test('an export says that theme.toml was left out', async () => {
    app.ExportTheme.mockResolvedValue({
        themePath: '/tmp/omarchy-dusk-theme',
        reason: 'check-failed',
    });
    const {target} = render(ExportThemeDialog, {
        open: true,
        onclose: vi.fn(),
    });
    const input = target.ownerDocument.querySelector('input')!;
    input.value = 'dusk';
    input.dispatchEvent(new Event('input', {bubbles: true}));
    flushSync();
    await settle();
    while (ui.getToastVisible()) ui.dismissCurrentToast();
    button(document.body, 'Export').click();
    await vi.waitFor(() => expect(ui.getToastQueueDepth()).toBe(2));
    ui.dismissCurrentToast();
    expect(ui.getToastMessage()).toContain('left it out');
});

test('the color section says what is ignored when theme.toml is written', async () => {
    app.LoadTemplateColors.mockResolvedValue({});
    app.PlanThemeOutput.mockResolvedValue(
        plan({reason: 'app-picks', ignoredPicks: ['alacritty']})
    );
    pickAlacritty();
    const {target} = render(AppColorOverrides, {});
    await vi.waitFor(() =>
        expect(target.textContent).toContain(
            'Omarchy will ignore these app colors: Alacritty.'
        )
    );
    expect(target.textContent).not.toContain('written as colors.toml');

    app.PlanThemeOutput.mockResolvedValue(
        plan({format: 'colors.toml', reason: 'app-picks'})
    );
    theme.setAppOverride('kitty', 'background', '#123456');
    await vi.waitFor(() =>
        expect(target.textContent).toContain(
            'This theme is written as colors.toml because of its app colors'
        )
    );
});

test('the toast counts no override that the write ignores', async () => {
    pickAlacritty();
    theme.setAppOverride('kitty', 'background', '#123456');
    app.PlanThemeOutput.mockResolvedValue(plan({ignoredPicks: ['alacritty']}));
    ui.setLiveApply(true);
    render(WriteGateDialogs, {});
    while (ui.getToastVisible()) ui.dismissCurrentToast();
    const applying = actions.applyThemeLive();
    await vi.waitFor(() => expect(dialog()).not.toBeNull());
    button(document.body, 'Apply anyway').click();
    await applying;
    expect(ui.getToastMessage()).toBe(
        'Live preview applied with 1 app override'
    );
});

test('`Show setting` leaves no dialog over the editor', async () => {
    pickAlacritty();
    const oncancel = vi.fn();
    render(ConfirmDialog, {
        open: true,
        title: 'Open dialog',
        onconfirm: vi.fn(),
        oncancel,
    });
    render(WriteGateDialogs, {});
    setWriteError({
        code: 'unsafe-edit',
        section: 'hyprland',
        key: 'rounding',
        liveOff: false,
    });
    await settle();
    button(document.body, 'Show setting').click();
    await settle();
    expect(oncancel).toHaveBeenCalled();
    expect(theme.getThemeSnapshot().appOverrides).toHaveProperty('alacritty');
});

test.each([
    ['save', ApplySaveDialog, {open: true, onclose: () => {}}],
    ['export', ExportThemeDialog, {open: true, onclose: () => {}}],
])('the %s dialog names left out sections as the notes do', async (...row) => {
    const [, component, props] = row;
    app.PlanThemeOutput.mockResolvedValue(
        plan({leftOut: ['[dark.neovim]', '[vscode]']})
    );
    pickAlacritty();
    render(component as typeof ApplySaveDialog, props as never);
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain(
            'Neovim settings and VS Code settings'
        )
    );
});

test('a link out of an own theme is named without calling it a stranger’s', async () => {
    app.PlanThemeOutput.mockResolvedValue(plan({linksLeftOut: ['icons']}));
    pickAlacritty();
    render(ApplySaveDialog, {open: true, onclose: () => {}});
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain('point outside the theme')
    );
    expect(dialog()?.textContent).not.toContain('came from someone else');
});

test('every section that can be listed reads as words or as a TOML table', () => {
    expect(leftOutList(['[neovim]', 'icons.theme'])).toContain(
        'Neovim settings'
    );
    for (const [section, words] of [
        ['neovim', 'Neovim settings'],
        ['vscode', 'VS Code settings'],
        ['browser', 'Chromium'],
        ['keyboard', '[keyboard]'],
        ['mystery', '[mystery]'],
    ])
        expect(sectionList([section], false)).toContain(words);
});

const clearToasts = () => {
    while (ui.getToastVisible()) ui.dismissCurrentToast();
};

test('`Apply only` shows the error text of the backend', async () => {
    const text = 'copy wallpaper "/w/dusk.png": not an image or a video';
    app.ApplyTheme.mockRejectedValue(new Error(text));
    clearToasts();
    await actions.applyTheme();
    expect(ui.getToastMessage()).toBe(text);
});

const leftOutImages =
    'These files are not usable pictures or videos, so they are left out: \u20681-empty.png\u2069.';

test('`Apply only` and a save name the images that were left out', async () => {
    const result = {success: true, unusable: ['/w/1-empty.png']};
    app.ApplyTheme.mockResolvedValue(result);
    app.SaveAndApplyTheme.mockResolvedValue(result);

    clearToasts();
    await actions.applyTheme();
    expect(ui.getToastMessage()).toBe(leftOutImages);

    clearToasts();
    await actions.saveAndApplyTheme('dusk');
    expect(ui.getToastMessage()).toBe(leftOutImages);
});

const exportDusk = async () => {
    const onclose = vi.fn();
    render(ExportThemeDialog, {open: true, onclose});
    const input = document.querySelector('input')!;
    input.value = 'dusk';
    input.dispatchEvent(new Event('input', {bubbles: true}));
    flushSync();
    await settle();
    clearToasts();
    button(document.body, 'Export').click();
    await vi.waitFor(() => expect(onclose).toHaveBeenCalled());
};
const exportedTo = 'Exported to /tmp/omarchy-dusk-theme';

test('an export names the images that were left out, after the folder', async () => {
    app.ExportTheme.mockResolvedValue({
        themePath: '/tmp/omarchy-dusk-theme',
        unusable: ['/w/1-empty.png'],
    });
    await exportDusk();
    expect(ui.getToastMessage()).toBe(exportedTo);
    ui.dismissCurrentToast();
    expect(ui.getToastMessage()).toBe(leftOutImages);
});

test('an export with every image shows the folder alone', async () => {
    await exportDusk();
    expect(ui.getToastMessage()).toBe(exportedTo);
    expect(ui.getToastQueueDepth()).toBe(1);
});

test('the save dialog names the images that are left out', async () => {
    pickAlacritty();
    app.PlanThemeOutput.mockResolvedValue(plan({unusable: ['/w/1-empty.png']}));
    render(ApplySaveDialog, {open: true, onclose: vi.fn()});
    await vi.waitFor(() =>
        expect(dialog()?.textContent).toContain(leftOutImages)
    );
});
