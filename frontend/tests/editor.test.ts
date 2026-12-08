import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {flushSync} from 'svelte';
import {button, render} from './setup';
import fixtures from './fixtures/go-shift-audit.json';

vi.mock('../wailsjs/go/main/App', () => ({
    SyncEditorState: vi.fn(async () => ({dirty: true})),
    ApplyPreview: vi.fn(async () => {}),
    FixContrastColors: vi.fn(),
    OpenTheme: vi.fn(),
    OpenThemeDialog: vi.fn(),
    RevertPreview: vi.fn(),
    SaveTheme: vi.fn(),
    ReadImageAsDataURL: vi.fn(async () => ''),
    PickWallpaperDialog: vi.fn(async () => '/home/me/Pictures/new.png'),
    GetThumbnail: vi.fn(async () => 'data:image/jpeg;base64,AAAA'),
    ListThemes: vi.fn(async () => []),
    GetDominantColors: vi.fn(async () => [
        {hex: '#AA3311', weight: 60},
        {hex: '#112233', weight: 40},
    ]),
    ExtractPalette: vi.fn(async () => ({background: '#101010', foreground: '#eeeeee', accent: '#ff8800'})),
    ListOverrideApps: vi.fn(async () => [
        {id: 'kitty', label: 'Kitty', file: 'kitty.conf', keys: ['background', 'accent']},
        {id: 'neovim', label: 'Neovim', file: 'neovim.lua', keys: ['background']},
    ]),
}));

import * as App from '../wailsjs/go/main/App';
import LeftPanel from '$lib/components/sidebar/LeftPanel.svelte';
import VariantBar from '$lib/components/editor/VariantBar.svelte';
import SemanticColors from '$lib/components/editor/SemanticColors.svelte';
import {
    applyBackendSnapshot,
    getActiveVariant,
    getAppOverrides,
    getColors,
    getLockedKeys,
    getShift,
    getShifts,
    getVariants,
    pinVariant,
    startEditorSync,
    undo,
    updateShift,
} from '$lib/stores/editor.svelte';
import {
    getActiveGroup,
    getSelectedKey,
    setActiveGroup,
    setPadPlane,
    setSelectedKey,
} from '$lib/stores/ui.svelte';

const [cream, snooze] = fixtures as unknown as {name: string; colors: Record<string, string>}[];

function snapshot() {
    return {
        themeName: 'heavy-cream',
        themeDir: '/themes/heavy-cream',
        colorsPath: '/themes/heavy-cream/colors.toml',
        isWritable: true,
        isOmarchyTheme: true,
        mode: 'light',
        baseColors: {...cream.colors},
        colors: {...cream.colors},
        explicitKeys: Object.keys(cream.colors),
        nativeColors: {},
        shifts: {},
        lockedKeys: {},
        wallpapers: [],
        activeWallpaper: '',
        variants: [
            {name: 'Original', mode: 'light', colors: {...cream.colors}},
            {name: 'W1', description: 'Infrared', mode: 'dark', colors: {...snooze.colors}},
        ],
        activeVariant: 'Original',
        dirty: false,
    };
}

function pointer(el: Element, type: string, x: number, y: number) {
    const e = new MouseEvent(type, {bubbles: true, clientX: x, clientY: y, button: 0});
    Object.defineProperty(e, 'pointerId', {value: 1});
    el.dispatchEvent(e);
    flushSync();
}

function pad(target: HTMLElement) {
    const el = target.querySelector<HTMLElement>('[role="slider"]')!;
    el.getBoundingClientRect = () => ({left: 0, top: 0, width: 200, height: 100, right: 200, bottom: 100, x: 0, y: 0, toJSON() {}});
    return el;
}

beforeEach(() => {
    applyBackendSnapshot(snapshot(), {resetHistory: true});
    setActiveGroup('all');
    setPadPlane('tone');
    setSelectedKey('background');
});

afterEach(() => {
    vi.mocked(App.SyncEditorState).mockClear();
});

