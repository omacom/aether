import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import App from '../src/App.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {buildCommands} from '../src/lib/commands/commands.svelte';
import {GetFocusTab} from '../wailsjs/go/main/App';
import {render, settle} from './setup';

const {omarchy} = vi.hoisted(() => ({omarchy: {available: false}}));

// The shell, the rail, the top bars and the source switch stay real. The
// bodies of the screens and the unrelated dialogs are stand-ins.
vi.mock(
    '../src/lib/components/layout/TargetAppsStrip.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/ReleaseIndicator.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/AboutView.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/ApplySaveDialog.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/editor/ThemeEditor.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/wallpapers/AllSource.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/wallhaven/WallhavenBrowser.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/github/GitHubBrowser.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/local/LocalBrowser.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/favorites/FavoritesView.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/favorites/ExportProgress.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/blueprints/BlueprintsView.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/blueprints/OmarchyThemes.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/settings/SettingsView.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/sidebar/NeovimThemes.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/sidebar/TemplateToggles.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/shared/Toast.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/shared/KeymapDialog.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/shared/CommandPalette.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/ExternalImportDialog.svelte',
    () => import('./Empty.svelte')
);
vi.mock('../src/lib/utils/browser', () => ({prefersReducedMotion: () => true}));
vi.mock('../src/lib/utils/keyboard', () => ({
    initKeyboardShortcuts: vi.fn(),
    registerShortcut: vi.fn(),
}));
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyAvailable: () => omarchy.available,
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));
vi.mock('../wailsjs/go/main/App', () => ({
    GetInitialState: vi.fn().mockResolvedValue({}),
    GetFocusTab: vi.fn().mockResolvedValue(''),
    GetThemeColors: vi.fn().mockResolvedValue({}),
    SyncState: vi.fn().mockResolvedValue(undefined),
    GetSettings: vi.fn().mockResolvedValue({}),
    IsMacOS: vi.fn().mockResolvedValue(false),
    ListBlueprints: vi.fn().mockResolvedValue([]),
}));
vi.mock('../wailsjs/runtime/runtime', () => ({
    WindowShow: vi.fn(),
    WindowSetBackgroundColour: vi.fn(),
    EventsOn: vi.fn(),
}));

const scrollIntoView = vi.fn();

beforeEach(() => {
    vi.mocked(GetFocusTab).mockReset().mockResolvedValue('');
    omarchy.available = false;
    ui.setActiveTab('editor');
    ui.setWallpaperSource('wallhaven');
    theme.reset();
    scrollIntoView.mockReset();
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
        configurable: true,
        value: scrollIntoView,
    });
});

const h1 = (target: HTMLElement) => target.querySelector('h1')?.textContent;
const current = (target: HTMLElement) =>
    [...target.querySelectorAll('[aria-current="page"]')].map(el =>
        (el.getAttribute('aria-label') ?? el.textContent ?? '').trim()
    );
const pressed = (target: HTMLElement) =>
    [
        ...target.querySelectorAll(
            '[aria-label="Source"] [aria-selected="true"]'
        ),
    ].map(el => el.textContent?.trim());

async function start(tab: string) {
    vi.mocked(GetFocusTab).mockResolvedValue(tab);
    const view = render(App, {});
    await settle();
    await settle();
    return view;
}

test.each([
    ['editor', 'Editor', 'Untitled theme'],
    ['settings', 'Settings', 'Settings'],
    ['about', 'Settings', 'Settings'],
])('--tab %s opens the %s screen', async (tab, rail, title) => {
    const {target} = await start(tab);
    expect(h1(target)).toBe(title);
    expect(current(target)).toEqual([rail === 'Settings' ? 'Settings' : rail]);
});

test.each([
    ['wallhaven', 'Wallhaven'],
    ['github', 'GitHub'],
    ['local', 'Local'],
    ['favorites', 'Favorites'],
])('--tab %s opens Wallpapers with that source', async (tab, label) => {
    const {target} = await start(tab);
    expect(h1(target)).toBe('Wallpapers');
    expect(current(target)).toEqual(['Wallpapers']);
    expect(pressed(target)).toEqual([label]);
    expect(ui.getActiveTab()).toBe(tab);
});

