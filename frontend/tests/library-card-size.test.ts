import {beforeEach, expect, test, vi} from 'vitest';
import {STORAGE_KEYS} from '../src/lib/constants/storage';

beforeEach(() => {
    localStorage.clear();
    vi.resetModules();
});

async function load() {
    return import('../src/lib/stores/cardsize.svelte');
}

test('the Library has its own storage key and the Wallpapers key stays', () => {
    expect(STORAGE_KEYS.cardSize).toBe('aether-card-size');
    expect(STORAGE_KEYS.libraryCardSize).toBe('aether-library-card-size');
});

test('with no Library value, the Library starts from the Wallpapers value', async () => {
    localStorage.setItem(STORAGE_KEYS.cardSize, 'large');
    const store = await load();
    expect(store.getLibraryCardSize()).toBe('large');
});

test('with no stored value at all, both start small', async () => {
    const store = await load();
    expect(store.getCardSize()).toBe('small');
    expect(store.getLibraryCardSize()).toBe('small');
});

test('the 2 sizes change and persist on their own', async () => {
    const store = await load();
    store.setLibraryCardSize('large');
    expect(store.getLibraryCardSize()).toBe('large');
    expect(store.getCardSize()).toBe('small');
    expect(localStorage.getItem(STORAGE_KEYS.libraryCardSize)).toBe('large');
    expect(localStorage.getItem(STORAGE_KEYS.cardSize)).toBeNull();

    store.setCardSize('medium');
    expect(store.getCardSize()).toBe('medium');
    expect(store.getLibraryCardSize()).toBe('large');
    expect(localStorage.getItem(STORAGE_KEYS.cardSize)).toBe('medium');
});

test('a stored Library value wins over the Wallpapers value', async () => {
    localStorage.setItem(STORAGE_KEYS.cardSize, 'large');
    localStorage.setItem(STORAGE_KEYS.libraryCardSize, 'medium');
    const store = await load();
    expect(store.getLibraryCardSize()).toBe('medium');
    expect(store.getCardSize()).toBe('large');
});
