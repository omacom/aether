import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import type {LookSettings, ThemeDocument} from '../src/lib/types/themeToml';

const app = vi.hoisted(() => ({
    GetOmarchyCapabilities: vi.fn(),
    LoadThemeForEditing: vi.fn(),
    PlanThemeOutput: vi.fn(),
}));
vi.mock('../bindings/aether/app', () => app);

// jsdom has no ResizeObserver, which `bind:clientWidth` of ThemeEditor needs.
globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
};

import WindowsView from '../src/lib/components/editor/settings/WindowsView.svelte';
import ThemeBar from '../src/lib/components/editor/ThemeBar.svelte';
import ThemeEditor from '../src/lib/components/editor/ThemeEditor.svelte';
import DesktopSample from '../src/lib/components/editor/previews/DesktopSample.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as document_ from '../src/lib/stores/themeDocument.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {getCanUndo} from '../src/lib/stores/history.svelte';
import {refreshOmarchyCapabilities} from '../src/lib/stores/omarchy.svelte';
import {showFailedSetting, undoAction} from '../src/lib/actions/themeActions';
import {setWriteError} from '../src/lib/stores/writeGate.svelte';
import {loadSystemThemeIntoEditor} from '../src/lib/actions/importActions';
import {
    initKeyboardShortcuts,
    registerShortcut,
} from '../src/lib/utils/keyboard';
import {render, settle} from './setup';

async function capabilities(themeToml: boolean) {
    app.GetOmarchyCapabilities.mockResolvedValue({
        available: true,
        overrideApps: [],
        themeToml,
    });
    await refreshOmarchyCapabilities();
}

async function load(look: Partial<LookSettings> = {}, modes = 2) {
    const palette = (color: string) => ({
        palette: Array<string>(16).fill(color),
        extendedColors: {},
        nativeColors: {},
        wallpapers: [],
    });
    app.LoadThemeForEditing.mockResolvedValue({
        modes: modes === 2 ? ['dark', 'light'] : ['dark'],
        shownMode: 'dark',
        palettes: {
            dark: palette('#101010'),
            ...(modes === 2 ? {light: palette('#f0f0f0')} : {}),
        },
        look: {both: {}, light: {}, dark: {}, ...look},
        terminalBlur: {},
        keptSections: [],
        missing: [],
        hasFrame: false,
    } satisfies ThemeDocument);
    await loadSystemThemeIntoEditor({
        name: 'two',
        hasThemeToml: true,
        canApply: true,
    } as never);
    flushSync();
}

const row = (t: HTMLElement, key: string) =>
    t.querySelector<HTMLElement>(
        `[data-setting-row="setting-${key.replaceAll('.', '-')}"]`
    )!;
const part = <T extends HTMLElement>(
    t: HTMLElement,
    key: string,
    selector: string
) => row(t, key).querySelector<T>(selector)!;
const value = (key: 'hyprland.rounding' | 'hyprland.gaps_in') =>
    document_.resolvedLook()[key]?.value;
function press(el: HTMLElement, key: string, init: KeyboardEventInit = {}) {
    el.dispatchEvent(
        new KeyboardEvent('keydown', {key, bubbles: true, ...init})
    );
    el.dispatchEvent(new KeyboardEvent('keyup', {key, bubbles: true}));
    flushSync();
}
function type(field: HTMLInputElement, text: string) {
    field.focus();
    field.value = text;
    field.dispatchEvent(new Event('input', {bubbles: true}));
    press(field, 'Enter');
}

beforeEach(async () => {
    theme.reset();
    ui.setEditorView('colors');
    await capabilities(true);
});

async function open() {
    const {target} = render(WindowsView, {});
    await settle();
    return target;
}

