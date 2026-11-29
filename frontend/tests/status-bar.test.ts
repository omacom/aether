import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import IconThemePicker from '../src/lib/components/sidebar/IconThemePicker.svelte';
import StatusBar from '../src/lib/components/layout/StatusBar.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {setAppIncluded} from '../src/lib/stores/settings.svelte';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    GetTemplateColors: vi.fn().mockResolvedValue({
        alacritty: {},
        btop: {},
        kitty: {},
        waybar: {},
        hyprland: {},
        mako: {},
        wofi: {},
    }),
    ListInstalledIconThemes: vi
        .fn()
        .mockResolvedValue([
            {id: 'Papirus', name: 'Papirus Dark', origin: 'system'},
        ]),
}));
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyAvailable: () => false,
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));

// Colors 1 to 7 pass against '#0e1226' for 1, 2, 3, 4, 7 and fail for the
// 2 dark colors at slots 5 and 6.
const palette = [
    '#0e1226',
    '#f2557a',
    '#8ee07a',
    '#f5c451',
    '#5b8cff',
    '#2a2f55',
    '#1c2040',
    '#d9def0',
    ...Array(8).fill('#ffffff'),
];

beforeEach(() => {
    theme.reset();
});

const text = (target: HTMLElement) =>
    target.textContent?.replace(/\s+/g, ' ').trim() ?? '';

test('the AA item counts the text colors 1 to 7 with a ratio of 4.5 or more against color 0', async () => {
    theme.setPalette(palette, true);
    const {target} = render(StatusBar, {});
    await settle();
    expect(text(target)).toContain('5 of 7 text colors pass AA');
    expect(target.querySelector('.bg-warning')).not.toBeNull();
    expect(target.querySelector('.bg-success')).toBeNull();
});

test('the AA item shows a success dot when 7 colors pass', async () => {
    const all = [...palette];
    all[5] = '#5b8cff';
    all[6] = '#3fd6d0';
    theme.setPalette(all, true);
    const {target} = render(StatusBar, {});
    await settle();
    expect(text(target)).toContain('7 of 7 text colors pass AA');
    expect(target.querySelector('.bg-success')).not.toBeNull();
});

test('the override item uses the singular for 1 and the plural for 2, and hides for 0', async () => {
    theme.setPalette(palette, true);
    const {target} = render(StatusBar, {});
    await settle();
    expect(text(target)).not.toContain('override');
    theme.setAppOverride('kitty', 'background', '#111111');
    flushSync();
    expect(text(target)).toContain('1 app override');
    expect(text(target)).not.toContain('1 app overrides');
    theme.setAppOverride('kitty', 'foreground', '#eeeeee');
    flushSync();
    expect(text(target)).toContain('2 app overrides');
    theme.reset();
    flushSync();
    expect(text(target)).not.toContain('override');
});

test('the icon item reads the same summary as the Adjust tab control', async () => {
    const bar = render(StatusBar, {});
    const picker = render(IconThemePicker, {});
    await settle();
    // The text of the control button, with no label of its own.
    const control = () =>
        text(
            picker.target.querySelector<HTMLElement>(
                'button[aria-label^="Choose icon theme"]'
            )!
        );
    expect(text(bar.target)).toContain('Icons: Automatic · Yaru match');
    expect(control()).toBe('Automatic · Yaru match');
    theme.setIconTheme({mode: 'explicit', id: 'Papirus'});
    await settle();
    expect(text(bar.target)).toContain('Icons: Papirus Dark');
    expect(control()).toBe('Papirus Dark');
    theme.setIconTheme({mode: 'explicit', id: 'Gone'});
    await settle();
    expect(text(bar.target)).toContain('Icons: Gone · Missing');
    expect(control()).toBe('Gone · Missing');
});

test('the targets item lists the first 5 apps that are on, in strip order, and toggles the strip', async () => {
    for (const app of [
        'neovim',
        'zed',
        'vscode',
        'alacritty',
        'btop',
        'kitty',
        'waybar',
    ]) {
        setAppIncluded(app, true);
    }
    const {target} = render(StatusBar, {});
    await settle();
    const item = [...target.querySelectorAll('button')].find(b =>
        b.textContent?.includes('Targets:')
    )!;
    expect(item.textContent?.replace(/\s+/g, ' ').trim()).toBe(
        'Targets: Neovim, Zed, VS Code, Alacritty, Btop +2'
    );
    const before = ui.getTargetsVisible();
    item.click();
    flushSync();
    expect(ui.getTargetsVisible()).toBe(!before);
    ui.setTargetsVisible(before);
});

test('the right end shows the version', async () => {
    const {target} = render(StatusBar, {});
    await settle();
    expect(text(target).endsWith('vtest')).toBe(true);
});

const ALL_APPS = [
    'neovim',
    'zed',
    'vscode',
    'alacritty',
    'btop',
    'kitty',
    'waybar',
    'hyprland',
    'mako',
    'wofi',
];

test('the targets item reads `Targets` alone when no app is on', async () => {
    for (const app of ALL_APPS) setAppIncluded(app, false);
    const {target} = render(StatusBar, {});
    await settle();
    const item = [...target.querySelectorAll('button')].find(b =>
        b.textContent?.includes('Targets')
    )!;
    expect(item.textContent?.replace(/\s+/g, ' ').trim()).toBe('Targets');
    expect(text(target)).not.toContain('none');
});

test('the targets item does not show before the first load returns', async () => {
    for (const app of ALL_APPS) setAppIncluded(app, true);
    const {target} = render(StatusBar, {});
    expect(text(target)).not.toContain('Targets');
    await settle();
    expect(text(target)).toContain('Targets: ');
});
