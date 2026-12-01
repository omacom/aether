import type {Filters} from './canvas-filters';

// Fixed zoom steps of the Edit image page, in percent of the full size.
export const ZOOM_STEPS = [25, 50, 75, 100, 150, 200, 300, 400] as const;
export const ZOOM_MAX = ZOOM_STEPS[ZOOM_STEPS.length - 1];

const EPSILON = 0.01;

/**
 * The next larger step above `current`, or null at the largest step.
 * `current` and the result are percent values.
 */
export function zoomInTarget(current: number): number | null {
    if (current >= ZOOM_MAX - EPSILON) return null;
    for (const step of ZOOM_STEPS) {
        if (step > current + EPSILON) return step;
    }
    return null;
}

/**
 * The next smaller step below `current`. When that step is smaller than the
 * fit size, or no smaller step exists, the target is the fit size. Returns
 * null at the fit size, where zoom out is disabled.
 */
export function zoomOutTarget(current: number, fit: number): number | null {
    if (current <= fit + EPSILON) return null;
    let target = fit;
    for (const step of ZOOM_STEPS) {
        if (step < current - EPSILON && step > target) target = step;
    }
    return target;
}

/** The size of the image that the filters produce, before any preview cap. */
export function outputSize(
    f: Pick<Filters, 'cropW' | 'cropH' | 'resizeW' | 'resizeH' | 'rotate'>,
    naturalWidth: number,
    naturalHeight: number
): {width: number; height: number} {
    const srcW = Math.max(1, Math.round(f.cropW * naturalWidth));
    const srcH = Math.max(1, Math.round(f.cropH * naturalHeight));
    let w = srcW;
    let h = srcH;
    if (f.resizeW > 0 && f.resizeH > 0) {
        w = f.resizeW;
        h = f.resizeH;
    } else if (f.resizeW > 0) {
        w = f.resizeW;
        h = Math.round(srcH * (w / srcW));
    } else if (f.resizeH > 0) {
        h = f.resizeH;
        w = Math.round(srcW * (h / srcH));
    }
    const rot = ((f.rotate % 360) + 360) % 360;
    return rot === 90 || rot === 270
        ? {width: h, height: w}
        : {width: w, height: h};
}