test('set, clear and set again keep the row and the focus', async () => {
    await load();
    const t = await open();
    const key = 'hyprland.rounding';
    const slider = part<HTMLInputElement>(t, key, 'input[type=range]');
    const field = part<HTMLInputElement>(t, key, '[data-field]');
    const clear = part<HTMLButtonElement>(t, key, '[data-clear]');
    expect(slider.getAttribute('aria-valuetext')).toBe('Not set');
    expect(field.value).toBe('');
    expect(clear.classList).toContain('invisible');

    // The first arrow starts from the sample default, which is 0.
    slider.focus();
    press(slider, 'ArrowRight');
    expect(value(key)).toBe(1);
    expect(slider.getAttribute('aria-valuetext')).toBe('1 px');
    expect(clear.classList).not.toContain('invisible');

    clear.click();
    flushSync();
    expect(value(key)).toBeUndefined();
    expect(document.activeElement).toBe(slider);
    expect(row(t, key).textContent).toContain('Not set');

    press(slider, 'PageUp');
    press(slider, 'Delete');
    expect(value(key)).toBeUndefined();
    expect(document.activeElement).toBe(slider);

    type(field, '12');
    expect(value(key)).toBe(12);
    type(field, '');
    expect(value(key)).toBeUndefined();
    expect(document.activeElement).toBe(field);
});

test('a value out of range is kept as typed and not written', async () => {
    await load({
        both: {'hyprland.rounding': {value: 8, state: 'ok'}},
    });
    const t = await open();
    const field = part<HTMLInputElement>(
        t,
        'hyprland.rounding',
        '[data-field]'
    );
    type(field, '90');
    expect(value('hyprland.rounding')).toBe(8);
    expect(field.value).toBe('90');
    expect(field.getAttribute('aria-invalid')).toBe('true');
    expect(row(t, 'hyprland.rounding').textContent).toContain('Enter 0 to 40');
    press(field, 'Escape');
    expect(field.value).toBe('8');
    expect(field.getAttribute('aria-invalid')).toBeNull();
});

test('one drag, or one held key, is one undo step', async () => {
    await load();
    const t = await open();
    const slider = part<HTMLInputElement>(
        t,
        'hyprland.gaps_in',
        'input[type=range]'
    );
    const drag = (...values: number[]) => {
        slider.dispatchEvent(
            new MouseEvent('pointerdown', {bubbles: true, button: 0})
        );
        for (const v of values) {
            slider.value = String(v);
            slider.dispatchEvent(new Event('input', {bubbles: true}));
            flushSync();
        }
        window.dispatchEvent(new MouseEvent('pointerup'));
        flushSync();
    };
    drag(7, 8, 9);
    drag(20, 21);
    expect(value('hyprland.gaps_in')).toBe(21);
    undoAction();
    expect(value('hyprland.gaps_in')).toBe(9);
    undoAction();
    expect(value('hyprland.gaps_in')).toBeUndefined();

    press(slider, 'ArrowRight');
    const held = (repeat: boolean) =>
        slider.dispatchEvent(
            new KeyboardEvent('keydown', {
                key: 'ArrowRight',
                repeat,
                bubbles: true,
            })
        );
    held(false);
    held(true);
    held(true);
    flushSync();
    expect(value('hyprland.gaps_in')).toBe(9);
    undoAction();
    expect(value('hyprland.gaps_in')).toBe(6);
});

test('a click where the hidden thumb waits sets the value', async () => {
    await load();
    const t = await open();
    const slider = part<HTMLInputElement>(
        t,
        'hyprland.gaps_in',
        'input[type=range]'
    );
    slider.dispatchEvent(
        new MouseEvent('pointerdown', {bubbles: true, button: 0})
    );
    window.dispatchEvent(new MouseEvent('pointerup'));
    flushSync();
    expect(value('hyprland.gaps_in')).toBe(5);
});

test('Ctrl+Z reaches the app from a slider, and arrows stay with it', () => {
    const undo = vi.fn();
    const single = vi.fn();
    registerShortcut('ctrl+z', undo);
    registerShortcut('arrowleft', single);
    initKeyboardShortcuts();
    const slider = document.createElement('input');
    slider.type = 'range';
    document.body.append(slider);
    press(slider, 'z', {ctrlKey: true});
    press(slider, 'ArrowLeft');
    expect(undo).toHaveBeenCalledTimes(1);
    expect(single).not.toHaveBeenCalled();
    slider.remove();
});

