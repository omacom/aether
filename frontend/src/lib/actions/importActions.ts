import {setActiveTab, showToast} from '$lib/stores/ui.svelte';
import {t, tn} from '$lib/i18n/i18n.svelte';
import {noteLoaded} from '$lib/stores/activeTheme.svelte';
import {applyTheme} from '$lib/actions/themeActions';
import {isValidHex} from '$lib/utils/color';
import type * as base16 from '../../../bindings/aether/internal/base16/models';
import type * as omarchy from '../../../bindings/aether/internal/omarchy/models';
import {
    setPalette,
    setExtendedColors,
    setNativeColors,
    setWallpaperPath,
    setWallpaperBlur,
    setLightMode,
    setAdditionalImages,
    setAppOverrides,
    getThemeSignature,
    getThemeRevision,
    clearThemeDocument,
    openThemeDocument,
    adoptThemeFiles,
} from '$lib/stores/theme.svelte';
import {
    loadThemeForEditing,
    readThemeFileError,
    readThemeFiles,
} from '$lib/actions/themeBackend';

export type ImportFileType = 'base16' | 'toml' | 'blueprint';

export type ImportResultFields = {
    colors: string[];
    extendedColors?: Record<string, string> | null;
    nativeColors?: Record<string, string> | null;
    wallpaperPath?: string;
    wallpaperBlur?: boolean;
    lightMode?: boolean;
    // Only the colors of a theme.toml were imported (C14).
    fromThemeToml?: boolean;
};

// Puts the result of a Base16, colors or blueprint import into the editor.
// The file import and the Base16 presets share it, so the 2 paths give the
// same editor state for the same scheme. `newTheme` drops the source, the other
// palette and the settings of the open theme. A color import keeps them (C28).
export function applyImportResult(
    result: ImportResultFields,
    newTheme = false
): void {
    setPalette(result.colors);
    if (newTheme) clearThemeDocument();
    setExtendedColors(result.extendedColors ?? {});
    setNativeColors(result.nativeColors ?? {});
    if (result.wallpaperPath) setWallpaperPath(result.wallpaperPath);
    setWallpaperBlur(!!result.wallpaperBlur, true);
    if (result.lightMode !== undefined) setLightMode(result.lightMode);
}

// Opens a file dialog and loads the chosen theme file into the editor.
// Nothing is applied. Returns true when the editor received new colors.
export async function importThemeFile(
    fileType: ImportFileType
): Promise<boolean> {
    try {
        const {ImportFileDialog} = await import('../../../bindings/aether/app');
        const result = await ImportFileDialog(fileType);
        if (!result?.colors?.some(isValidHex)) {
            showToast(t('Import returned no colors'));
            return false;
        }
        const fields: ImportResultFields = {
            colors: result.colors,
            extendedColors: (result.extendedColors ?? {}) as Record<
                string,
                string
            >,
            nativeColors: (result.nativeColors ?? {}) as Record<string, string>,
            wallpaperPath: result.wallpaperPath,
            wallpaperBlur: result.wallpaperBlur,
            lightMode: result.lightMode,
            fromThemeToml: result.fromThemeToml,
        };
        applyImportResult(fields, fileType === 'blueprint');
        // A blueprint brings its other palette, settings and notices along.
        if (fileType === 'blueprint') {
            if (result.additionalImages)
                setAdditionalImages(result.additionalImages);
            adoptThemeFiles(readThemeFiles(result));
        }
        if (fields.fromThemeToml)
            showToast(t('Imported the colors only from theme.toml'));
        else
            showImportResult(
                'imported',
                result.name || fileType,
                result.colors
            );
        return true;
    } catch (e: any) {
        // The dialog reports a cancel as an error. That is not a failure.
        if (e?.message?.includes('cancelled')) return false;
        console.error('Import error:', e);
        showToast(
            t('Import failed: {error}', {
                error: e?.message || JSON.stringify(e),
            })
        );
        return false;
    }
}

