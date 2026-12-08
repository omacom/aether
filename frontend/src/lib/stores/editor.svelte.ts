import {
    ApplyPreview,
    FixContrastColors,
    OpenTheme,
    OpenThemeDialog,
    RevertPreview,
    SaveTheme,
    SyncEditorState,
} from '../../../wailsjs/go/main/App';
import {main, type color} from '../../../wailsjs/go/models';
import {
    applyGroupShifts,
    auditPalette,
    DEFAULT_AUDIT_OPTIONS,
    GROUP_KEYS,
    GROUP_ORDER,
    isHexColor,
    isZeroShift,
    zeroShift,
    type AuditReport,
    type GroupName,
    type GroupShift,
} from '$lib/utils/oklab-shift';
import {
    clearHistory,
    pushHistory,
    takeRedo,
    takeUndo,
    type HistoryEntry,
} from './history.svelte';
import {
    getLiveEnabled,
    setLiveEnabled,
    setLivePending,
    setLivePreviewUsed,
    getLivePreviewUsed,
    showToast,
} from './ui.svelte';
import {debounce} from '$lib/utils/debounce';

export type Mode = 'light' | 'dark';

export interface Variant {
    name: string;
    description?: string;
    mode: string;
    colors: Record<string, string>;
}

export interface EditorSnapshotLike {
    themeName?: string;
    themeDir?: string;
    colorsPath?: string;
    isWritable?: boolean;
    isOmarchyTheme?: boolean;
    mode?: string;
    baseColors?: Record<string, string>;
    colors?: Record<string, string>;
    explicitKeys?: string[];
    nativeColors?: Record<string, string>;
    shifts?: Record<string, Partial<GroupShift>>;
    lockedKeys?: Record<string, boolean>;
    wallpapers?: string[];
    activeWallpaper?: string;
    variants?: Variant[];
    activeVariant?: string;
    appOverrides?: Record<string, Record<string, string>>;
    handWrittenApps?: string[];
    dirty?: boolean;
}

export type AppOverrides = Record<string, Record<string, string>>;

function cleanOverrides(raw: AppOverrides | undefined): AppOverrides {
    const out: AppOverrides = {};
    for (const [app, keys] of Object.entries(raw ?? {})) {
        const kept = Object.fromEntries(Object.entries(keys ?? {}).filter(([, v]) => isHexColor(v)).map(([k, v]) => [k, v.toLowerCase()]));
        if (Object.keys(kept).length) out[app] = kept;
    }
    return out;
}

const SYNC_DEBOUNCE_MS = 180;
const LIVE_DEBOUNCE_MS = 500;
const COALESCE_MS = 800;

let themeName = $state('');
let themeDir = $state('');
let colorsPath = $state('');
let isWritable = $state(false);
let isOmarchyTheme = $state(false);
let mode = $state<Mode>('dark');
let baseColors = $state.raw<Record<string, string>>({});
let explicitKeys = $state.raw<string[]>([]);
let nativeColors = $state.raw<Record<string, string>>({});
let shifts = $state.raw<Record<string, GroupShift>>({});
let lockedKeys = $state.raw<Record<string, boolean>>({});
let wallpapers = $state.raw<string[]>([]);
let activeWallpaper = $state('');
let variants = $state.raw<Variant[]>([]);
let activeVariant = $state('');
let appOverrides = $state.raw<AppOverrides>({});
let handWrittenApps = $state.raw<string[]>([]);
let dirty = $state(false);
let busy = $state(false);

const colors = $derived(applyGroupShifts(baseColors, shifts, lockedKeys));
const audit = $derived(auditPalette(colors));

export const getThemeName = () => themeName;
export const getThemeDir = () => themeDir;
export const getColorsPath = () => colorsPath;
export const getIsWritable = () => isWritable;
export const getIsOmarchyTheme = () => isOmarchyTheme;
export const getMode = () => mode;
export const getBaseColors = () => baseColors;
export const getColors = (): Record<string, string> => colors;
export const getAudit = (): AuditReport => audit;
export const getExplicitKeys = () => explicitKeys;
export const getNativeColors = () => nativeColors;
export const getShifts = () => shifts;
export const getLockedKeys = () => lockedKeys;
export const getWallpapers = () => wallpapers;
export const getAppOverrides = () => appOverrides;
export const getHandWrittenApps = () => handWrittenApps;
export const getActiveWallpaper = () => activeWallpaper;
export const getVariants = () => variants;
export const getActiveVariant = () => activeVariant;
export const getDirty = () => dirty;
export const getBusy = () => busy;

export function getShift(group: GroupName): GroupShift {
    return shifts[group] ?? zeroShift();
}

export function isGroupShifted(group: GroupName): boolean {
    return !isZeroShift(shifts[group]);
}

