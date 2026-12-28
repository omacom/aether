import {afterEach, beforeEach, expect, test, vi} from 'vitest';
import * as theme from '../src/lib/stores/theme.svelte';
import {
    requestPreview,
    cancelPreview,
    getPreview,
    resetPreviews,
} from '../src/lib/stores/previews.svelte';

// The real runtime starts a timer that can fire after jsdom is gone.
vi.mock('@wailsio/runtime', () => ({Events: {On: () => () => {}}}));

beforeEach(() => {
    vi.useFakeTimers();
    theme.reset();
    resetPreviews();
});

afterEach(() => {
    vi.useRealTimers();
});

function job<T>(value: T) {
    let resolve!: () => void;
    const gate = new Promise<void>(r => (resolve = r));
    const run = vi.fn(async () => {
        await gate;
        return value;
    });
    return {run, finish: resolve};
}

test('AC-G.12: no preview starts during a main extraction and no 2 overlap', async () => {
    theme.setIsExtracting(true);
    const jobs = Array.from({length: 5}, (_, i) => job(`v${i}`));
    jobs.forEach((j, i) => requestPreview(`k${i}`, j.run));

    await vi.advanceTimersByTimeAsync(1000);
    expect(jobs.every(j => j.run.mock.calls.length === 0)).toBe(true);

    theme.setIsExtracting(false);
    await vi.advanceTimersByTimeAsync(200);
    expect(jobs[0].run).toHaveBeenCalledTimes(1);
    // Only the first job runs. The others wait for it.
    expect(jobs.slice(1).every(j => j.run.mock.calls.length === 0)).toBe(true);

    for (let i = 0; i < 5; i++) {
        jobs[i].finish();
        await vi.advanceTimersByTimeAsync(0);
        const started = jobs.filter(j => j.run.mock.calls.length > 0).length;
        expect(started).toBe(Math.min(i + 2, 5));
    }
    expect(getPreview('k4')).toBe('v4');
});

test('a second request with the same key makes no new call', async () => {
    const a = job('x');
    requestPreview('same', a.run);
    requestPreview('same', a.run);
    a.finish();
    await vi.advanceTimersByTimeAsync(0);
    requestPreview('same', a.run);
    await vi.advanceTimersByTimeAsync(0);
    expect(a.run).toHaveBeenCalledTimes(1);
    expect(getPreview('same')).toBe('x');
});

test('a high priority job goes to the front of the waiting jobs', async () => {
    theme.setIsExtracting(true);
    const order: string[] = [];
    const make = (k: string) => async () => {
        order.push(k);
        return k;
    };
    requestPreview('a', make('a'));
    requestPreview('b', make('b'));
    requestPreview('c', make('c'), {priority: 'high'});
    theme.setIsExtracting(false);
    await vi.advanceTimersByTimeAsync(200);
    expect(order).toEqual(['c', 'a', 'b']);
});

test('cancelPreview drops a waiting job and keeps a running one', async () => {
    const running = job('r');
    const waiting = job('w');
    requestPreview('running', running.run);
    requestPreview('waiting', waiting.run);
    await vi.advanceTimersByTimeAsync(0);
    cancelPreview('running');
    cancelPreview('waiting');
    running.finish();
    await vi.advanceTimersByTimeAsync(200);
    expect(getPreview('running')).toBe('r');
    expect(waiting.run).not.toHaveBeenCalled();
    expect(getPreview('waiting')).toBeUndefined();
});

test('a failure stores null, warns and does not run the job again', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const run = vi.fn().mockRejectedValue(new Error('boom'));
    requestPreview('bad', run);
    await vi.advanceTimersByTimeAsync(0);
    expect(getPreview('bad')).toBeNull();
    expect(warn).toHaveBeenCalled();
    requestPreview('bad', run);
    await vi.advanceTimersByTimeAsync(0);
    expect(run).toHaveBeenCalledTimes(1);
    warn.mockRestore();
});

test('a job that 2 callers want drops only when both cancel, and a high request moves it to the front', async () => {
    theme.setIsExtracting(true);
    const order: string[] = [];
    const make = (k: string) => async () => {
        order.push(k);
        return k;
    };
    requestPreview('a', make('a'));
    requestPreview('shared', make('shared'));
    requestPreview('b', make('b'));
    // The card and the details panel ask for the same key.
    requestPreview('shared', make('shared'), {priority: 'high'});
    cancelPreview('shared');
    theme.setIsExtracting(false);
    await vi.advanceTimersByTimeAsync(200);
    expect(order).toEqual(['shared', 'a', 'b']);

    theme.setIsExtracting(true);
    requestPreview('x', make('x'));
    requestPreview('x', make('x'));
    cancelPreview('x');
    cancelPreview('x');
    theme.setIsExtracting(false);
    await vi.advanceTimersByTimeAsync(200);
    expect(order).not.toContain('x');
});
