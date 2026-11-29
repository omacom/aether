// Card-size preferences. The Wallpapers screen has 1 choice and the Library
// has its own. Both persist to localStorage.
import {STORAGE_KEYS} from '$lib/constants/storage';

export type CardSize = 'small' | 'medium' | 'large';

// Min column width (px) per size. Grids use
// `repeat(auto-fill, minmax(N, 1fr))`, so this is the floor before another
// column is added. Matches Wallhaven's original scale.
export const CARD_MIN_WIDTH: Record<CardSize, number> = {
    small: 220,
    medium: 340,
    large: 500,
};

// Min column width (px) of the Wallpapers grid, for each size.
export const WALLPAPER_CARD_MIN_WIDTH: Record<CardSize, number> = {
    small: 240,
    medium: 280,
    large: 320,
};

// Min column width (px) of the Library grid, for each size.
export const LIBRARY_CARD_MIN_WIDTH: Record<CardSize, number> = {
    small: 300,
    medium: 340,
    large: 380,
};

const VALID: readonly CardSize[] = ['small', 'medium', 'large'];

function load(): CardSize {
    try {
        const v = localStorage.getItem(STORAGE_KEYS.cardSize);
        if (v && (VALID as readonly string[]).includes(v)) {
            return v as CardSize;
        }
    } catch {}
    return 'small';
}

let cardSize = $state<CardSize>(load());

// The Library keeps its own choice. With no stored Library value it starts
// from the current Wallpapers value.
function loadLibrary(): CardSize {
    try {
        const v = localStorage.getItem(STORAGE_KEYS.libraryCardSize);
        if (v && (VALID as readonly string[]).includes(v)) {
            return v as CardSize;
        }
    } catch {}
    return cardSize;
}

let libraryCardSize = $state<CardSize>(loadLibrary());

export function getLibraryCardSize(): CardSize {
    return libraryCardSize;
}

export function setLibraryCardSize(size: CardSize): void {
    libraryCardSize = size;
    try {
        localStorage.setItem(STORAGE_KEYS.libraryCardSize, size);
    } catch {}
}

export function getCardSize(): CardSize {
    return cardSize;
}

export function setCardSize(size: CardSize): void {
    cardSize = size;
    try {
        localStorage.setItem(STORAGE_KEYS.cardSize, size);
    } catch {}
}