export function getShiftedGroups(): GroupName[] {
    return GROUP_ORDER.filter(g => !isZeroShift(shifts[g]));
}

function normalizeShift(raw: Partial<GroupShift> | undefined): GroupShift {
    const s = {...zeroShift(), ...(raw ?? {})};
    if (!s.towardHex) {
        delete s.towardHex;
        delete s.towardAmount;
    }
    if (!s.surfaceSpread) delete s.surfaceSpread;
    return s;
}

function cleanShifts(
    raw: Record<string, Partial<GroupShift>> | undefined
): Record<string, GroupShift> {
    const out: Record<string, GroupShift> = {};
    for (const [k, v] of Object.entries(raw ?? {})) {
        const s = normalizeShift(v);
        if (!isZeroShift(s)) out[k] = s;
    }
    return out;
}

function cleanLocks(raw: Record<string, boolean> | undefined) {
    const out: Record<string, boolean> = {};
    for (const [k, v] of Object.entries(raw ?? {})) if (v) out[k] = true;
    return out;
}

function sortedJSON(value: unknown): string {
    return JSON.stringify(value, (_k, v) =>
        v && typeof v === 'object' && !Array.isArray(v)
            ? Object.fromEntries(
                  Object.keys(v)
                      .sort()
                      .map(k => [k, v[k]])
              )
            : v
    );
}

function signature(): string {
    return sortedJSON({
        mode,
        baseColors,
        nativeColors,
        shifts: cleanShifts(shifts),
        lockedKeys: cleanLocks(lockedKeys),
        activeWallpaper,
        variants,
        activeVariant,
        appOverrides,
    });
}

let lastSyncedSignature = '';

function entry(): HistoryEntry {
    return {mode, baseColors, shifts, lockedKeys, nativeColors, activeVariant, appOverrides};
}

function restore(e: HistoryEntry): void {
    mode = e.mode;
    baseColors = {...e.baseColors};
    shifts = cleanShifts(e.shifts);
    lockedKeys = {...e.lockedKeys};
    nativeColors = {...e.nativeColors};
    activeVariant = e.activeVariant;
    appOverrides = cleanOverrides(e.appOverrides);
}

let lastTag = '';
let lastTagAt = 0;

export function checkpoint(tag = ''): void {
    const now = Date.now();
    if (tag && tag === lastTag && now - lastTagAt < COALESCE_MS) {
        lastTagAt = now;
        return;
    }
    lastTag = tag;
    lastTagAt = now;
    pushHistory(entry());
}

export function endGesture(): void {
    lastTag = '';
}

export function undo(): void {
    const prev = takeUndo(entry());
    if (prev) restore(prev);
    endGesture();
}

export function redo(): void {
    const next = takeRedo(entry());
    if (next) restore(next);
    endGesture();
}

export function applyBackendSnapshot(
    snap: EditorSnapshotLike,
    opts: {resetHistory?: boolean; recordHistory?: boolean} = {}
): void {
    if (!snap) return;
    const nextBase =
        snap.baseColors && Object.keys(snap.baseColors).length
            ? {...snap.baseColors}
            : {...(snap.colors ?? {})};
    const nextShifts = cleanShifts(snap.shifts);
    const nextLocks = cleanLocks(snap.lockedKeys);
    const nextMode: Mode = snap.mode === 'light' ? 'light' : 'dark';

    if (opts.recordHistory) {
        const changed =
            sortedJSON({nextMode, nextBase, nextShifts, nextLocks}) !==
            sortedJSON({
                nextMode: mode,
                nextBase: baseColors,
                nextShifts: cleanShifts(shifts),
                nextLocks: cleanLocks(lockedKeys),
            });
        if (changed) checkpoint();
    }

    themeName = snap.themeName ?? '';
    themeDir = snap.themeDir ?? '';
    colorsPath = snap.colorsPath ?? '';
    isWritable = !!snap.isWritable;
    isOmarchyTheme = !!snap.isOmarchyTheme;
    mode = nextMode;
    baseColors = nextBase;
    explicitKeys = [...(snap.explicitKeys ?? [])];
    nativeColors = {...(snap.nativeColors ?? {})};
    shifts = nextShifts;
    lockedKeys = nextLocks;
    wallpapers = [...(snap.wallpapers ?? [])];
    activeWallpaper = snap.activeWallpaper ?? '';
    variants = (snap.variants ?? []).map(v => ({...v, colors: {...v.colors}}));
    activeVariant = snap.activeVariant ?? '';
    appOverrides = cleanOverrides(snap.appOverrides);
    handWrittenApps = [...(snap.handWrittenApps ?? [])];
    dirty = !!snap.dirty;

    lastSyncedSignature = signature();
    debouncedSync.cancel();
    if (opts.resetHistory) clearHistory();
    endGesture();
}

