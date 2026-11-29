import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import EditorScreen from '../src/lib/components/screens/EditorScreen.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {
    reloadSavedThemeFolders,
    setSavedThemeFolder,
} from '../src/lib/stores/themeFolders.svelte';
import {STORAGE_KEYS} from '../src/lib/constants/storage';
import {render, settle} from './setup';

vi.mock(
    '../src/lib/components/layout/ActionBar.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/TargetAppsStrip.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/editor/ThemeEditor.svelte',
    () => import('./Empty.svelte')
);
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyAvailable: () => false,
}));
vi.mock('../wailsjs/go/main/App', () => ({}));

beforeEach(() => {
    theme.reset();
    reloadSavedThemeFolders();
});

const title = (target: HTMLElement) => target.querySelector('h1')?.textContent;

test('the title reads the folder that the last save used for the wallpaper', async () => {
    localStorage.setItem(
        STORAGE_KEYS.savedThemeFolders,
        JSON.stringify({'/a.png': 'dusk-ridge', '/b.png': 'other'})
    );
    reloadSavedThemeFolders();
    theme.setWallpaperPath('/a.png');
    const {target} = render(EditorScreen, {});
    await settle();
    expect(title(target)).toBe('dusk-ridge');
});

test('the title reads Untitled theme without an entry or a wallpaper', async () => {
    const {target} = render(EditorScreen, {});
    await settle();
    expect(title(target)).toBe('Untitled theme');
    theme.setWallpaperPath('/none.png');
    flushSync();
    expect(title(target)).toBe('Untitled theme');
});

test('the title follows a wallpaper change and a new save', async () => {
    localStorage.setItem(
        STORAGE_KEYS.savedThemeFolders,
        JSON.stringify({'/a.png': 'dusk-ridge'})
    );
    reloadSavedThemeFolders();
    theme.setWallpaperPath('/a.png');
    const {target} = render(EditorScreen, {});
    await settle();
    theme.setWallpaperPath('/c.png');
    flushSync();
    expect(title(target)).toBe('Untitled theme');
    setSavedThemeFolder('/c.png', 'new-name');
    flushSync();
    expect(title(target)).toBe('new-name');
    expect(
        JSON.parse(localStorage.getItem(STORAGE_KEYS.savedThemeFolders)!)
    ).toEqual({'/a.png': 'dusk-ridge', '/c.png': 'new-name'});
});
