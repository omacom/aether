import {getIsExtracting} from '$lib/stores/theme.svelte';

// One serial queue runs the preview extractions that the user does not start.
// Only 1 job runs at a time. No job starts while a main extraction runs. A
// result stays for the session, so the same key never runs twice.

export type PreviewPriority = 'high' | 'normal';

interface Job {
    key: string;
    run: () => Promise<unknown>;
}

const RECHECK_MS = 150;

// undefined: not done. null: failed.
// The store assigns a new object for each result, so the record is not deep.
let results = $state.raw<Record<string, unknown>>({});
let queue: Job[] = [];
// The keys in `queue`. A set keeps the check fast when a hue scan adds 1000s of jobs.
let queued = new Set<string>();
// How many callers want each waiting job. A job drops when the last caller cancels.
let interest = new Map<string, number>();
let running: string | null = null;
let working = false;

function sleep(ms: number): Promise<void> {
    return new Promise(resolve => setTimeout(resolve, ms));
}

async function work(): Promise<void> {
    if (working) return;
    working = true;
    try {
        while (queue.length > 0) {
            // A main extraction has the CPU first.
            while (getIsExtracting()) await sleep(RECHECK_MS);
            // A cancel can empty the queue while the loop waits.
            const job = queue.shift();
            if (!job) break;
            queued.delete(job.key);
            interest.delete(job.key);
            running = job.key;
            let value: unknown;
            try {
                value = await job.run();
            } catch (err) {
                console.warn(`Preview failed for ${job.key}:`, err);
                value = null;
            }
            running = null;
            results = {...results, [job.key]: value ?? null};
        }
    } finally {
        working = false;
    }
}

export function requestPreview<T>(
    key: string,
    run: () => Promise<T>,
    opts: {priority?: PreviewPriority} = {}
): void {
    if (key in results || running === key) return;
    if (queued.has(key)) {
        interest.set(key, (interest.get(key) ?? 1) + 1);
        // A caller that needs the result now moves the waiting job to the front.
        if (opts.priority === 'high') {
            const index = queue.findIndex(j => j.key === key);
            if (index > 0) queue.unshift(...queue.splice(index, 1));
        }
        return;
    }
    const job: Job = {key, run};
    queued.add(key);
    interest.set(key, 1);
    if (opts.priority === 'high') queue.unshift(job);
    else queue.push(job);
    void work();
}

// Drops a job that waits when no other caller wants it. A job that runs
// completes and stores its result.
export function cancelPreview(key: string): void {
    cancelPreviews([key]);
}

// Drops many jobs with 1 pass over the queue.
export function cancelPreviews(keys: Iterable<string>): void {
    const drop = new Set<string>();
    for (const key of keys) {
        if (!queued.has(key)) continue;
        const left = (interest.get(key) ?? 1) - 1;
        if (left > 0) interest.set(key, left);
        else drop.add(key);
    }
    if (drop.size === 0) return;
    queue = queue.filter(j => !drop.has(j.key));
    for (const key of drop) {
        queued.delete(key);
        interest.delete(key);
    }
}

// Removes a failed result, so the next request runs the job again. A result
// that holds a value stays.
export function clearFailedPreview(key: string): void {
    if (results[key] !== null || !(key in results)) return;
    const {[key]: _removed, ...rest} = results;
    results = rest;
}

export function getPreview<T>(key: string): T | null | undefined {
    return results[key] as T | null | undefined;
}

export function resetPreviews(): void {
    results = {};
    queue = [];
    queued = new Set();
    interest = new Map();
}