test('--tab blueprints opens Library with My blueprints', async () => {
    const {target} = await start('blueprints');
    expect(h1(target)).toBe('Library');
    expect(current(target)).toEqual(['Library']);
    expect(ui.getLibraryTab()).toBe('blueprints');
    expect(
        target
            .querySelector('[aria-label="Library"] [aria-selected="true"]')
            ?.textContent?.replace(/[\d,]+$/, '')
    ).toBe('My blueprints');
});

test('--tab system opens Library with System themes on Omarchy', async () => {
    omarchy.available = true;
    const {target} = await start('system');
    expect(h1(target)).toBe('Library');
    expect(ui.getLibraryTab()).toBe('system');
    expect(
        target
            .querySelector('[aria-label="Library"] [aria-selected="true"]')
            ?.textContent?.replace(/[\d,]+$/, '')
    ).toBe('System themes');
});

test('--tab system opens the Editor without Omarchy', async () => {
    const {target} = await start('system');
    expect(ui.getScreen()).toBe('editor');
    expect(h1(target)).toBe('Untitled theme');
});

test('--tab about opens Settings and scrolls About into view', async () => {
    await start('about');
    expect(ui.getSettingsAnchor()).toBe('about');
    expect(ui.getActiveTab()).toBe('about');
    expect(scrollIntoView).toHaveBeenCalled();
});

test('--tab settings does not scroll to a section', async () => {
    await start('settings');
    expect(ui.getSettingsAnchor()).toBe('');
    expect(scrollIntoView).not.toHaveBeenCalled();
});

test.each([
    ['nav.editor', 'editor'],
    ['nav.wallhaven', 'wallhaven'],
    ['nav.github', 'github'],
    ['nav.local', 'local'],
    ['nav.favorites', 'favorites'],
    ['nav.blueprints', 'blueprints'],
    ['nav.system', 'system'],
    ['nav.settings', 'settings'],
])('command %s shows the screen of tab %s', async (id, tab) => {
    const {target} = await start('');
    ui.setActiveTab(tab === 'editor' ? 'about' : 'editor');
    flushSync();
    buildCommands()
        .find(c => c.id === id)!
        .run();
    await settle();
    expect(ui.getActiveTab()).toBe(tab);
    const screens: Record<string, string> = {
        editor: 'Untitled theme',
        settings: 'Settings',
        blueprints: 'Library',
        system: 'Library',
    };
    expect(h1(target)).toBe(screens[tab] ?? 'Wallpapers');
});

test('rail items switch screens and mark the current item', async () => {
    const {target} = await start('');
    const click = (label: string) => {
        [...target.querySelectorAll<HTMLButtonElement>('nav button')]
            .find(
                b =>
                    b.getAttribute('aria-label') === label ||
                    b.textContent?.trim() === label
            )!
            .click();
        flushSync();
    };
    click('Wallpapers');
    expect(h1(target)).toBe('Wallpapers');
    expect(current(target)).toEqual(['Wallpapers']);
    click('Library');
    expect(h1(target)).toBe('Library');
    expect(current(target)).toEqual(['Library']);
    click('Settings');
    expect(h1(target)).toBe('Settings');
    expect(current(target)).toEqual(['Settings']);
    click('Editor');
    expect(ui.getScreen()).toBe('editor');
    expect(current(target)).toEqual(['Editor']);
});

test('the rail ? button opens the keymap and has an accessible name', async () => {
    const {target} = await start('');
    const help = target.querySelector<HTMLButtonElement>(
        'nav[aria-label="Main"] button[aria-label="Keyboard shortcuts"]'
    )!;
    expect(help).not.toBeNull();
    expect(
        target.querySelector(
            'nav[aria-label="Main"] button[aria-label="Settings"]'
        )
    ).not.toBeNull();
    help.click();
    flushSync();
    expect(ui.getKeymapOpen()).toBe(true);
    ui.setKeymapOpen(false);
});

test('Rescan and Go to editor texts of the old footer no longer exist', async () => {
    const {target} = await start('local');
    expect(target.textContent).not.toContain('Go to editor');
});
