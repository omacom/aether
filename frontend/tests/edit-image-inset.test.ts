import {beforeEach, expect, test, vi} from 'vitest';
import WallpaperEditor from '../src/lib/components/wallpaper-editor/WallpaperEditor.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {render, settle} from './setup';

vi.mock('../wailsjs/go/main/App', () => ({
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

async function header() {
    const {target} = render(WallpaperEditor, {open: true, onclose: vi.fn()});
    await settle();
    return target.querySelector('header')!;
}

test('F-8: the top bar keeps its layout', async () => {
    const bar = await header();
    expect(bar.className).toContain('pt-2');
    expect(bar.className).not.toContain('pt-[28px]');
});
