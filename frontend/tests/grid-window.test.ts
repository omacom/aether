import {expect, test} from 'vitest';
import {computeGridWindow} from '../src/lib/utils/grid-window';

const base = {
    containerWidth: 1000,
    containerHeight: 900,
    itemCount: 5000,
    minCardWidth: 240,
    gap: 14,
    padding: 20,
    metaRowHeight: 64,
    cardBorder: 1,
    bufferRows: 3,
};

test('5000 items at scrollTop 0 mount the first rows and a bottom spacer', () => {
    const w = computeGridWindow({...base, scrollTop: 0});
    // (960 + 14) / (240 + 14) = 3.8, so 3 columns.
    expect(w.columns).toBe(3);
    expect(w.visibleStart).toBe(0);
    expect(w.topSpacer).toBe(0);
    expect(w.visibleEnd).toBeGreaterThan(0);
    expect(w.visibleEnd).toBeLessThan(100);
    expect(w.visibleEnd % w.columns).toBe(0);
    const totalRows = Math.ceil(5000 / w.columns);
    const lastRow = w.visibleEnd / w.columns;
    expect(w.bottomSpacer).toBe((totalRows - lastRow) * w.rowHeight);
});

test('5000 items at the end of the scroll mount the last rows and a top spacer', () => {
    const first = computeGridWindow({...base, scrollTop: 0});
    const totalRows = Math.ceil(5000 / first.columns);
    const w = computeGridWindow({
        ...base,
        scrollTop: totalRows * first.rowHeight - base.containerHeight,
    });
    expect(w.visibleEnd).toBe(5000);
    expect(w.visibleStart).toBeGreaterThan(4800);
    expect(w.visibleEnd - w.visibleStart).toBeLessThan(100);
    expect(w.bottomSpacer).toBe(0);
    expect(w.topSpacer).toBe((w.visibleStart / w.columns) * w.rowHeight);
});

test('the spacers and the mounted rows add up to the full list height', () => {
    for (const scrollTop of [0, 12345, 99999]) {
        const w = computeGridWindow({...base, scrollTop});
        const rows = (w.visibleEnd - w.visibleStart) / w.columns;
        const totalRows = Math.ceil(5000 / w.columns);
        expect(w.topSpacer + rows * w.rowHeight + w.bottomSpacer).toBe(
            totalRows * w.rowHeight
        );
    }
});

test('a narrow container has 1 column, and 0 items mount nothing', () => {
    expect(
        computeGridWindow({...base, containerWidth: 100, scrollTop: 0}).columns
    ).toBe(1);
    const empty = computeGridWindow({...base, itemCount: 0, scrollTop: 0});
    expect(empty.visibleEnd).toBe(0);
    expect(empty.bottomSpacer).toBe(0);
});