export function setMode(next: Mode): void {
    if (next === mode) return;
    checkpoint();
    mode = next;
    activeVariant = '';
}

export function updateShift(group: GroupName, patch: Partial<GroupShift>): void {
    const next = normalizeShift({...shifts[group], ...patch});
    const out = {...shifts};
    if (isZeroShift(next)) delete out[group];
    else out[group] = next;
    shifts = out;
    activeVariant = '';
}

export function resetGroup(group: GroupName): void {
    if (!shifts[group]) return;
    checkpoint();
    const out = {...shifts};
    delete out[group];
    shifts = out;
}

export function resetAllShifts(): void {
    if (!Object.keys(shifts).length) return;
    checkpoint();
    shifts = {};
}

export function bake(): void {
    if (!Object.keys(shifts).length) return;
    checkpoint();
    baseColors = {...colors};
    shifts = {};
}

function keyIsShifted(key: string): boolean {
    if (lockedKeys[key]) return false;
    return GROUP_ORDER.some(
        g => !isZeroShift(shifts[g]) && GROUP_KEYS[g].includes(key)
    );
}

export function setColor(key: string, hex: string, tag = `color:${key}`): void {
    const value = hex.toLowerCase();
    if (!isHexColor(value) || colors[key] === value) return;
    checkpoint(tag);
    if (keyIsShifted(key)) {
        baseColors = {...colors, [key]: value};
        shifts = {};
    } else {
        baseColors = {...baseColors, [key]: value};
    }
    activeVariant = '';
}

export function setLocked(key: string, locked: boolean): void {
    if (!!lockedKeys[key] === locked) return;
    checkpoint();
    const out = {...lockedKeys};
    if (locked) {
        out[key] = true;
        if (keyIsShifted(key)) baseColors = {...baseColors, [key]: colors[key]};
    } else {
        delete out[key];
    }
    lockedKeys = out;
}

export function toggleLocked(key: string): void {
    setLocked(key, !lockedKeys[key]);
}

export function selectVariant(name: string): void {
    const v = variants.find(x => x.name.toLowerCase() === name.toLowerCase());
    if (!v) return;
    checkpoint();
    baseColors = {...v.colors};
    shifts = {};
    if (v.mode === 'light' || v.mode === 'dark') mode = v.mode;
    activeVariant = v.name;
}

export function pinVariant(name?: string): string {
    const taken = new Set(variants.map(v => v.name.toLowerCase()));
    let label = name?.trim() ?? '';
    if (!label || taken.has(label.toLowerCase())) {
        let n = 1;
        while (taken.has(`v${n}`)) n++;
        label = `V${n}`;
    }
    variants = [...variants, {name: label, mode, colors: {...colors}}];
    activeVariant = label;
    return label;
}

export function addVariant(name: string, variantMode: Mode, variantColors: Record<string, string>): string {
    const taken = new Set(variants.map(v => v.name.toLowerCase()));
    let label = name.trim() || 'Variant';
    for (let n = 2; taken.has(label.toLowerCase()); n++) label = `${name.trim()} ${n}`;
    variants = [...variants, {name: label, mode: variantMode, colors: {...variantColors}}];
    selectVariant(label);
    return label;
}

export function setAppOverride(app: string, key: string, hex: string | null): void {
    const current = appOverrides[app]?.[key];
    const value = hex?.toLowerCase() ?? null;
    if (value !== null && (!isHexColor(value) || current === value)) return;
    if (value === null && current === undefined) return;
    checkpoint(`override:${app}:${key}`);
    const keys = {...(appOverrides[app] ?? {})};
    if (value === null) delete keys[key];
    else keys[key] = value;
    appOverrides = cleanOverrides({...appOverrides, [app]: keys});
}

export function clearAppOverrides(app: string): void {
    if (!appOverrides[app]) return;
    checkpoint();
    const {[app]: _, ...rest} = appOverrides;
    appOverrides = rest;
}

export function removeVariant(name: string): void {
    if (name === 'Original') return;
    variants = variants.filter(v => v.name !== name);
    if (activeVariant === name) activeVariant = '';
}

export function setActiveWallpaper(path: string): void {
    activeWallpaper = path;
    if (path && !wallpapers.includes(path)) wallpapers = [...wallpapers, path];
}

function syncRequest(): main.SyncEditorRequest {
    return main.SyncEditorRequest.createFrom({
        mode,
        baseColors: {...baseColors},
        colors: {...colors},
        nativeColors: {...nativeColors},
        shifts: cleanShifts(shifts),
        lockedKeys: cleanLocks(lockedKeys),
        activeWallpaper,
        variants: variants.map(v => ({...v, colors: {...v.colors}})),
        activeVariant,
        appOverrides: cleanOverrides(appOverrides),
    });
}

