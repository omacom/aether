import {expect, test} from 'vitest';
import {bestInk, contrastRatio} from '../src/lib/utils/color';

test('F-4: bestInk picks the ink with the higher contrast and reaches 4.5:1 on usual fills', () => {
    const fills = [
        '#a6e3a1',
        '#f9e2af',
        '#16a34a',
        '#ca8a04',
        '#0b5d1e',
        '#7a5a00',
    ];
    for (const fill of fills) {
        const ink = bestInk(fill);
        const other = ink === '#111116' ? '#ffffff' : '#111116';
        expect(contrastRatio(fill, ink)).toBeGreaterThanOrEqual(
            contrastRatio(fill, other)
        );
        expect(contrastRatio(fill, ink)).toBeGreaterThanOrEqual(4.5);
    }
});

test('F-4: a dark fill gets white ink and a light fill gets dark ink', () => {
    expect(bestInk('#1a5c2a')).toBe('#ffffff');
    expect(bestInk('#f9e2af')).toBe('#111116');
});