// The toast after an import or a theme load. It counts the colors that
// Aether filled in.
function showImportResult(
    kind: 'imported' | 'loaded',
    name: string,
    colors: string[]
) {
    const missing = 16 - colors.slice(0, 16).filter(isValidHex).length;
    if (kind === 'imported') {
        showToast(
            missing
                ? tn(
                      'Imported: {name}. Aether filled {count} missing color.',
                      'Imported: {name}. Aether filled {count} missing colors.',
                      missing,
                      {name}
                  )
                : t('Imported: {name}', {name})
        );
        return;
    }
    showToast(
        missing
            ? tn(
                  'Loaded theme: {name}. Aether filled {count} missing color.',
                  'Loaded theme: {name}. Aether filled {count} missing colors.',
                  missing,
                  {name}
              )
            : t('Loaded theme: {name}', {name})
    );
}

let loadSequence = 0;

async function loadThemeFile(theme: omarchy.Theme): Promise<boolean> {
    const sequence = ++loadSequence;
    const revision = getThemeRevision();
    // A later load or edit wins over a slow answer.
    const isCurrent = () =>
        sequence === loadSequence && revision === getThemeRevision();
    try {
        const loaded = await loadThemeForEditing(theme.name);
        if (!isCurrent()) return false;
        if (
            !openThemeDocument(loaded, {
                applyBlocked: theme.canApply === false,
            })
        ) {
            showToast(t('This theme has no editable colors.'));
            return false;
        }
        setActiveTab('editor');
        showImportResult(
            'loaded',
            theme.name,
            loaded.palettes[loaded.shownMode]!.palette
        );
        return true;
    } catch (error) {
        if (!isCurrent()) return false;
        console.warn('LoadThemeForEditing failed:', error);
        showToast(
            readThemeFileError(error)?.code === 'damaged'
                ? t('theme.toml is damaged')
                : t('This theme has no editable colors.')
        );
        return false;
    }
}

// The `Edit` button of a system theme card. It copies the colors and the
// wallpapers into the editor. It writes no file in the theme folder.
// Returns true when the editor received the colors. A theme with a theme.toml
// loads through the backend, so its answer comes later.
export function loadSystemThemeIntoEditor(
    theme: omarchy.Theme
): boolean | Promise<boolean> {
    if (theme.hasThemeToml) return loadThemeFile(theme);
    loadSequence++;
    if (!theme.colors?.some(isValidHex)) {
        showToast(t('This theme has no editable colors.'));
        return false;
    }
    setPalette(theme.colors);
    clearThemeDocument();
    setExtendedColors((theme.extendedColors ?? {}) as Record<string, string>);
    setNativeColors((theme.nativeColors ?? {}) as Record<string, string>);
    if (theme.mode) setLightMode(theme.mode === 'light');
    setWallpaperPath(theme.wallpapers?.[0] ?? '');
    setAdditionalImages(theme.wallpapers?.slice(1) ?? []);
    setAppOverrides({});
    setActiveTab('editor');
    showImportResult('loaded', theme.name, theme.colors);
    return true;
}

// What the `main` Base16 file import returns for a scheme: no extended or
// native colors, the same wallpaper, blur off and
// light mode for a light scheme. Nothing is written to a file.
function loadBase16Preset(preset: base16.Preset): boolean {
    if (!preset.colors || preset.colors.length < 16) return false;
    applyImportResult(
        {
            colors: preset.colors,
            extendedColors: {},
            nativeColors: {},
            wallpaperPath: '',
            wallpaperBlur: false,
            lightMode: preset.lightMode,
        },
        true
    );
    noteLoaded({kind: 'base16', id: preset.id}, getThemeSignature());
    return true;
}

// The `Edit` button of a Base16 preset card.
export function editBase16Preset(preset: base16.Preset): boolean {
    if (!loadBase16Preset(preset)) {
        showToast(t('Import returned no colors'));
        return false;
    }
    setActiveTab('editor');
    showToast(t('Imported: {name}', {name: preset.name}));
    return true;
}

// The `Apply` button of a Base16 preset card: load the colors as `Edit` does,
// stay on the Library, then run `Apply only`.
export async function applyBase16Preset(preset: base16.Preset): Promise<void> {
    if (!loadBase16Preset(preset)) {
        showToast(t('Import returned no colors'));
        return;
    }
    await applyTheme();
}
