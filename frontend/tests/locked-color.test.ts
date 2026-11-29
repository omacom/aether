import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import App from '../src/App.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {registerShortcut} from '../src/lib/utils/keyboard';
import ColorPickerDialog from '../src/lib/components/color-picker/ColorPickerDialog.svelte';
import WallpaperHero from '../src/lib/components/editor/WallpaperHero.svelte';
import {render, settle} from './setup';

const omarchy = {available: false};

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
    ComputeVariables: vi.fn().mockResolvedValue({}),
    GeneratePaletteFromColor: vi.fn(),
}));
vi.mock('../wailsjs/runtime/runtime', () => ({
    WindowShow: vi.fn(),
    WindowSetBackgroundColour: vi.fn(),
    EventsOn: vi.fn(),
}));

vi.mock('../src/lib/stores/imagecache.svelte', () => ({
    getCachedFullImage: (path: string) => path,
    loadFullImage: vi.fn(),
    isPending: () => false,
}));

const LOCKED = 4;

beforeEach(() => {
    theme.reset();
    ui.closeColorPicker();
    ui.setScreen('editor');
    theme.setWallpaperPath('/wall.png');
    theme.setLockedColor(LOCKED, true);
    ui.openColorPicker(LOCKED);
    while (ui.getToastQueueDepth()) ui.dismissCurrentToast();
});

test('T-1: Shift+V with a hex on the clipboard does not change a locked color', async () => {
    Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: {readText: vi.fn().mockResolvedValue('#123456')},
    });
    render(App, {});
    await settle();
    const call = vi
        .mocked(registerShortcut)
        .mock.calls.find(([combo]) => combo === 'shift+v')!;
    const before = theme.getPalette()[LOCKED];
    call[1](new KeyboardEvent('keydown'));
    await settle();
    expect(theme.getPalette()[LOCKED]).toBe(before);
    expect(ui.getToastMessage()).toBe('Color is locked');

    theme.setLockedColor(LOCKED, false);
    call[1](new KeyboardEvent('keydown'));
    await settle();
    expect(theme.getPalette()[LOCKED]).toBe('#123456');
});

test('T-1: the eyedropper button of the inspector is disabled for a locked color', async () => {
    const {target} = render(ColorPickerDialog, {});
    await settle();
    const eyedropper = target.querySelector<HTMLButtonElement>(
        'button[aria-label="Pick color from wallpaper"]'
    )!;
    expect(eyedropper.disabled).toBe(true);
    theme.setLockedColor(LOCKED, false);
    await settle();
    expect(eyedropper.disabled).toBe(false);
});

test('T-1: a pick on the hero does not change a locked color', async () => {
    Object.defineProperty(HTMLImageElement.prototype, 'naturalWidth', {
        configurable: true,
        get: () => 100,
    });
    Object.defineProperty(HTMLImageElement.prototype, 'naturalHeight', {
        configurable: true,
        get: () => 100,
    });
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
        left: 0,
        top: 0,
        width: 100,
        height: 100,
        right: 100,
        bottom: 100,
        x: 0,
        y: 0,
        toJSON: () => ({}),
    });
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({
        drawImage: vi.fn(),
        getImageData: () => ({data: [1, 2, 3, 255]}),
        fillRect: vi.fn(),
    } as unknown as CanvasRenderingContext2D);
    const {target} = render(WallpaperHero, {});
    await settle();
    const before = theme.getPalette()[LOCKED];
    ui.setEyedropperActive(true);
    await settle();
    const pick = () =>
        target.querySelector<HTMLElement>('.cursor-crosshair')!.dispatchEvent(
            new MouseEvent('click', {
                bubbles: true,
                clientX: 10,
                clientY: 10,
            })
        );
    pick();
    await settle();
    expect(theme.getPalette()[LOCKED]).toBe(before);
    expect(ui.getToastMessage()).toBe('Color is locked');
    expect(ui.getEyedropperActive()).toBe(false);

    theme.setLockedColor(LOCKED, false);
    ui.setEyedropperActive(true);
    await settle();
    pick();
    await settle();
    expect(theme.getPalette()[LOCKED]).toBe('#010203');
});
