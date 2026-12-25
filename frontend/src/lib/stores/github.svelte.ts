import type * as githubsource from '../../../bindings/aether/internal/githubsource/models';
import {N_, t} from '$lib/i18n/i18n.svelte';

let url = $state('');
let results = $state<githubsource.ImageInfo[]>([]);
let isLoading = $state(false);
let error = $state('');
let requestSequence = 0;
// The name filter of the GitHub source. The search field of the screen sets it.
let nameFilter = $state('');

export function getNameFilter(): string {
    return nameFilter;
}
export function setNameFilter(value: string): void {
    nameFilter = value;
}

export function getURL(): string {
    return url;
}
export function getResults(): githubsource.ImageInfo[] {
    return results;
}
export function getIsLoading(): boolean {
    return isLoading;
}
// The error is a Go message, shown as it is, or a marked English string that
// shows in the active language.
export function getError(): string {
    return error && t(error);
}

// Escapes a percent sign that does not start an escape, as in "100%".
// The backend rejects such a URL, but the user can type or paste one.
function escapeStrayPercent(value: string): string {
    return value.replace(/%(?![0-9A-Fa-f]{2})/g, '%25');
}

export function setURL(value: string): void {
    requestSequence++;
    url = escapeStrayPercent(value.trim());
    results = [];
    error = '';
    isLoading = false;
}

function navigationURL(): URL | null {
    try {
        const parsed = new URL(url);
        const parts = parsed.pathname.split('/').filter(Boolean);
        if (parsed.hostname === 'raw.githubusercontent.com') {
            const index = parts[2] === 'refs' && parts[3] === 'heads' ? 4 : 2;
            parsed.hostname = 'github.com';
            parsed.pathname =
                '/' +
                [...parts.slice(0, 2), 'tree', ...parts.slice(index)].join('/');
        }
        if (parsed.hostname !== 'github.com') return null;
        parsed.search = '';
        parsed.hash = '';
        return parsed;
    } catch {
        return null;
    }
}

// The folder inside the repository, for example "wallpapers/dark".
// Empty at the root of the repository.
export function getCurrentFolder(): string {
    const parsed = navigationURL();
    if (!parsed) return '';
    const parts = parsed.pathname.split('/').filter(Boolean);
    if (parts[2] !== 'tree' && parts[2] !== 'blob') return '';
    return parts
        .slice(4)
        .map(part => {
            try {
                return decodeURIComponent(part);
            } catch {
                return part;
            }
        })
        .join('/');
}

export function getCanGoUp(): boolean {
    const parsed = navigationURL();
    if (!parsed) return false;
    const parts = parsed.pathname.split('/').filter(Boolean);
    return parts.length > (parts[2] === 'tree' || parts[2] === 'blob' ? 4 : 2);
}

// Opens a subfolder. A URL without "tree/<branch>" cannot tell a folder
// called "tree" or "blob" from the branch marker, so use the folder's page
// URL from GitHub there. Otherwise keep the branch as the user wrote it.
export function navigateToDir(name: string, htmlURL = ''): void {
    const parsed = navigationURL();
    if (!parsed) return;
    const parts = parsed.pathname.split('/').filter(Boolean);
    if (htmlURL && parts[2] !== 'tree' && parts[2] !== 'blob') {
        setURL(htmlURL);
    } else {
        parsed.pathname =
            parsed.pathname.replace(/\/+$/, '') +
            '/' +
            encodeURIComponent(name);
        setURL(parsed.toString());
    }
    void fetchImages();
}

export function goUp(): void {
    if (!getCanGoUp()) return;
    const parsed = navigationURL()!;
    const parts = parsed.pathname.split('/').filter(Boolean);
    parts.pop();
    parsed.pathname = '/' + parts.join('/');
    setURL(parsed.toString());
    void fetchImages();
}

export async function fetchImages(): Promise<void> {
    const source = url.trim();
    const sequence = ++requestSequence;
    if (!source) {
        isLoading = false;
        results = [];
        return;
    }
    isLoading = true;
    error = '';
    results = [];
    try {
        const {ListGitHubImages} = await import('../../../bindings/aether/app');
        if (sequence !== requestSequence) return;
        const result = await ListGitHubImages(source);
        if (sequence === requestSequence)
            results = Array.isArray(result?.items) ? result.items : [];
    } catch (failure: unknown) {
        if (sequence === requestSequence)
            error =
                typeof failure === 'string'
                    ? failure
                    : failure instanceof Error
                      ? failure.message
                      : N_('Could not fetch repository images');
    } finally {
        if (sequence === requestSequence) isLoading = false;
    }
}