async function pushSync(): Promise<void> {
    const sig = signature();
    lastSyncedSignature = sig;
    try {
        const snap = await SyncEditorState(syncRequest());
        if (snap && sig === signature()) dirty = !!snap.dirty;
    } catch {}
}

const debouncedSync = debounce(() => void pushSync(), SYNC_DEBOUNCE_MS);

export async function flushSync(): Promise<void> {
    debouncedSync.cancel();
    if (signature() !== lastSyncedSignature) await pushSync();
}

let livePayload: {mode: Mode; colors: Record<string, string>; native: Record<string, string>} | null = null;
let lastLiveSignature = '';

const debouncedLive = debounce(async () => {
    const payload = livePayload;
    livePayload = null;
    if (!payload || !getLiveEnabled()) return setLivePending(false);
    try {
        await ApplyPreview(payload.mode, payload.colors, payload.native);
        setLivePreviewUsed(true);
    } catch (e) {
        showToast(`Preview failed: ${errorText(e)}`);
    }
    setLivePending(false);
}, LIVE_DEBOUNCE_MS);

export function startEditorSync(): () => void {
    return $effect.root(() => {
        $effect(() => {
            const sig = signature();
            if (sig === lastSyncedSignature) return;
            debouncedSync();
        });

        $effect(() => {
            const enabled = getLiveEnabled();
            const payload = {mode, colors: {...colors}, native: {...nativeColors}};
            const sig = sortedJSON(payload);
            if (!enabled) {
                debouncedLive.cancel();
                lastLiveSignature = '';
                setLivePending(false);
                return;
            }
            if (sig === lastLiveSignature) return;
            lastLiveSignature = sig;
            livePayload = payload;
            setLivePending(true);
            debouncedLive();
        });

        return () => {
            debouncedSync.cancel();
            debouncedLive.cancel();
        };
    });
}

export function errorText(e: unknown): string {
    if (e instanceof Error) return e.message;
    return String(e ?? 'unknown error');
}

async function withBusy<T>(fn: () => Promise<T>): Promise<T | undefined> {
    if (busy) return undefined;
    busy = true;
    try {
        return await fn();
    } catch (e) {
        showToast(errorText(e));
        return undefined;
    } finally {
        busy = false;
    }
}

export async function openTheme(nameOrPath: string): Promise<boolean> {
    const snap = await withBusy(() => OpenTheme(nameOrPath));
    if (!snap) return false;
    applyBackendSnapshot(snap, {resetHistory: true});
    return true;
}

export async function openThemeFolder(): Promise<boolean> {
    const previous = colorsPath;
    const snap = await withBusy(() => OpenThemeDialog());
    if (!snap || snap.colorsPath === previous) return false;
    applyBackendSnapshot(snap, {resetHistory: true});
    return true;
}

export async function saveTheme(apply: boolean): Promise<boolean> {
    if (!isWritable) {
        if (!apply) return false;
        return applyPreviewNow();
    }
    await flushSync();
    const result = await withBusy(() =>
        SaveTheme(
            main.SaveThemeRequest.createFrom({
                mode,
                colors: {...colors},
                nativeColors: {...nativeColors},
                archiveBackup: false,
                appOverrides: cleanOverrides(appOverrides),
                apply,
            })
        )
    );
    if (!result) return false;
    applyBackendSnapshot(result.state);
    if (apply && result.applied) setLivePreviewUsed(false);
    showToast(apply ? 'Saved & applied' : 'Saved');
    return true;
}

export async function applyPreviewNow(): Promise<boolean> {
    const ok = await withBusy(async () => {
        await ApplyPreview(mode, {...colors}, {...nativeColors});
        return true;
    });
    if (ok) {
        setLivePreviewUsed(true);
        showToast('Applied preview');
    }
    return !!ok;
}

export async function revert(): Promise<void> {
    if (dirty && (colorsPath || themeDir)) {
        const snap = await withBusy(() => OpenTheme(colorsPath || themeDir));
        if (snap) applyBackendSnapshot(snap, {recordHistory: true});
    }
    if (getLivePreviewUsed()) {
        setLiveEnabled(false);
        await withBusy(() => RevertPreview());
        setLivePreviewUsed(false);
    }
}

export async function fixContrast(): Promise<void> {
    const result = await withBusy(() =>
        FixContrastColors(
            {...colors},
            cleanLocks(lockedKeys),
            DEFAULT_AUDIT_OPTIONS as color.AuditOptions
        )
    );
    if (!result) return;
    if (!result.changed?.length) {
        showToast('Nothing to fix');
        return;
    }
    checkpoint();
    baseColors = {...result.colors};
    shifts = {};
    activeVariant = '';
    showToast(`Fixed ${result.changed.length}`);
}
