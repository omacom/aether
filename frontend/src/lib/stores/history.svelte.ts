import type {GroupShift} from '$lib/utils/oklab-shift';

const MAX_HISTORY = 50;

export interface HistoryEntry {
    mode: 'light' | 'dark';
    baseColors: Record<string, string>;
    shifts: Record<string, GroupShift>;
    lockedKeys: Record<string, boolean>;
    nativeColors: Record<string, string>;
    activeVariant: string;
    appOverrides: Record<string, Record<string, string>>;
}

let undoStack = $state.raw<HistoryEntry[]>([]);
let redoStack = $state.raw<HistoryEntry[]>([]);

export function cloneEntry(e: HistoryEntry): HistoryEntry {
    return {
        mode: e.mode,
        baseColors: {...e.baseColors},
        shifts: Object.fromEntries(
            Object.entries(e.shifts).map(([k, v]) => [k, {...v}])
        ),
        lockedKeys: {...e.lockedKeys},
        nativeColors: {...e.nativeColors},
        activeVariant: e.activeVariant,
        appOverrides: Object.fromEntries(Object.entries(e.appOverrides ?? {}).map(([k, v]) => [k, {...v}])),
    };
}

export function getCanUndo(): boolean {
    return undoStack.length > 0;
}

export function getCanRedo(): boolean {
    return redoStack.length > 0;
}

export function pushHistory(entry: HistoryEntry): void {
    undoStack = [...undoStack.slice(-(MAX_HISTORY - 1)), cloneEntry(entry)];
    redoStack = [];
}

export function takeUndo(current: HistoryEntry): HistoryEntry | null {
    const prev = undoStack.at(-1);
    if (!prev) return null;
    undoStack = undoStack.slice(0, -1);
    redoStack = [...redoStack.slice(-(MAX_HISTORY - 1)), cloneEntry(current)];
    return prev;
}

export function takeRedo(current: HistoryEntry): HistoryEntry | null {
    const next = redoStack.at(-1);
    if (!next) return null;
    redoStack = redoStack.slice(0, -1);
    undoStack = [...undoStack.slice(-(MAX_HISTORY - 1)), cloneEntry(current)];
    return next;
}

export function clearHistory(): void {
    undoStack = [];
    redoStack = [];
}
