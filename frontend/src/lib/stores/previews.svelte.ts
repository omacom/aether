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
let results = $state<Record<string, unknown>>({});
let queue: Job[] = [];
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
    if (queue.some(j => j.key === key)) return;
    const job: Job = {key, run};
    if (opts.priority === 'high') queue.unshift(job);
    else queue.push(job);
    void work();
}

// Drops a job that waits. A job that runs completes and stores its result.
export function cancelPreview(key: string): void {
    queue = queue.filter(j => j.key !== key);
}

export function getPreview<T>(key: string): T | null | undefined {
    return results[key] as T | null | undefined;
}

export function resetPreviews(): void {
    results = {};
    queue = [];
}
