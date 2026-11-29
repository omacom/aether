import {expect, test} from 'vitest';
import {
    ZOOM_STEPS,
    outputSize,
    zoomInTarget,
    zoomOutTarget,
} from '../src/lib/utils/zoom-steps';

test('the zoom steps are the fixed list of AC-I.20, up to 400 percent', () => {
    expect([...ZOOM_STEPS]).toEqual([25, 50, 75, 100, 150, 200, 300, 400]);
});

test('zoom in sets the next larger step and stops at 400 percent', () => {
    expect(zoomInTarget(38)).toBe(50);
    expect(zoomInTarget(50)).toBe(75);
    expect(zoomInTarget(100)).toBe(150);
    expect(zoomInTarget(300)).toBe(400);
    expect(zoomInTarget(400)).toBeNull();
});

test('zoom in from a fit size above 100 percent skips the steps below it', () => {
    expect(zoomInTarget(120)).toBe(150);
});

test('zoom out sets the next smaller step', () => {
    expect(zoomOutTarget(400, 38)).toBe(300);
    expect(zoomOutTarget(150, 38)).toBe(100);
    expect(zoomOutTarget(75, 38)).toBe(50);
});

test('zoom out sets the fit size when the next smaller step is below it', () => {
    expect(zoomOutTarget(50, 38)).toBe(38);
    expect(zoomOutTarget(50, 40)).toBe(40);
    expect(zoomOutTarget(25, 20)).toBe(20);
});

test('zoom out is disabled at the fit size', () => {
    expect(zoomOutTarget(38, 38)).toBeNull();
    expect(zoomOutTarget(38.004, 38)).toBeNull();
});

test('stepping out from 400 percent visits each step, then the fit size', () => {
    const visited: number[] = [];
    let current = 400;
    for (let next = zoomOutTarget(current, 38); next !== null; ) {
        visited.push(next);
        current = next;
        next = zoomOutTarget(current, 38);
    }
    expect(visited).toEqual([300, 200, 150, 100, 75, 50, 38]);
});

test('the output size follows the crop, the resize and the rotation', () => {
    const none = {cropW: 1, cropH: 1, resizeW: 0, resizeH: 0, rotate: 0};
    expect(outputSize(none, 2560, 1440)).toEqual({width: 2560, height: 1440});
    expect(outputSize({...none, cropW: 0.5, cropH: 0.5}, 2560, 1440)).toEqual({
        width: 1280,
        height: 720,
    });
    expect(outputSize({...none, resizeW: 1000}, 2560, 1440)).toEqual({
        width: 1000,
        height: 563,
    });
    expect(outputSize({...none, rotate: 90}, 2560, 1440)).toEqual({
        width: 1440,
        height: 2560,
    });
});
