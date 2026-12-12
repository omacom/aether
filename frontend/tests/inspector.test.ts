import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import ColorPickerDialog from '../src/lib/components/color-picker/ColorPickerDialog.svelte';
import ColorPaletteGrid from '../src/lib/components/editor/ColorPaletteGrid.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {loadTemplateColors} from '../src/lib/stores/templateColors.svelte';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    ComputeVariables: vi
        .fn()
        .mockResolvedValue({background: '#000000', foreground: '#ffffff'}),
    GeneratePaletteFromColor: vi.fn(),
    GetTemplateColors: vi.fn().mockResolvedValue({
        kitty: ['red', 'background'],
        btop: ['red'],
        waybar: ['background'],
    }),
}));

// This test runs first and reads the real start value of the store.
test('the inspector target starts at palette index 4', () => {
    expect(ui.getColorPickerIndex()).toBe(4);
    expect(ui.getColorPickerExtKey()).toBe('');
    expect(ui.getColorPickerOverrideApp()).toBe('');
});

beforeEach(() => {
    theme.reset();
    ui.closeColorPicker();
});

const swatchEl = (target: HTMLElement, idx: number) =>
    target.querySelector<HTMLElement>(`[data-swatch-idx="${idx}"]`)!;

test('closeColorPicker resets the target to index 4 and turns off the eyedropper', () => {
    ui.openOverrideColorPicker('kitty', 'background');
    ui.setEyedropperActive(true);
    ui.closeColorPicker();
    expect(ui.getColorPickerIndex()).toBe(4);
    expect(ui.getColorPickerOverrideApp()).toBe('');
    expect(ui.getColorPickerExtKey()).toBe('');
    expect(ui.getEyedropperActive()).toBe(false);
    expect(ui.getColorPickerOpen()).toBe(false);
});

test('the inspector shows color 4 and swatch 4 has the ring at the start', async () => {
    const palette = theme.getPalette();
    const grid = render(ColorPaletteGrid, {});
    const inspector = render(ColorPickerDialog, {});
    await settle();
    expect(swatchEl(grid.target, 4).getAttribute('aria-pressed')).toBe('true');
    expect(swatchEl(grid.target, 1).getAttribute('aria-pressed')).toBe('false');
    expect(inspector.target.textContent).toContain('color4');
    const hex = inspector.target.querySelector<HTMLInputElement>(
        '[data-color-hex-input]'
    )!;
    expect(hex.value.toLowerCase()).toBe(palette[4].toLowerCase());
});

test('AC-E.42: the inspector name equals the swatch name, with colorN below', async () => {
    const grid = render(ColorPaletteGrid, {});
    const inspector = render(ColorPickerDialog, {});
    await settle();
    for (const [idx, name] of [
        [4, 'Blue'],
        [0, 'Background'],
        [7, 'Foreground'],
    ] as const) {
        ui.openColorPicker(idx);
        await settle();
        const swatchName = swatchEl(grid.target, idx).getAttribute(
            'aria-label'
        );
        expect(swatchName).toContain(name);
        const text = inspector.target.textContent!.replace(/\s+/g, ' ');
        expect(text).toContain(`${name} color${idx}`);
        expect(text).not.toContain(`(${idx})`);
    }
});

test('a swatch click moves the inspector target', async () => {
    const grid = render(ColorPaletteGrid, {});
    const inspector = render(ColorPickerDialog, {});
    await settle();
    swatchEl(grid.target, 1).click();
    await settle();
    expect(ui.getColorPickerIndex()).toBe(1);
    expect(swatchEl(grid.target, 1).getAttribute('aria-pressed')).toBe('true');
    expect(swatchEl(grid.target, 4).getAttribute('aria-pressed')).toBe('false');
    expect(inspector.target.textContent).toContain('color1');
});

test('a click on a locked swatch selects it and the inspector shows Locked', async () => {
    theme.setLockedColor(2, true);
    const grid = render(ColorPaletteGrid, {});
    const inspector = render(ColorPickerDialog, {});
    await settle();
    swatchEl(grid.target, 2).click();
    await settle();
    expect(ui.getColorPickerIndex()).toBe(2);
    const lock = [...inspector.target.querySelectorAll('button')].find(b =>
        b.textContent?.includes('Locked')
    )!;
    expect(lock.getAttribute('aria-pressed')).toBe('true');
    const hex = inspector.target.querySelector<HTMLInputElement>(
        '[data-color-hex-input]'
    )!;
    expect(hex.disabled).toBe(true);
    // Unlock from the inspector.
    lock.click();
    await settle();
    expect(theme.getLockedColors()[2]).toBe(false);
    expect(hex.disabled).toBe(false);
});