test('booleans take one press, and a mode of its own is named', async () => {
    await load({
        dark: {'hyprland.shadow.enabled': {value: true, state: 'ok'}},
        light: {'hyprland.shadow.enabled': {value: false, state: 'ok'}},
    });
    const t = await open();
    const radios = () => [
        ...row(t, 'hyprland.blur.enabled').querySelectorAll<HTMLButtonElement>(
            '[role=radio]'
        ),
    ];
    expect(row(t, 'hyprland.shadow.enabled').textContent).toContain(
        'Dark only · Light: Off'
    );
    radios()[0].focus();
    press(radios()[0], 'End');
    expect(document.activeElement).toBe(radios()[2]);
    expect(radios().map(r => r.getAttribute('aria-checked'))).toEqual([
        'false',
        'false',
        'true',
    ]);
    radios()[0].click();
    flushSync();
    expect(document_.getSettingState('hyprland.blur.enabled').value).toBe(
        undefined
    );
});

test('the border editor writes the typed form and closes on Escape', async () => {
    await load();
    const t = await open();
    const key = 'hyprland.active_border';
    const strip = part<HTMLButtonElement>(t, key, '[data-control]');
    strip.click();
    flushSync();
    expect(strip.getAttribute('aria-expanded')).toBe('true');
    const color = part<HTMLInputElement>(t, key, 'input[type=text]');
    type(color, 'nonsense');
    expect(color.getAttribute('aria-invalid')).toBe('true');
    expect(document_.resolvedLook()[key]).toBeUndefined();
    type(color, 'rgb(ff0000)');
    expect(document_.resolvedLook()[key]!.value).toBe('rgb(ff0000)');
    part<HTMLButtonElement>(t, key, '[aria-label="Magenta"]').click();
    flushSync();
    expect(document_.resolvedLook()[key]!.value).toBe('magenta');
    press(color, 'Escape');
    expect(strip.getAttribute('aria-expanded')).toBe('false');
    expect(document.activeElement).toBe(strip);
    press(strip, 'Backspace');
    expect(document_.resolvedLook()[key]).toBeUndefined();
});

test('the palette radios follow the arrows and undo is announced', async () => {
    await load();
    const {target} = render(ThemeEditor, {});
    await settle();
    const radios = [
        ...target.querySelectorAll<HTMLButtonElement>(
            '[data-theme-bar] [role=radio]'
        ),
    ];
    const live = target.querySelector('[data-announcer]')!;
    radios[0].focus();
    press(radios[0], 'ArrowRight');
    expect(document_.getShownMode()).toBe('light');
    expect(document.activeElement).toBe(radios[1]);
    expect(live.textContent?.trim()).toBe('Editing the light palette');

    document_.setSetting('hyprland.gaps_in', 3);
    press(radios[1], 'ArrowLeft');
    undoAction();
    flushSync();
    expect(document_.getShownMode()).toBe('light');
    expect(live.textContent?.trim()).toBe('Editing the light palette');
});

test('without theme.toml a plain theme has no bar and no Windows view', async () => {
    await capabilities(false);
    ui.setEditorView('windows');
    await load({}, 1);
    const {target} = render(ThemeEditor, {});
    await settle();
    expect(target.querySelector('[data-theme-bar]')).toBeNull();
    expect(target.querySelector('#editor-view-windows')).toBeNull();
    expect(
        target.querySelector('#editor-view-colors')!.classList
    ).not.toContain('hidden');
    expect(target.textContent).toContain('Theme mode');
    expect(
        target.querySelector('[data-preview-sample] [data-part=ring]')
    ).toBeNull();
});

test('without theme.toml the values of a theme are read-only', async () => {
    await capabilities(false);
    await load({both: {'hyprland.rounding': {value: 8, state: 'ok'}}}, 1);
    const bar = render(ThemeBar, {view: 'colors', windows: true}).target;
    expect(bar.querySelectorAll('[role=tab]').length).toBe(2);
    expect(bar.textContent).not.toContain('Add light palette');
    const t = await open();
    expect(t.textContent).toContain(
        'Changing these needs a newer Omarchy. The theme keeps its values.'
    );
    const controls = t.querySelectorAll<HTMLInputElement>(
        '[data-setting-row] input, [data-setting-row] [data-control]'
    );
    expect([...controls].every(c => c.disabled)).toBe(true);
    expect(
        part<HTMLInputElement>(t, 'hyprland.rounding', '[data-field]').value
    ).toBe('8');
    expect(getCanUndo()).toBe(true);
});

