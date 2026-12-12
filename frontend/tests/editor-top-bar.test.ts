import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import EditorTopBar from '../src/lib/components/layout/EditorTopBar.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {DEFAULT_ADJUSTMENTS} from '../src/lib/types/theme';
import {button, render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({}));
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));

beforeEach(() => {
    theme.reset();
    ui.setLivePending(false);
    ui.setLiveApply(false);
});

const subtitle = (t: HTMLElement) => t.querySelector('header p')?.textContent;

test('the subtitle reads the file, the lower case mode and adjusted', async () => {
    const {target} = render(EditorTopBar, {});
    expect(subtitle(target)).toBe('No wallpaper');
    theme.setWallpaperPath('/home/u/Pictures/aether-dark.jpg');
    flushSync();
    expect(subtitle(target)).toBe('aether-dark.jpg');
    theme.setLastExtractedPath(theme.getWallpaperPath());
    flushSync();
    expect(subtitle(target)).toBe('aether-dark.jpg · auto detect');
    theme.setAdjustments({...DEFAULT_ADJUSTMENTS, brightness: 5});
    flushSync();
    expect(subtitle(target)).toBe('aether-dark.jpg · auto detect · adjusted');
});

test('the editor marks changes that are missing from the desktop', async () => {
    const {target} = render(EditorTopBar, {});
    expect(target.textContent).not.toContain('Not applied');
    theme.markApplied();
    flushSync();
    expect(target.textContent).not.toContain('Not applied');
    theme.setColor(1, '#abcdef');
    flushSync();
    expect(target.textContent).toContain('Not applied');
});

test('the controls are in the order of the spec', async () => {
    const {target} = render(EditorTopBar, {});
    const labels = [...target.querySelectorAll('header button')].map(
        b =>
            b.getAttribute('aria-label') ||
            b.textContent?.replace(/\s+/g, ' ').trim()
    );
    expect(labels).toEqual([
        'Undo',
        'Redo',
        'Search commands',
        'Live apply',
        'Save blueprint',
        'More actions',
        'Apply theme',
        'More apply options',
    ]);
});

test('the Live apply switch reads Syncing while a live apply waits', async () => {
    const {target} = render(EditorTopBar, {});
    const sw = target.querySelector<HTMLElement>('[role="switch"]')!;
    expect(sw.getAttribute('aria-checked')).toBe('false');
    expect(sw.textContent).toContain('Live apply');
    ui.setLiveApply(true);
    ui.setLivePending(true);
    flushSync();
    expect(sw.getAttribute('aria-checked')).toBe('true');
    expect(sw.textContent).toContain('Syncing');
});

test('the More actions menu holds the export and the destructive items', async () => {
    const {target} = render(EditorTopBar, {});
    button(target, 'More actions').click();
    await settle();
    const items = [...target.querySelectorAll('[role="menuitem"]')].map(
        el => el.querySelector('span')?.textContent ?? el.textContent?.trim()
    );
    expect(items).toEqual([
        'Export theme…',
        'Revert system theme…',
        'Reset editor…',
    ]);
});
