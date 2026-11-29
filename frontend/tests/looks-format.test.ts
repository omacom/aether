import {beforeEach, expect, test} from 'vitest';
import {
    applyLook,
    deleteCustomLook,
    exportCustomLooksJson,
    getCustomLooks,
    importCustomLooksJson,
    reloadCustomLooks,
    saveCustomLook,
} from '../src/lib/stores/looks.svelte';
import {DEFAULT_FILTERS} from '../src/lib/utils/canvas-filters';
import {STORAGE_KEYS} from '../src/lib/constants/storage';

const R_CURVE: [number, number][] = [[0.5, 0.42]];

beforeEach(() => {
    localStorage.clear();
    reloadCustomLooks();
});

test('AC-I.29: a look with an R curve exports, imports and applies the same R curve', () => {
    expect(
        saveCustomLook('Teal grade', {
            ...DEFAULT_FILTERS,
            contrast: 120,
            curvePointsR: R_CURVE,
        })
    ).toBe(true);
    const exported = exportCustomLooksJson();
    expect(JSON.parse(exported)).toEqual([
        {
            name: 'Teal grade',
            values: {contrast: 120, curvePointsR: R_CURVE},
        },
    ]);

    deleteCustomLook('Teal grade');
    expect(getCustomLooks()).toHaveLength(0);
    expect(importCustomLooksJson(exported)).toBe(1);

    const applied = applyLook(DEFAULT_FILTERS, getCustomLooks()[0]);
    expect(applied.curvePointsR).toEqual(R_CURVE);
    expect(applied.curvePointsG).toEqual([]);
    expect(applied.curvePointsB).toEqual([]);
    expect(applied.contrast).toBe(120);
});

test('a look saves a channel curve only when it is not empty', () => {
    saveCustomLook('Plain', {...DEFAULT_FILTERS, contrast: 110});
    const values = getCustomLooks()[0].values as Record<string, unknown>;
    expect(Object.keys(values)).toEqual(['contrast']);
});

test('AC-I.29: a look file from main imports, and the R, G and B curves are identity', () => {
    const fromMain = JSON.stringify([
        {name: 'Old look', values: {contrast: 130, curvePoints: [[0.3, 0.2]]}},
    ]);
    expect(importCustomLooksJson(fromMain)).toBe(1);
    const applied = applyLook(DEFAULT_FILTERS, getCustomLooks()[0]);
    expect(applied.curvePoints).toEqual([[0.3, 0.2]]);
    expect(applied.curvePointsR).toEqual([]);
    expect(applied.curvePointsG).toEqual([]);
    expect(applied.curvePointsB).toEqual([]);
});

test('a look without channel curves keeps the current channel curves, as curvePoints does', () => {
    const current = {...DEFAULT_FILTERS, curvePointsB: R_CURVE};
    const applied = applyLook(current, {
        name: 'Old look',
        values: {contrast: 130},
    });
    expect(applied.curvePointsB).toEqual(R_CURVE);
});

test('a channel curve that is not a list of points is ignored', () => {
    const applied = applyLook(DEFAULT_FILTERS, {
        name: 'Bad',
        values: {
            curvePointsR: 'x',
            curvePointsG: [['a', 1]],
            curvePointsB: [[0.5]],
        } as never,
    });
    expect(applied.curvePointsR).toEqual([]);
    expect(applied.curvePointsG).toEqual([]);
    expect(applied.curvePointsB).toEqual([]);
});

test('the storage key and the list shape do not change', () => {
    expect(STORAGE_KEYS.customPresets).toBe('aether.customPresets');
    saveCustomLook('A', {...DEFAULT_FILTERS, curvePointsG: R_CURVE});
    const stored = JSON.parse(
        localStorage.getItem('aether.customPresets') ?? 'null'
    );
    expect(stored).toEqual([{name: 'A', values: {curvePointsG: R_CURVE}}]);
});