test('a sample with no look is the plain one; a look is drawn', async () => {
    const plain = render(DesktopSample, {}).target;
    const windows = [
        ...plain.querySelectorAll<HTMLElement>('[data-part=window]'),
    ];
    expect(plain.querySelector('[data-part=ring]')).toBeNull();
    for (const w of windows) {
        expect(w.style.borderWidth).toBe('');
        expect(w.style.backgroundImage).toBe('');
    }
    expect(
        plain.querySelector<HTMLElement>('[data-part=tiles]')!.style.gap
    ).toBe('');

    const drawn = render(DesktopSample, {
        look: {
            'hyprland.gaps_out': {value: [1, 2, 3, 4], state: 'ok'},
            'hyprland.rounding': {value: 40, state: 'ok'},
            'terminal.opacity': {value: 0.5, state: 'ok'},
        },
    }).target;
    const tiles = drawn.querySelector<HTMLElement>('[data-part=tiles]')!;
    expect(tiles.style.top).toBe('25px');
    expect(tiles.style.left).toBe('4px');
    expect(tiles.style.gap).toBe('10px');
    expect(drawn.querySelectorAll('[data-part=ring]').length).toBe(3);
    const window_ = drawn.querySelector<HTMLElement>('[data-part=window]')!;
    expect(window_.style.getPropertyValue('--preview-radius')).toBe('30px');
});

test('Show setting focuses the control and marks it', async () => {
    await load();
    const t = await open();
    ui.setSettingTarget('hyprland.rounding');
    flushSync();
    await settle();
    const slider = part<HTMLInputElement>(
        t,
        'hyprland.rounding',
        'input[type=range]'
    );
    expect(document.activeElement).toBe(slider);
    expect(
        part(t, 'hyprland.rounding', '[data-field]').getAttribute(
            'aria-invalid'
        )
    ).toBe('true');
    expect(ui.getSettingTarget()).toBeNull();
});

test('Show setting of a refused color opens it in the right palette', async () => {
    await load();
    const {target} = render(ThemeEditor, {});
    await settle();
    const show = async (section: string, key: string) => {
        setWriteError({code: 'unsafe-edit', section, key, line: 3});
        showFailedSetting();
        flushSync();
        await settle();
    };

    await show('light.colors', 'blue');
    expect(document_.getShownMode()).toBe('light');
    expect(ui.getEditorView()).toBe('colors');
    expect(ui.getSettingTarget()).toBeNull();
    const swatch = target.querySelector<HTMLElement>(
        '#editor-view-colors [data-swatch-idx="4"]'
    )!;
    expect(document.activeElement).toBe(swatch);
    expect(swatch.getAttribute('aria-invalid')).toBe('true');

    await show('dark.colors', 'accent');
    expect(document_.getShownMode()).toBe('dark');
    expect(document.activeElement?.getAttribute('data-color-role')).toBe(
        'accent'
    );

    // A look value of one mode opens the Windows view of that palette.
    await show('light.hyprland', 'rounding');
    expect(document_.getShownMode()).toBe('light');
    expect(ui.getEditorView()).toBe('windows');
});

test('a note alone shows the theme bar, and ignored picks count', async () => {
    await capabilities(true);
    app.PlanThemeOutput.mockResolvedValue({
        format: 'theme.toml',
        reason: 'app-picks',
        ignoredPicks: ['kitty'],
        lookOnly: false,
        lookLeftOut: [],
        leftOut: [],
        missing: [],
        needsNewer: false,
        updatesFolder: 'new',
    });
    await load({}, 1);
    await capabilities(false);
    theme.setAppOverride('kitty', 'background', '#000000');
    const {target} = render(ThemeEditor, {});
    await settle();
    expect(target.querySelector('[data-theme-bar]')).toBeNull();
    theme.adoptThemeFiles({sourceDamaged: true});
    flushSync();
    expect(target.querySelector('[data-theme-bar]')).not.toBeNull();
});
