import {isValidHex} from '$lib/utils/color';
import {STORAGE_KEYS} from '$lib/constants/storage';

const MAX_RECENT = 12;

function load(): string[] {
    try {
        const parsed = JSON.parse(localStorage.getItem(STORAGE_KEYS.recentColors) ?? '[]');
        return Array.isArray(parsed) ? parsed.filter(isValidHex).slice(0, MAX_RECENT) : [];
    } catch {
        return [];
    }
}

let recent = $state<string[]>(load());

export function getRecentColors(): string[] {
    return recent;
}

export function pushRecentColor(hex: string): void {
    if (!isValidHex(hex)) return;
    const norm = hex.toLowerCase();
    if (recent[0] === norm) return;
    recent = [norm, ...recent.filter(c => c !== norm)].slice(0, MAX_RECENT);
    try {
        localStorage.setItem(STORAGE_KEYS.recentColors, JSON.stringify(recent));
    } catch {}
}
