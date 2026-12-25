// The Library lists. The top bar, the tab counts, the cards and the Save
// dialog share them, so a save or a delete shows everywhere at once.
import type {Blueprint} from '$lib/types/theme';
import type * as base16 from '../../../bindings/aether/internal/base16/models';
import type * as omarchy from '../../../bindings/aether/internal/omarchy/models';

// The 3 lists load together at the start of the Library. They share 1 import
// of the bindings.
let appModule: Promise<typeof import('../../../bindings/aether/app')> | null =
    null;
function loadApp() {
    appModule ??= import('../../../bindings/aether/app');
    return appModule;
}

let blueprints = $state.raw<Blueprint[]>([]);
let blueprintsLoading = $state(true);
let blueprintsLoaded = false;
let blueprintsRequest: Promise<void> | null = null;
let systemThemes = $state.raw<omarchy.Theme[]>([]);
let systemThemesLoading = $state(true);
let systemThemesLoaded = false;
let systemThemesRequest: Promise<void> | null = null;
let base16Presets = $state.raw<base16.Preset[]>([]);
let base16Loading = $state(true);
let base16Loaded = false;
let base16Request: Promise<void> | null = null;
let query = $state('');
let focusAfterSave = $state('');

export function getBlueprints(): Blueprint[] {
    return blueprints;
}

export function getBlueprintsLoading(): boolean {
    return blueprintsLoading;
}

// A failed load gives an empty list, as the Blueprints tab on `main` does.
export function loadBlueprints(): Promise<void> {
    blueprintsRequest ??= fetchBlueprints().finally(() => {
        blueprintsRequest = null;
    });
    return blueprintsRequest;
}

async function fetchBlueprints(): Promise<void> {
    if (!blueprintsLoaded) blueprintsLoading = true;
    try {
        const {ListBlueprints} = await loadApp();
        const result = await ListBlueprints();
        blueprints = Array.isArray(result)
            ? (result as unknown as Blueprint[])
            : [];
    } catch {
        blueprints = [];
    } finally {
        blueprintsLoaded = true;
        blueprintsLoading = false;
    }
}

export function removeBlueprint(filename: string): void {
    blueprints = blueprints.filter(b => b.filename !== filename);
}

// The name of the blueprint that gets the focus after a save.
export function getFocusAfterSave(): string {
    return focusAfterSave;
}

export function setFocusAfterSave(name: string): void {
    focusAfterSave = name;
}

export function getSystemThemes(): omarchy.Theme[] {
    return systemThemes;
}

export function getSystemThemesLoading(): boolean {
    return systemThemesLoading;
}

export function loadSystemThemes(): Promise<void> {
    systemThemesRequest ??= fetchSystemThemes().finally(() => {
        systemThemesRequest = null;
    });
    return systemThemesRequest;
}

async function fetchSystemThemes(): Promise<void> {
    if (!systemThemesLoaded) systemThemesLoading = true;
    try {
        const {LoadOmarchyThemes} = await loadApp();
        const result = await LoadOmarchyThemes();
        systemThemes = Array.isArray(result) ? result : [];
    } catch {
        systemThemes = [];
    } finally {
        systemThemesLoaded = true;
        systemThemesLoading = false;
    }
}

export function getBase16Presets(): base16.Preset[] {
    return base16Presets;
}

export function getBase16Loading(): boolean {
    return base16Loading;
}

// The bundle does not change while the app runs, so 1 load is enough.
export function loadBase16Presets(): Promise<void> {
    if (base16Loaded) return Promise.resolve();
    base16Request ??= fetchBase16Presets().finally(() => {
        base16Request = null;
    });
    return base16Request;
}

async function fetchBase16Presets(): Promise<void> {
    base16Loading = true;
    try {
        const {ListBase16Presets} = await loadApp();
        const result = await ListBase16Presets();
        base16Presets = Array.isArray(result) ? result : [];
        base16Loaded = true;
    } catch {
        base16Presets = [];
    } finally {
        base16Loading = false;
    }
}

// The text of `Search themes`. All 3 tabs filter by it.
export function getLibraryQuery(): string {
    return query;
}

export function setLibraryQuery(text: string): void {
    query = text;
}

// A case-insensitive match of the name. An empty query matches all names.
export function filterByQuery<T>(list: T[], nameOf: (item: T) => string): T[] {
    const needle = query.trim().toLowerCase();
    if (!needle) return list;
    return list.filter(item => nameOf(item).toLowerCase().includes(needle));
}
