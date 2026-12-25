import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import SemanticColors from '../src/lib/components/editor/SemanticColors.svelte';
import ColorPickerDialog from '../src/lib/components/color-picker/ColorPickerDialog.svelte';
import LeftPanel from '../src/lib/components/sidebar/LeftPanel.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {undoAction, redoAction} from '../src/lib/actions/themeActions';
import {applyImportResult} from '../src/lib/actions/importActions';
import {button, render} from './setup';
import fixture from './fixtures/preview-roles.json';

vi.mock('../bindings/aether/app', () => ({}));

beforeEach(() => {
    theme.reset();
    theme.setPalette(fixture.cases[0].palette);
});

function editor() {
    const grid = render(SemanticColors, {}).target;
    const panel = render(ColorPickerDialog, {}).target;
    const field = panel.querySelector<HTMLInputElement>(
        '[data-color-hex-input]'
    )!;
    function select(key: string) {
        grid.querySelector<HTMLButtonElement>(
            `[data-color-role="${key}"]`
        )!.click();
        flushSync();
        return field.value;
    }
    function edit(hex: string) {
        field.value = hex;
        field.dispatchEvent(new Event('input', {bubbles: true}));
        flushSync();
    }
    return {grid, panel, field, select, edit};
}

test('every role opens with its resolved value, including the dark selection pair', () => {
    const {grid, panel, select} = editor();
    // Values from the Go plain bundle and its two extra template variables.
    const roles = {
        accent: '#5b8cff',
        cursor: '#d9def0',
        selection: '#262a3c',
        selection_background: '#262a3c',
        selection_foreground: '#e3e6f4',
        dark_bg: '#0b0e1d',
        darker_bg: '#070913',
        lighter_bg: '#262a3c',
        dark_fg: '#a3a7b4',
        light_fg: '#dfe3f2',
        bright_fg: '#e3e6f4',
        muted: '#2a2f55',
        orange: '#f46f8e',
        brown: '#924355',
    };
    expect(grid.querySelectorAll('[data-color-role]')).toHaveLength(14);
    for (const [key, value] of Object.entries(roles)) {
        expect(select(key), key).toBe(value);
        expect(
            grid
                .querySelector('[aria-pressed="true"]')
                ?.getAttribute('aria-label')
        ).toContain(value.toUpperCase());
    }
    expect(button(panel, 'Pick color from wallpaper').disabled).toBe(true);
    expect(theme.getExtendedColors().brown).toBeUndefined();
});

test('muted can differ from bright black, and reset restores the live palette value', () => {
    theme.setExtendedColors({muted: '#765432'});
    const {select, edit, field, panel} = editor();
    expect(select('muted')).toBe('#765432');
    edit('123456');
    expect(theme.getThemeColors().muted).toBe('#123456');
    expect(theme.getPalette()[8]).toBe('#2a2f55');
    button(panel, 'Reset to auto').click();
    flushSync();
    expect(field.value).toBe('#2a2f55');
    theme.setColor(8, '#abcdef');
    flushSync();
    expect(field.value).toBe('#abcdef');
    undoAction();
    undoAction();
    flushSync();
    expect(field.value).toBe('#123456');
});

test('a text edit preserves the visible fill and rapid edits to different roles undo separately', () => {
    const {select, edit} = editor();
    select('selection_foreground');
    edit('#ffeedc');
    expect(select('selection')).toBe('#262a3c');
    edit('#123456');
    expect(select('selection_foreground')).toBe('#ffeedc');
    undoAction();
    expect(select('selection')).toBe('#262a3c');
    expect(select('selection_foreground')).toBe('#ffeedc');
    undoAction();
    expect(select('selection_foreground')).toBe('#e3e6f4');
});

test('native hex edits stay separate from compound values and survive extraction undo', () => {
    const gradient = '45deg #ff0000 #0000ff';
    theme.setNativeColors({custom: '#abcdef', border: gradient});
    theme.setAppOverride('kitty', 'background', '#111111');
    theme.setLastExtractedPath('/before.png');
    const {grid, edit, field} = editor();
    grid.querySelector<HTMLButtonElement>('[title^="Edit custom"]')!.click();
    flushSync();
    expect(field.value).toBe('#abcdef');
    edit('#223344');
    expect(theme.getNativeColors()).toEqual({
        custom: '#223344',
        border: gradient,
    });
    expect(theme.getExtendedColors().custom).toBeUndefined();
    theme.setPaletteFromExtraction('/after.png', Array(16).fill('#998877'));
    expect(theme.getNativeColors()).toEqual({});
    expect(ui.getColorPickerNativeKey()).toBe('');
    undoAction();
    expect(theme.getThemeSnapshot()).toMatchObject({
        nativeColors: {custom: '#223344', border: gradient},
        appOverrides: {kitty: {background: '#111111'}},
    });
    redoAction();
    expect(theme.getNativeColors()).toEqual({});
});

