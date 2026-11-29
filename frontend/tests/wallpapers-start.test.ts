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
    '../src/lib/components/layout/ActionBar.svelte',
    () => import('./Empty.svelte')
);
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
    theme.reset();
    scrollIntoView.mockReset();
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
        configurable: true,
        value: scrollIntoView,
    });
});

const pressed = (target: HTMLElement) =>
    [
        ...target.querySelectorAll(
            '[aria-label="Source"] [aria-pressed="true"]'
        ),
    ].map(el => el.textContent?.trim());

// This file never calls setWallpaperSource. The store keeps its start value.
test('the first open of Wallpapers selects Wallhaven', async () => {
    const {target} = render(App, {});
    await settle();
    ui.setScreen('wallpapers');
    await settle();
    expect(pressed(target)).toEqual(['Wallhaven']);
    expect(ui.getActiveTab()).toBe('wallhaven');
});
