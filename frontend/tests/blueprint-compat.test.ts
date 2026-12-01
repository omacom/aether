import {beforeEach, expect, test, vi} from 'vitest';
import {loadBlueprintIntoEditor} from '../src/lib/actions/blueprintActions';
import * as theme from '../src/lib/stores/theme.svelte';
import {
    BUILT_IN_LOOKS,
    applyLook,
    getCustomLooks,
    reloadCustomLooks,
} from '../src/lib/stores/looks.svelte';
import {DEFAULT_FILTERS, type Filters} from '../src/lib/utils/canvas-filters';
import type {Blueprint} from '../src/lib/types/theme';

vi.mock('../wailsjs/go/main/App', () => ({
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
}));

// The same file that main writes. The redesign adds no blueprint field.
const COLORS = Array.from(
    {length: 16},
    (_, i) => '#' + (i * 16 + 8).toString(16).padStart(2, '0').repeat(3)
);
const FROM_MAIN: Blueprint = {
    name: 'Old theme',
    timestamp: 1700000000000,
    palette: {
        colors: COLORS,
        wallpaper: '/home/u/w/a.jpg',
        wallpaperBlur: true,
        lightMode: false,
        lockedColors: [1, 4],
        extendedColors: {accent: '#112233'},
        additionalImages: ['/home/u/w/b.jpg'],
    },
    appOverrides: {btop: {main_bg: '#000000'}},
};

// The look list that main saves, with a custom look that has a curve.
const LOOKS_FROM_MAIN = [
    {name: 'Warm', values: {temperature: 40, saturation: 120}},
    {name: 'Curvy', values: {curvePoints: [[0.25, 0.1]], contrast: 115}},
];

// The look logic of main, copied from its FilterControls.svelte.
function applyPresetOnMain(current: Filters, values: Partial<Filters>) {
    const v = values;
    return {
        ...DEFAULT_FILTERS,
        ...v,
        cropX: v.cropX ?? current.cropX,
        cropY: v.cropY ?? current.cropY,
        cropW: v.cropW ?? current.cropW,
        cropH: v.cropH ?? current.cropH,
        resizeW: v.resizeW ?? current.resizeW,
        resizeH: v.resizeH ?? current.resizeH,
        rotate: v.rotate ?? current.rotate,
        flipH: v.flipH ?? current.flipH,
        flipV: v.flipV ?? current.flipV,
        curvePoints: v.curvePoints ?? current.curvePoints,
        strength: v.strength ?? current.strength,
    };
}

beforeEach(() => {
    localStorage.clear();
    theme.reset();
});

test('AC-G.11: a blueprint file from main loads with the same colors and settings', () => {
    loadBlueprintIntoEditor(FROM_MAIN, {navigate: false, toast: false});
    expect(theme.getPalette()).toEqual(COLORS);
    expect(theme.getWallpaperPath()).toBe('/home/u/w/a.jpg');
    expect(theme.getAdditionalImages()).toEqual(['/home/u/w/b.jpg']);
    expect(theme.getAppOverrides()).toEqual({btop: {main_bg: '#000000'}});
    expect(theme.getExtendedColors().accent).toBe('#112233');
    expect(theme.getLightMode()).toBe(false);
});

test('AC-G.11: each look from main applies the same filter values, with identity R, G and B curves', () => {
    localStorage.setItem(
        'aether.customPresets',
        JSON.stringify(LOOKS_FROM_MAIN)
    );
    reloadCustomLooks();
    const looks = [...BUILT_IN_LOOKS, ...getCustomLooks()];
    expect(looks.length).toBe(BUILT_IN_LOOKS.length + 2);
    for (const look of looks) {
        const applied = applyLook(DEFAULT_FILTERS, look);
        const expected = applyPresetOnMain(DEFAULT_FILTERS, look.values);
        // Every field that main knows has the main value.
        for (const key of Object.keys(expected) as (keyof Filters)[]) {
            expect(applied[key], `${look.name}: ${key}`).toEqual(expected[key]);
        }
        expect(applied.curvePointsR).toEqual([]);
        expect(applied.curvePointsG).toEqual([]);
        expect(applied.curvePointsB).toEqual([]);
    }
});
