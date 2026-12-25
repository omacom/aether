import {showToast} from '$lib/stores/ui.svelte';
import {t, tn} from '$lib/i18n/i18n.svelte';
import type * as main from '../../../bindings/aether/models';

export type ExportPhase = 'download' | 'archive';
export type ExportState = {
    active: boolean;
    phase: ExportPhase;
    index: number;
    total: number;
    name: string;
    zipPath: string;
};

export type ExportResult = {
    zipPath: string;
    total: number;
    exported: number;
    skipped: {path: string; reason: string}[] | null;
};

const IDLE: ExportState = {
    active: false,
    phase: 'download',
    index: 0,
    total: 0,
    name: '',
    zipPath: '',
};

let state = $state<ExportState>({...IDLE});
let starting = $state(false);
let result = $state<ExportResult | null>(null);
let eventsInitialization: Promise<void> | null = null;
let runSeq = 0;
let acceptsProgress = true;

export function getExportState(): ExportState {
    return state;
}

export function getExportBusy(): boolean {
    return starting || state.active;
}

export function getExportResult(): ExportResult | null {
    return result;
}

export function dismissExportResult(): void {
    result = null;
}

function folderURL(zipPath: string): string {
    const dir = zipPath.slice(0, zipPath.lastIndexOf('/'));
    return 'file://' + dir.split('/').map(encodeURIComponent).join('/');
}

async function openFolderOf(zipPath: string): Promise<void> {
    try {
        const {Browser} = await import('@wailsio/runtime');
        await Browser.OpenURL(folderURL(zipPath));
    } catch {
        showToast(t('Could not open the export folder'));
    }
}

export async function openExportFolder(): Promise<void> {
    if (result) await openFolderOf(result.zipPath);
}

export async function startExport(paths: string[]): Promise<void> {
    if (getExportBusy() || paths.length === 0) return;
    const selected = [...paths];
    const seq = ++runSeq;
    acceptsProgress = true;
    starting = true;
    result = null;
    try {
        await initExportEvents();
        const {ExportFavorites} = await import('../../../bindings/aether/app');
        const zipPath = await ExportFavorites({
            paths: selected,
        } as unknown as main.ExportFavoritesRequest);
        if (runSeq !== seq) return;
        state = state.active
            ? {...state, zipPath}
            : {...IDLE, active: true, total: selected.length, zipPath};
    } catch (error: unknown) {
        if (!state.active) acceptsProgress = false;
        const message = error instanceof Error ? error.message : String(error);
        if (!message.includes('cancelled'))
            showToast(message || t('Export failed'));
    } finally {
        starting = false;
    }
}

export async function cancelExport(): Promise<void> {
    if (!state.active) return;
    try {
        const {CancelFavoritesExport} = await import(
            '../../../bindings/aether/app'
        );
        await CancelFavoritesExport();
    } catch {
        showToast(t('Could not cancel the export. Try again.'));
    }
}

// Install listeners before a fast export can emit its completion event.
export function initExportEvents(): Promise<void> {
    if (!eventsInitialization) {
        eventsInitialization = subscribeExportEvents().catch(error => {
            eventsInitialization = null;
            throw error;
        });
    }
    return eventsInitialization;
}

async function subscribeExportEvents(): Promise<void> {
    const {Events} = await import('@wailsio/runtime');
    Events.On('favorites-export-progress', event => {
        const progress = event.data as {
            phase: ExportPhase;
            index: number;
            total: number;
            name: string;
        };
        if (!acceptsProgress) return;
        state = {...state, active: true, ...progress};
    });
    Events.On('favorites-export-completed', event => {
        const completed = event.data as ExportResult;
        runSeq++;
        acceptsProgress = false;
        state = {...IDLE};
        result = {...completed, skipped: completed.skipped ?? []};
        showToast(
            tn(
                'Exported {exported} of {count} favorite',
                'Exported {exported} of {count} favorites',
                completed.total,
                {exported: completed.exported}
            ),
            {
                duration: 8000,
                action: {
                    label: t('Open folder'),
                    run: () => void openFolderOf(completed.zipPath),
                },
            }
        );
    });
    Events.On('favorites-export-failed', event => {
        const failure = event.data as {error: string} | null;
        runSeq++;
        acceptsProgress = false;
        state = {...IDLE};
        showToast(failure?.error || t('Export failed'));
    });
    Events.On('favorites-export-cancelled', () => {
        runSeq++;
        acceptsProgress = false;
        state = {...IDLE};
        showToast(t('Export cancelled'));
    });
    void recoverExportState(runSeq);
}

async function recoverExportState(sequence: number): Promise<void> {
    try {
        const {IsFavoritesExportRunning} = await import(
            '../../../bindings/aether/app'
        );
        const running = await IsFavoritesExportRunning();
        if (sequence === runSeq && running) state = {...state, active: true};
    } catch {
        // A later progress event can still recover an active export.
    }
}
