// The Library lists. The top bar, the tab counts, the cards and the Save
// dialog share them, so a save or a delete shows everywhere at once.
import type {Blueprint} from '$lib/types/theme';
import type {omarchy} from '../../../wailsjs/go/models';

let blueprints = $state.raw<Blueprint[]>([]);
let blueprintsLoading = $state(true);
let blueprintsLoaded = false;
let blueprintsRequest: Promise<void> | null = null;
let systemThemes = $state.raw<omarchy.Theme[]>([]);
let systemThemesLoading = $state(true);
let systemThemesLoaded = false;
let systemThemesRequest: Promise<void> | null = null;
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
        const {ListBlueprints} = await import('../../../wailsjs/go/main/App');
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

export function removeBlueprint(name: string): void {
    blueprints = blueprints.filter(b => b.name !== name);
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
        const {LoadOmarchyThemes} = await import(
            '../../../wailsjs/go/main/App'
        );
        const result = await LoadOmarchyThemes();
        systemThemes = Array.isArray(result) ? result : [];
    } catch {
        systemThemes = [];
    } finally {
        systemThemesLoaded = true;
        systemThemesLoading = false;
    }
}
