import {beforeEach, expect, test, vi} from 'vitest';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {IsMacOS} from '../wailsjs/go/main/App';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
    IsMacOS: vi.fn(),
    PreviewExtractColors: vi.fn().mockResolvedValue(Array(16).fill('#000000')),
    ReadImageAsDataURL: vi.fn().mockResolvedValue(''),
    GetWallhavenConfig: vi.fn().mockResolvedValue({}),
}));

beforeEach(() => {
    theme.reset();
    theme.setWallpaperPath('/home/u/w/a.jpg');
    setCachedImage('/home/u/w/a.jpg', 'data:image/png;base64,AA');
    vi.stubGlobal(
        'ResizeObserver',
        class {
            observe() {}
            unobserve() {}
            disconnect() {}
        }
    );
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
});

async function header(mac: boolean) {
    vi.mocked(IsMacOS).mockResolvedValue(mac);
    const {target} = render(WallpaperEditor, {open: true, onclose: vi.fn()});
    await settle();
    return target.querySelector('header')!;
}

test('F-8: on macOS the top bar leaves 28 px for the window buttons, as the rail does', async () => {
    const bar = await header(true);
    expect(bar.className).toContain('pt-[28px]');
    expect(bar.className).not.toContain('pt-2');
});

test('F-8: on Linux the top bar keeps its layout', async () => {
    const bar = await header(false);
    expect(bar.className).toContain('pt-2');
    expect(bar.className).not.toContain('pt-[28px]');
});