test('the compact inspector follows a swatch and lets the user return to tools', () => {
    const panel = render(LeftPanel, {withInspector: true}).target;
    const grid = render(SemanticColors, {}).target;
    grid.querySelector<HTMLButtonElement>('[data-color-role="brown"]')!.click();
    flushSync();
    expect(button(panel, 'Color').getAttribute('aria-selected')).toBe('true');
    expect(
        panel.querySelector<HTMLInputElement>('[data-color-hex-input]')?.value
    ).toBe('#924355');
    button(panel, 'Extract').click();
    flushSync();
    expect(button(panel, 'Extract').getAttribute('aria-selected')).toBe('true');
    button(panel, 'Color').click();
    flushSync();
    expect(ui.getColorPickerExtKey()).toBe('brown');
});

test('the light mode switch and a new palette both respect locks and undo', () => {
    const before = [...theme.getPalette()];
    theme.changePaletteMode(true);
    expect(theme.getPalette()[0]).toBe(before[7]);
    expect(theme.getPalette()[7]).toBe(before[0]);
    undoAction();
    expect(theme.getLightMode()).toBe(false);
    expect(theme.getPalette()).toEqual(before);
    theme.setLockedColor(9, true);
    theme.shufflePalette();
    theme.setGeneratedPalette(Array(16).fill('#666666'));
    expect(theme.getPalette()[9]).toBe(before[9]);
    expect(theme.getPalette()[1]).toBe('#666666');
});

test('a partial import keeps supplied slots and fills missing bright colors from the same hue', () => {
    const colors = [
        '#0f142a',
        '#ab1234',
        '',
        '#ca4455',
        '#553344',
        '#d3444a',
        '#ffdd11',
        '#dedede',
        '',
        '',
        '#12ab34',
    ];
    applyImportResult({
        colors,
        extendedColors: {accent: '#abcdef', muted: '#998877'},
    });
    expect(theme.getPalette()).toHaveLength(16);
    for (const hex of theme.getPalette())
        expect(hex).toMatch(/^#[0-9a-f]{6}$/i);
    expect(theme.getPalette()[2]).toBe('#12ab34');
    expect(theme.getPalette()[9]).toBe('#ab1234');
    expect(theme.getThemeColors()).toMatchObject({
        accent: '#abcdef',
        muted: '#998877',
        foreground: '#dedede',
    });
});

test('the app inspector follows local background changes, pins and undo', () => {
    const {field, edit} = editor();
    theme.setExtendedColors({lighter_bg: '#9acdef'});
    ui.openOverrideColorPicker('kitty', 'background');
    flushSync();
    edit('#202020');
    ui.openOverrideColorPicker('kitty', 'dark_bg');
    flushSync();
    expect(field.value).toBe('#181818');
    expect(theme.getThemeColors('kitty').lighter_bg).toBe('#9acdef');
    undoAction();
    flushSync();
    expect(field.value).toBe('#0b0e1d');
});

test('light selection text uses the selection fill and retains it on edit', () => {
    theme.changePaletteMode(true);
    const {select, edit} = editor();
    const fill = select('selection');
    select('selection_foreground');
    edit('#ededed');
    expect(select('selection')).toBe(fill);
});

test('a Super+click on a color role or a native value copies nothing', () => {
    const writeText = vi.fn(() => Promise.resolve());
    vi.stubGlobal('navigator', {clipboard: {writeText}});
    theme.setNativeColors({custom: '#abcdef'});
    const grid = render(SemanticColors, {}).target;
    const click = (selector: string) => {
        grid.querySelector(selector)!.dispatchEvent(
            new MouseEvent('click', {bubbles: true, metaKey: true})
        );
        flushSync();
    };

    click('[data-color-role="brown"]');
    expect(ui.getColorPickerExtKey()).toBe('brown');
    click('button[title^="Edit custom"]');
    expect(ui.getColorPickerNativeKey()).toBe('custom');
    expect(writeText).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
});