test('Lock is a button with aria-pressed that reads Locked when on', async () => {
    const {target} = render(ColorPickerDialog, {});
    await settle();
    const find = (label: string) =>
        [...target.querySelectorAll('button')].find(
            b => b.textContent?.trim() === label
        );
    const lock = find('Lock')!;
    expect(lock.getAttribute('aria-pressed')).toBe('false');
    lock.click();
    await settle();
    expect(find('Locked')!.getAttribute('aria-pressed')).toBe('true');
    expect(theme.getLockedColors()[4]).toBe(true);
});

test('the inspector edits an extended color', async () => {
    const {target} = render(ColorPickerDialog, {});
    ui.openExtendedColorPicker('accent');
    await settle();
    const hex = target.querySelector<HTMLInputElement>(
        '[data-color-hex-input]'
    )!;
    hex.value = '#86A9FF';
    hex.dispatchEvent(new Event('input', {bubbles: true}));
    await settle();
    expect(theme.getExtendedColors()['accent']).toBe('#86A9FF');
});

test('the inspector edits an app override and Reset override returns to color 4', async () => {
    const {target} = render(ColorPickerDialog, {});
    ui.openOverrideColorPicker('kitty', 'background');
    await settle();
    const hex = target.querySelector<HTMLInputElement>(
        '[data-color-hex-input]'
    )!;
    hex.value = '#112233';
    hex.dispatchEvent(new Event('input', {bubbles: true}));
    await settle();
    expect(theme.getAppOverrides()['kitty']?.['background']).toBe('#112233');
    // The tools group is closed at the start.
    const more = [...target.querySelectorAll('button')].find(b =>
        b.textContent?.includes('More color tools')
    )!;
    expect(more.getAttribute('aria-expanded')).toBe('false');
    more.click();
    await settle();
    [...target.querySelectorAll('button')]
        .find(b => b.textContent?.trim() === 'Reset override')!
        .click();
    await settle();
    expect(theme.getAppOverrides()['kitty']?.['background']).toBeUndefined();
    expect(ui.getColorPickerIndex()).toBe(4);
    expect(ui.getColorPickerOverrideApp()).toBe('');
});

test('Contrast shows the ratio and the level, against color 0 for slots other than 0', async () => {
    theme.setPalette(
        ['#000000', ...Array(14).fill('#ffffff'), '#ffffff'],
        true
    );
    ui.openColorPicker(1);
    const {target} = render(ColorPickerDialog, {});
    await settle();
    const ratio = target.querySelector('[data-contrast-ratio]')!;
    expect(ratio.textContent).toBe('21.0 : 1');
    expect(target.querySelector('[data-contrast-level]')!.textContent).toBe(
        'AAA'
    );
    expect(target.textContent).toContain('On the background color');
    // F-4: the chip ink comes from the success-fg token, not a fixed color.
    const chip = target.querySelector('[data-contrast-level]')!;
    expect(chip.classList.contains('text-success-fg')).toBe(true);
    expect(chip.className).not.toContain('#111116');
    // Slot 0 is tested against the foreground, not bright white.
    theme.setColor(15, '#000000');
    ui.openColorPicker(0);
    await settle();
    expect(target.textContent).toContain('Contrast with the foreground color');
    expect(target.querySelector('[data-contrast-ratio]')!.textContent).toBe(
        '21.0 : 1'
    );
});

test('Shades shows 9 steps and a click applies the step', async () => {
    const {target} = render(ColorPickerDialog, {});
    await settle();
    const shades = [
        ...target.querySelectorAll<HTMLButtonElement>(
            'button[aria-label^="Use shade"]'
        ),
    ];
    expect(shades.length).toBe(9);
    const hex = shades[8].getAttribute('aria-label')!.replace('Use shade ', '');
    shades[8].click();
    flushSync();
    expect(theme.getPalette()[4].toLowerCase()).toBe(hex.toLowerCase());
});

test('AC-O.52: the inspector lists no app for any selection', async () => {
    // The store holds the 3 apps, so an app list would have data to show.
    expect(Object.keys(await loadTemplateColors())).toEqual([
        'kitty',
        'btop',
        'waybar',
    ]);
    const {target} = render(ColorPickerDialog, {});
    await settle();
    const selections: [() => void, string][] = [
        [() => ui.openColorPicker(0), 'color0'],
        [() => ui.openColorPicker(1), 'color1'],
        [() => ui.openExtendedColorPicker('accent'), 'accent'],
    ];
    for (const [select, marker] of selections) {
        select();
        await settle();
        const text = target.textContent!;
        expect(text.toLowerCase()).toContain(marker);
        for (const word of ['Used for', 'kitty', 'btop', 'waybar']) {
            expect(text).not.toContain(word);
        }
    }
});
