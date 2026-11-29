import {setActiveTab, showToast} from '$lib/stores/ui.svelte';
import type {omarchy} from '../../../wailsjs/go/models';
import {
    setPalette,
    setExtendedColors,
    setNativeColors,
    setIconTheme,
    setWallpaperPath,
    setWallpaperBlur,
    setLightMode,
    setAdditionalImages,
    setAppOverrides,
} from '$lib/stores/theme.svelte';

export type ImportFileType = 'base16' | 'toml' | 'blueprint';

// Opens a file dialog and loads the chosen theme file into the editor.
// Nothing is applied. Returns true when the editor received new colors.
export async function importThemeFile(
    fileType: ImportFileType
): Promise<boolean> {
    try {
        const {ImportFileDialog} = await import('../../../wailsjs/go/main/App');
        const result = await ImportFileDialog(fileType);
        if (!(result?.colors?.length >= 16)) {
            showToast('Import returned no colors');
            return false;
        }
        setPalette(result.colors);
        setExtendedColors(result.extendedColors ?? {});
        setNativeColors(result.nativeColors ?? {});
        setIconTheme(result.iconTheme, true);
        if (result.wallpaperPath) setWallpaperPath(result.wallpaperPath);
        setWallpaperBlur(!!result.wallpaperBlur, true);
        if (result.lightMode !== undefined) setLightMode(result.lightMode);
        showToast(`Imported: ${result.name || fileType}`);
        return true;
    } catch (e: any) {
        // The dialog reports a cancel as an error. That is not a failure.
        if (e?.message?.includes('cancelled')) return false;
        console.error('Import error:', e);
        showToast('Import failed: ' + (e?.message || JSON.stringify(e)));
        return false;
    }
}

// The `Edit` button of a system theme card. It copies the colors, the icons
// and the wallpapers into the editor. It writes no file in the theme folder.
// Returns true when the editor received the colors.
export function loadSystemThemeIntoEditor(theme: omarchy.Theme): boolean {
    if (!(theme.colors?.length >= 16)) return false;
    setPalette(theme.colors);
    setExtendedColors(theme.extendedColors ?? {});
    setNativeColors(theme.nativeColors ?? {});
    setIconTheme(theme.iconTheme, true);
    if (theme.mode) setLightMode(theme.mode === 'light');
    setWallpaperPath(theme.wallpapers?.[0] ?? '');
    setAdditionalImages(theme.wallpapers?.slice(1) ?? []);
    setAppOverrides({});
    setActiveTab('editor');
    showToast(`Loaded theme: ${theme.name}`);
    return true;
}