describe('DriftPad and group scope', () => {
    it('switches scope and drags only the active group', () => {
        const {target} = render(LeftPanel, {});
        const chip = target.querySelector<HTMLButtonElement>('[data-group="surfaces"]')!;
        chip.click();
        flushSync();
        expect(getActiveGroup()).toBe('surfaces');
        expect(chip.getAttribute('aria-checked')).toBe('true');

        const el = pad(target);
        pointer(el, 'pointerdown', 200, 0);
        pointer(el, 'pointerup', 200, 0);

        const s = getShift('surfaces');
        expect(s.chromaScale).toBe(1);
        expect(s.lightness).toBe(0.25);
        expect(getShift('all').lightness).toBe(0);
        expect(getColors().background).not.toBe(cream.colors.background);
        expect(getColors().foreground).toBe(cream.colors.foreground);
        expect(target.querySelector('[data-group="surfaces"] [data-part="shift-dot"]')).not.toBeNull();
        expect(target.querySelector('[data-group="all"] [data-part="shift-dot"]')).toBeNull();
        expect(getActiveVariant()).toBe('');
    });

    it('tint plane writes OKLab a/b and double-click resets the plane', () => {
        setPadPlane('tint');
        setActiveGroup('ansi');
        const {target} = render(LeftPanel, {});
        const el = pad(target);
        pointer(el, 'pointerdown', 150, 25);
        pointer(el, 'pointermove', 0, 100);
        pointer(el, 'pointerup', 0, 100);
        expect(getShift('ansi').shiftA).toBeCloseTo(-0.12);
        expect(getShift('ansi').shiftB).toBeCloseTo(-0.12);
        expect(target.querySelector('[data-part="readout"]')!.textContent).toContain('a −0.120');

        el.dispatchEvent(new MouseEvent('dblclick', {bubbles: true}));
        flushSync();
        expect(getShifts().ansi).toBeUndefined();
    });

    it('records a single undo step per drag and bakes cleanly', () => {
        const {target} = render(LeftPanel, {});
        const el = pad(target);
        pointer(el, 'pointerdown', 50, 50);
        pointer(el, 'pointermove', 60, 40);
        pointer(el, 'pointermove', 70, 30);
        pointer(el, 'pointerup', 70, 30);
        const shifted = {...getColors()};
        expect(getShifts().all).toBeDefined();

        button(target, 'Bake').click();
        flushSync();
        expect(getShifts()).toEqual({});
        expect(getColors()).toEqual(shifted);

        undo();
        expect(getShifts().all).toBeDefined();
        undo();
        expect(getShifts()).toEqual({});
        expect(getColors()).toEqual(cream.colors);
    });
});

describe('VariantBar', () => {
    it('selects a pushed variant and pins the current palette', () => {
        const {target} = render(VariantBar, {});
        const w1 = target.querySelector<HTMLButtonElement>('[data-variant="W1"]')!;
        expect(w1.title).toBe('Infrared');
        w1.click();
        flushSync();
        expect(getActiveVariant()).toBe('W1');
        expect(getColors().background).toBe(snooze.colors.background);
        expect(w1.getAttribute('aria-pressed')).toBe('true');

        button(target, 'Pin').click();
        flushSync();
        expect(getVariants().map(v => v.name)).toEqual(['Original', 'W1', 'V1']);
        expect(getActiveVariant()).toBe('V1');
        expect(pinVariant()).toBe('V2');

        undo();
        expect(getActiveVariant()).toBe('Original');
        expect(getColors().background).toBe(cream.colors.background);
    });

    it('removes non-original variants only', () => {
        const {target} = render(VariantBar, {});
        expect(target.querySelector('[aria-label="Remove Original"]')).toBeNull();
        target.querySelector<HTMLButtonElement>('[aria-label="Remove W1"]')!.click();
        flushSync();
        expect(getVariants().map(v => v.name)).toEqual(['Original']);
    });
});

describe('SemanticColors', () => {
    it('selects swatches, group labels, and locks through the context menu', () => {
        const {target} = render(SemanticColors, {});
        const red = target.querySelector<HTMLButtonElement>('[data-key="red"]')!;
        red.click();
        flushSync();
        expect(getSelectedKey()).toBe('red');
        expect(red.getAttribute('aria-pressed')).toBe('true');

        target.querySelector<HTMLButtonElement>('[data-group-label="ansi"]')!.click();
        flushSync();
        expect(getActiveGroup()).toBe('ansi');

        red.dispatchEvent(new MouseEvent('contextmenu', {bubbles: true, clientX: 10, clientY: 10}));
        flushSync();
        button(document.body, 'Lock').click();
        flushSync();
        expect(getLockedKeys().red).toBe(true);
        expect(red.querySelector('[data-part="lock"]')).not.toBeNull();

        updateShift('ansi', {hueShift: 90});
        expect(getColors().red).toBe(cream.colors.red);
        expect(getColors().green).not.toBe(cream.colors.green);
    });

    it('flags low-contrast keys', () => {
        applyBackendSnapshot({...snapshot(), baseColors: {...cream.colors, muted: '#eedcb5'}});
        const {target} = render(SemanticColors, {});
        expect(target.querySelector('[data-key="muted"] [data-part="low-contrast"]')).not.toBeNull();
        expect(target.querySelector('[data-key="foreground"] [data-part="low-contrast"]')).toBeNull();
    });
});

