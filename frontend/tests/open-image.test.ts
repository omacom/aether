import {beforeEach, expect, test, vi} from 'vitest';
import App from '../src/App.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {
    ExtractColors,
    GetInitialState,
    HandleDroppedFiles,
    TakeOpenImage,
} from '../bindings/aether/app';
import {Events} from '@wailsio/runtime';
import {deferred, render, settle} from './setup';

vi.mock(
    '../src/lib/components/screens/EditorScreen.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/screens/SettingsScreen.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/Rail.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/ApplySaveDialog.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/favorites/ExportProgress.svelte',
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
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));
vi.mock('../bindings/aether/app', () => ({
    GetInitialState: vi.fn(),
    GetFocusTab: vi.fn().mockResolvedValue(''),
    GetThemeColors: vi.fn().mockResolvedValue({}),
    SyncState: vi.fn().mockResolvedValue(undefined),
    ComputeVariables: vi.fn().mockResolvedValue({}),
    HandleDroppedFiles: vi.fn(async (paths: string[]) => paths[0]),
    ExtractColors: vi.fn(),
    TakeOpenImage: vi.fn(),
}));
vi.mock('@wailsio/runtime', () => ({
    Window: {Show: vi.fn()},
    Events: {On: vi.fn(() => () => {})},
}));

const EXTRACTED = Array.from(
    {length: 16},
    (_, i) => `#${i.toString(16).repeat(6)}`
);

beforeEach(() => {
    vi.clearAllMocks();
    theme.reset();
    ui.setScreen('editor');
    vi.mocked(GetInitialState).mockResolvedValue({} as never);
    vi.mocked(ExtractColors).mockResolvedValue(EXTRACTED);
    vi.mocked(TakeOpenImage).mockResolvedValue('');
});

async function start() {
    const view = render(App, {});
    await vi.waitFor(() => expect(TakeOpenImage).toHaveBeenCalled());
    await settle();
    return view;
}

function emit(name: string, data?: unknown) {
    const call = vi
        .mocked(Events.On)
        .mock.calls.findLast(([registered]) => registered === name)!;
    call[1]({name, data} as never);
}

function openEvent() {
    emit('open-image');
}

// An edited editor, so that a difference between the 2 paths shows.
function edit() {
    theme.setWallpaperPath('/old.png');
    theme.setLockedColor(4, true);
    theme.setAdjustments({...theme.getAdjustments(), vibrance: 20});
    theme.setAppOverrides({kitty: {red: '#ff0000'}});
    theme.setLastExtractedPath('/old.png');
}

function snapshot() {
    return JSON.stringify({
        wallpaper: theme.getWallpaperPath(),
        palette: theme.getPalette(),
        overrides: theme.getAppOverrides(),
        locks: theme.getLockedColors(),
        adjustments: theme.getAdjustments(),
        screen: ui.getScreen(),
    });
}

async function openBy(how: 'drop' | 'open', firstImage: boolean) {
    theme.reset();
    localStorage.clear();
    const view = await start();
    edit();
    ui.setScreen('settings');
    if (!firstImage) theme.setLockedColor(5, true);
    if (how === 'drop') {
        emit('files-dropped', ['/new.png']);
    } else {
        vi.mocked(TakeOpenImage).mockResolvedValueOnce('/new.png');
        openEvent();
    }
    await vi.waitFor(() => expect(theme.getWallpaperPath()).toBe('/new.png'));
    await settle();
    await settle();
    const result = snapshot();
    await view.destroy();
    vi.clearAllMocks();
    return result;
}

test('an open event changes the editor the same as a file drop', async () => {
    const dropped = await openBy('drop', true);
    const opened = await openBy('open', true);
    expect(opened).toBe(dropped);
    expect(JSON.parse(opened).screen).toBe('editor');
});

test('the image from the command line opens after the initial state', async () => {
    const initial = deferred<never>();
    vi.mocked(GetInitialState).mockReturnValue(initial.promise);
    // The answer comes 1 timer turn later, as from the backend. Vitest can give
    // the real module to 2 dynamic imports that run at the same time.
    vi.mocked(TakeOpenImage).mockImplementationOnce(
        () => new Promise(r => setTimeout(r, 50, '/cli.png')) as never
    );
    render(App, {});
    await settle();
    // The image stays in Go while the frontend loads.
    expect(TakeOpenImage).not.toHaveBeenCalled();

    initial.resolve({wallpaperPath: '/restored.png'} as never);
    await vi.waitFor(() => expect(theme.getWallpaperPath()).toBe('/cli.png'));
    expect(HandleDroppedFiles).toHaveBeenCalledWith(['/cli.png']);
});

test('a start with no image and an empty event change nothing', async () => {
    await start();
    const before = snapshot();
    openEvent();
    await settle();
    await settle();
    expect(snapshot()).toBe(before);
    expect(HandleDroppedFiles).not.toHaveBeenCalled();
});
