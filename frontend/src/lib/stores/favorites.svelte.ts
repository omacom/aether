// One shared list keeps favorite controls in sync without per-card IPC calls.

import type * as favoritesNs from '../../../bindings/aether/internal/favorites/models';
import {N_, t} from '$lib/i18n/i18n.svelte';

export type Favorite = favoritesNs.Favorite;

let favorites = $state<Favorite[]>([]);
let pathSet = $derived(new Set(favorites.map(f => f.path)));
let loadError = $state('');
let loaded = $state(false);
let refreshSequence = 0;
let mutationRevision = 0;
const modifiedPaths = new Map<string, number>();
const pendingToggles = new Map<string, Promise<boolean>>();

refreshFavorites();

export async function refreshFavorites(): Promise<void> {
    const sequence = ++refreshSequence;
    const revision = mutationRevision;
    try {
        const {GetFavorites} = await import('../../../bindings/aether/app');
        const result = await GetFavorites();
        if (sequence !== refreshSequence) return;

        // Keep newer local mutations while accepting unrelated backend entries.
        const changed = (path: string) =>
            pendingToggles.has(path) ||
            (modifiedPaths.get(path) ?? 0) > revision;
        favorites = [
            ...(Array.isArray(result) ? result : []).filter(
                f => !changed(f.path)
            ),
            ...favorites.filter(f => changed(f.path)),
        ];
        loadError = '';
        loaded = true;
        for (const path of modifiedPaths.keys()) {
            if (!pendingToggles.has(path)) modifiedPaths.delete(path);
        }
    } catch {
        if (sequence === refreshSequence)
            loadError = N_('Could not load favorites. Try again.');
    }
}

export function getFavorites(): Favorite[] {
    return favorites;
}

export function getFavoritesLoaded(): boolean {
    return loaded;
}

export function getFavoritesError(): string {
    return loadError && t(loadError);
}

export function isFavorite(path: string): boolean {
    return pathSet.has(path);
}

// Adds or removes `path`; resolves to the new favorited state. The state at
// the call is the one that the user saw, so it decides the direction. `data` is
// only used when adding (see favorites.Service.buildEntry for the shape
// each type accepts).
export function toggleFavorite(
    path: string,
    type: string,
    data: Record<string, unknown> = {}
): Promise<boolean> {
    const favorite = !pathSet.has(path);
    modifiedPaths.set(path, ++mutationRevision);
    const previous = pendingToggles.get(path) ?? Promise.resolve(false);
    const metadata = {...data};
    const operation = previous
        .catch(() => false)
        .then(async () => {
            const {SetFavorite} = await import('../../../bindings/aether/app');
            await SetFavorite(path, type, metadata, favorite);
            if (favorite) {
                if (!pathSet.has(path))
                    favorites = [...favorites, {path, type, data: metadata}];
            } else {
                favorites = favorites.filter(f => f.path !== path);
            }
            return favorite;
        });
    const queued = operation.finally(() => {
        modifiedPaths.set(path, ++mutationRevision);
        if (pendingToggles.get(path) === queued) pendingToggles.delete(path);
    });
    pendingToggles.set(path, queued);
    return queued;
}