describe('backend sync', () => {
    it('does not echo backend snapshots but syncs local edits', async () => {
        vi.useFakeTimers();
        const stop = startEditorSync();
        flushSync();
        await vi.advanceTimersByTimeAsync(400);
        expect(App.SyncEditorState).not.toHaveBeenCalled();

        applyBackendSnapshot({...snapshot(), activeVariant: 'W1'}, {recordHistory: true});
        flushSync();
        await vi.advanceTimersByTimeAsync(400);
        expect(App.SyncEditorState).not.toHaveBeenCalled();

        updateShift('text', {lightness: 0.05});
        flushSync();
        await vi.advanceTimersByTimeAsync(100);
        updateShift('text', {lightness: 0.06});
        flushSync();
        await vi.advanceTimersByTimeAsync(400);
        expect(App.SyncEditorState).toHaveBeenCalledTimes(1);
        const req = vi.mocked(App.SyncEditorState).mock.calls[0][0];
        expect(req.shifts.text.lightness).toBe(0.06);
        expect(req.colors.foreground).toBe(getColors().foreground);
        stop();
    });
});

describe('Inspector color picker', () => {
    it('opens from the swatch and drags to a new color in one undo step', async () => {
        const {default: Inspector} = await import('$lib/components/color-picker/ColorPickerDialog.svelte');
        const {target} = render(Inspector, {});
        expect(target.querySelector('[data-hsv-picker]')).toBeNull();

        target.querySelector<HTMLButtonElement>('[data-inspector-swatch]')!.click();
        flushSync();
        const picker = target.querySelector<HTMLElement>('[data-hsv-picker]')!;
        expect(picker).not.toBeNull();

        const area = pad(picker);
        pointer(area, 'pointerdown', 200, 0);
        pointer(area, 'pointermove', 100, 50);
        pointer(area, 'pointerup', 100, 50);
        const {hexToHsv} = await import('$lib/utils/color');
        const hsv = hexToHsv(getColors().background);
        expect(hsv.s).toBeCloseTo(50, 0);
        expect(hsv.v).toBeCloseTo(50, 0);

        undo();
        expect(getColors().background).toBe(cream.colors.background);
    });

    it('round-trips hex through HSV', async () => {
        const {hexToHsv, hsvToHex} = await import('$lib/utils/color');
        for (const hex of ['#f5e2b9', '#150b0b', '#c2a08e', '#000000', '#ffffff', '#3366cc']) {
            const {h, s, v} = hexToHsv(hex);
            expect(hsvToHex(h, s, v)).toBe(hex);
        }
    });
});

describe('Inspector extras', () => {
    it('applies a harmony color and records it as recent', async () => {
        vi.useFakeTimers();
        try {
            const {default: Inspector} = await import('$lib/components/color-picker/ColorPickerDialog.svelte');
            const {getRecentColors} = await import('$lib/stores/recentColors.svelte');
            const {target} = render(Inspector, {});
            const comp = [...target.querySelectorAll<HTMLButtonElement>('[data-inspector-harmony] button')].find(b => b.textContent?.includes('Comp'))!;
            comp.click();
            flushSync();
            const applied = getColors().background;
            expect(applied).not.toBe(cream.colors.background);
            vi.advanceTimersByTime(700);
            flushSync();
            expect(getRecentColors()[0]).toBe(applied);
            expect(target.querySelector('[data-inspector-recent] button')).not.toBeNull();
        } finally {
            vi.useRealTimers();
        }
    });
});

describe('Wallpaper colors', () => {
    async function mount() {
        const {setActiveWallpaper} = await import('$lib/stores/editor.svelte');
        setActiveWallpaper('/themes/heavy-cream/backgrounds/latte.jpg');
        const {default: Panel} = await import('$lib/components/sidebar/WallpaperColors.svelte');
        const view = render(Panel, {});
        await vi.waitFor(() => expect(view.target.querySelectorAll('[data-dominant]').length).toBe(2));
        return view;
    }

    it('sets the selected key from a dominant color', async () => {
        setSelectedKey('accent');
        const {target} = await mount();
        target.querySelector<HTMLButtonElement>('[data-dominant]')!.click();
        flushSync();
        expect(getColors().accent).toBe('#aa3311');
        undo();
        expect(getColors().accent).toBe(cream.colors.accent);
    });

    it('extracts a palette into a new selected variant', async () => {
        const {target} = await mount();
        target.querySelector<HTMLButtonElement>('[data-extract]')!.click();
        await vi.waitFor(() => expect(getActiveVariant()).toBe('Wall · Normal'));
        expect(App.ExtractPalette).toHaveBeenCalledWith('/themes/heavy-cream/backgrounds/latte.jpg', 'normal', true);
        expect(getColors().background).toBe('#101010');
        expect(getVariants().map(v => v.name)).toContain('Wall · Normal');
    });
});

