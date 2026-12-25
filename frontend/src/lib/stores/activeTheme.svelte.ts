// Which Library item is the active theme, and when each blueprint was last
// applied. The active mark lasts for the session. At startup Aether cannot
// tell what the desktop shows. The apply records live in localStorage, so the
// sort order of a blueprint survives a restart.
import {STORAGE_KEYS} from '$lib/constants/storage';

// `id` is the name. `file` tells apart 2 blueprints that have the same name.
export type LibraryItemRef = {
    kind: 'blueprint' | 'base16';
    id: string;
    file?: string;
};
export type ApplyRecord = {appliedAt: number};

function loadRecords(): Record<string, ApplyRecord> {
    try {
        const raw = localStorage.getItem(STORAGE_KEYS.blueprintApplies);
        if (!raw) return {};
        const parsed: unknown = JSON.parse(raw);
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
            return {};
        }
        const records: Record<string, ApplyRecord> = {};
        for (const [name, value] of Object.entries(parsed)) {
            const record = value as Partial<ApplyRecord> | null;
            if (typeof record?.appliedAt !== 'number') continue;
            records[name] = {appliedAt: record.appliedAt};
        }
        return records;
    } catch {
        return {};
    }
}

function saveRecords(): void {
    try {
        localStorage.setItem(
            STORAGE_KEYS.blueprintApplies,
            JSON.stringify(records)
        );
    } catch {}
}

let records = $state<Record<string, ApplyRecord>>(loadRecords());
let loaded = $state.raw<{ref: LibraryItemRef; signature: string} | null>(null);
let active = $state.raw<LibraryItemRef | null>(null);

// A Library item was loaded into the editor. The signature is the editor
// state right after the load.
export function noteLoaded(ref: LibraryItemRef, signature: string): void {
    loaded = {ref, signature};
}

// An apply succeeded. The last loaded item becomes active when the editor
// state at the apply equals the state after that load. Any other apply clears
// the mark.
export function onApplySucceeded(signature: string): void {
    if (!loaded || loaded.signature !== signature) {
        active = null;
        return;
    }
    active = loaded.ref;
    if (loaded.ref.kind === 'blueprint') {
        records = {
            ...records,
            [loaded.ref.id]: {appliedAt: Date.now()},
        };
        saveRecords();
    }
}

export function clearActive(): void {
    active = null;
}

export function getActive(): LibraryItemRef | null {
    return active;
}

export function isActive(
    kind: LibraryItemRef['kind'],
    id: string,
    file?: string
): boolean {
    return active?.kind === kind && active.id === id && active.file === file;
}

export function getApplyRecord(name: string): ApplyRecord | undefined {
    return records[name];
}

// Drops the marks of a deleted blueprint. Blueprints with the same name share
// the apply record, so keep it while 1 of them remains.
export function forgetBlueprint(
    name: string,
    file?: string,
    nameRemains = false
): void {
    const deleted = (ref: LibraryItemRef) =>
        ref.kind === 'blueprint' &&
        ref.id === name &&
        (file === undefined || ref.file === file);
    if (active && deleted(active)) active = null;
    if (loaded && deleted(loaded.ref)) loaded = null;
    if (nameRemains || !(name in records)) return;
    const {[name]: _, ...rest} = records;
    records = rest;
    saveRecords();
}

// Blueprints with an apply record come first, newest apply first. The others
// follow, newest save first.
export function sortBlueprints<T extends {name: string; timestamp: number}>(
    list: T[]
): T[] {
    const applied = (item: T) => records[item.name]?.appliedAt;
    return [...list].sort((a, b) => {
        const at = applied(a);
        const bt = applied(b);
        if (at !== undefined && bt !== undefined) return bt - at;
        if (at !== undefined) return -1;
        if (bt !== undefined) return 1;
        return (b.timestamp || 0) - (a.timestamp || 0);
    });
}
