import {afterEach, beforeEach, expect, test, vi} from 'vitest';
import BlueprintCard from '../src/lib/components/blueprints/BlueprintCard.svelte';
import {
    noteLoaded,
    onApplySucceeded,
} from '../src/lib/stores/activeTheme.svelte';
import {STORAGE_KEYS} from '../src/lib/constants/storage';
import {formatSavedAgo} from '../src/lib/utils/format';
import {DEFAULT_PALETTE} from '../src/lib/types/theme';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    GetCachedThumbnail: vi.fn().mockResolvedValue(''),
}));

const NOW = new Date('2026-11-29T12:00:00Z').getTime();
const DAY = 24 * 60 * 60 * 1000;

beforeEach(() => {
    vi.useFakeTimers({toFake: ['Date']});
    vi.setSystemTime(NOW);
});

afterEach(() => {
    vi.useRealTimers();
});

function blueprint(overrides: Record<string, unknown>) {
    return {
        name: 'Dusk Ridge',
        palette: {colors: [...DEFAULT_PALETTE], mode: 'dark'},
        timestamp: NOW - 2 * DAY,
        ...overrides,
    } as never;
}

async function meta(bp: never): Promise<string> {
    const {target} = render(BlueprintCard, {
        blueprint: bp,
        onedit: () => {},
        onapply: () => {},
        ondelete: () => {},
    });
    await settle();
    return target.querySelector('article h2 + div')!.textContent!.trim();
}

// AC-L.8
test('the meta of a light blueprint with overrides and an apply record', async () => {
    noteLoaded({kind: 'blueprint', id: 'Dusk Ridge'}, 'sig');
    onApplySucceeded('sig');
    const text = await meta(
        blueprint({
            palette: {colors: [...DEFAULT_PALETTE], mode: 'light'},
            appOverrides: {
                kitty: {background: '#101010'},
                waybar: {red: '#ff0000'},
            },
        })
    );
    expect(text).toBe('Saved 2 days ago · light · 2 overrides');
});

// AC-L.8
test('the meta of a dark blueprint with no overrides and no apply record', async () => {
    const text = await meta(
        blueprint({
            name: 'Forest Mist',
            timestamp: NOW - 8 * DAY,
            appOverrides: {},
        })
    );
    expect(text).toBe('Saved last week');
});

// An apply record from before O-1 holds an app count. It loads and the card
// shows no app count.
test('an old apply record with an app count loads and the meta has no app count', async () => {
    localStorage.setItem(
        STORAGE_KEYS.blueprintApplies,
        JSON.stringify({'Dusk Ridge': {appliedAt: NOW - DAY, appCount: 18}})
    );
    vi.resetModules();
    const fresh = await import('../src/lib/stores/activeTheme.svelte');
    expect(fresh.getApplyRecord('Dusk Ridge')).toEqual({appliedAt: NOW - DAY});
    const text = await meta(
        blueprint({appOverrides: {kitty: {background: '#101010'}}})
    );
    expect(text).toBe('Saved 2 days ago · 1 override');
    expect(text).not.toMatch(/\bapps?\b/);
});

test('an override object with no keys does not count', async () => {
    const text = await meta(
        blueprint({name: 'Aether Night', appOverrides: {kitty: {}}})
    );
    expect(text).toBe('Saved 2 days ago');
});

test('the card shows the name as an h2, the strip and the terminal sample', async () => {
    const {target} = render(BlueprintCard, {
        blueprint: blueprint({name: 'Nord Snow'}),
        onedit: () => {},
        onapply: () => {},
        ondelete: () => {},
    });
    await settle();
    expect(target.querySelector('h2')?.textContent?.trim()).toBe('Nord Snow');
    expect(target.querySelectorAll('[data-color-strip] span')).toHaveLength(16);
    expect(target.querySelector('[data-terminal-art]')).not.toBeNull();
    expect(target.querySelector('[data-active-badge]')).toBeNull();
});

test.each([
    [30, 'Saved just now'],
    [5 * 60, 'Saved 5 minutes ago'],
    [3 * 3600, 'Saved 3 hours ago'],
    [1 * 86400, 'Saved yesterday'],
    [6 * 86400, 'Saved 6 days ago'],
    [7 * 86400, 'Saved last week'],
    [8 * 86400, 'Saved last week'],
    [21 * 86400, 'Saved 3 weeks ago'],
    [29 * 86400, 'Saved 4 weeks ago'],
    [30 * 86400, 'Saved last month'],
    [75 * 86400, 'Saved 2 months ago'],
    [400 * 86400, 'Saved last year'],
])('formatSavedAgo for %i seconds', (seconds, expected) => {
    expect(formatSavedAgo(NOW - seconds * 1000, NOW)).toBe(expected);
});

test('formatSavedAgo returns an empty string for a missing time', () => {
    expect(formatSavedAgo(0, NOW)).toBe('');
});