describe('Wallpaper picker', () => {
    it('switches wallpaper from a thumbnail and browses for any image', async () => {
        const {getActiveWallpaper, setActiveWallpaper} = await import('$lib/stores/editor.svelte');
        setActiveWallpaper('/themes/heavy-cream/backgrounds/a.jpg');
        setActiveWallpaper('/themes/heavy-cream/backgrounds/b.jpg');
        const {default: Panel} = await import('$lib/components/sidebar/WallpaperColors.svelte');
        const {target} = render(Panel, {});
        const thumb = target.querySelector<HTMLButtonElement>('[data-wallpaper="/themes/heavy-cream/backgrounds/a.jpg"]')!;
        thumb.click();
        flushSync();
        expect(getActiveWallpaper()).toBe('/themes/heavy-cream/backgrounds/a.jpg');
        expect(thumb.getAttribute('aria-checked')).toBe('true');

        target.querySelector<HTMLButtonElement>('[data-part="browse-wallpaper"]')!.click();
        await vi.waitFor(() => expect(getActiveWallpaper()).toBe('/home/me/Pictures/new.png'));
        flushSync();
        expect(target.querySelector('[data-wallpaper="/home/me/Pictures/new.png"]')).not.toBeNull();
    });
});

describe('App overrides', () => {
    async function mount(handWritten: string[] = []) {
        applyBackendSnapshot({...snapshot(), handWrittenApps: handWritten}, {resetHistory: true});
        const {default: Panel} = await import('$lib/components/editor/AppOverrides.svelte');
        const view = render(Panel, {});
        await vi.waitFor(() => expect(view.target.querySelector('[data-app="kitty"]')).not.toBeNull());
        flushSync();
        return view;
    }

    it('overrides one app color without touching the palette, with undo', async () => {
        const {target} = await mount();
        target.querySelector<HTMLButtonElement>('[data-override-key="accent"]')!.click();
        flushSync();
        const input = target.querySelector<HTMLInputElement>('[aria-label="Override hex"]')!;
        input.value = '#00ff00';
        input.dispatchEvent(new Event('input', {bubbles: true}));
        flushSync();
        expect(getAppOverrides()).toEqual({kitty: {accent: '#00ff00'}});
        expect(getColors().accent).toBe(cream.colors.accent);
        expect(target.querySelector('[data-override-key="accent"] [data-part="overridden"]')).not.toBeNull();

        target.querySelector<HTMLButtonElement>('[data-part="reset-key"]')!.click();
        flushSync();
        expect(getAppOverrides()).toEqual({});
        undo();
        expect(getAppOverrides()).toEqual({kitty: {accent: '#00ff00'}});
    });

    it('blocks apps whose file the theme ships by hand', async () => {
        const {target} = await mount(['neovim']);
        target.querySelector<HTMLButtonElement>('[data-app="neovim"]')!.click();
        flushSync();
        expect(target.querySelector('[data-part="hand-written"]')).not.toBeNull();
        expect(target.querySelector('[data-override-key]')).toBeNull();
    });

    it('sends overrides with the editor sync', async () => {
        const {setAppOverride} = await import('$lib/stores/editor.svelte');
        const stop = startEditorSync();
        try {
            setAppOverride('kitty', 'background', '#123456');
            await vi.waitFor(() => expect(App.SyncEditorState).toHaveBeenCalled());
            const req = vi.mocked(App.SyncEditorState).mock.calls.at(-1)![0];
            expect(req.appOverrides).toEqual({kitty: {background: '#123456'}});
        } finally {
            stop();
        }
    });
});

describe('HsvPicker with grey colors', () => {
    it('follows an outside change to white or black without a reactive loop', async () => {
        const {setColor} = await import('$lib/stores/editor.svelte');
        const {default: Inspector} = await import('$lib/components/color-picker/ColorPickerDialog.svelte');
        const {target} = render(Inspector, {});
        target.querySelector<HTMLButtonElement>('[data-inspector-swatch]')!.click();
        flushSync();
        for (const hex of ['#ffffff', '#000000', '#808080', '#336699']) {
            setColor('background', hex);
            expect(() => flushSync()).not.toThrow();
        }
        const area = pad(target.querySelector<HTMLElement>('[data-hsv-picker]')!);
        pointer(area, 'pointerdown', 0, 0);
        pointer(area, 'pointerup', 0, 0);
        expect(getColors().background).toBe('#ffffff');
    });
});
