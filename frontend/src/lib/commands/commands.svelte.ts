import {
    setActiveTab,
    setKeymapOpen,
    setImageEditorOpen,
    setEditorView,
} from '$lib/stores/ui.svelte';
import {
    canAddPalette,
    getLookAvailability,
} from '$lib/stores/themeDocument.svelte';
import {addOtherPalette} from '$lib/actions/paletteActions.svelte';
import {
    getWallpaperPath,
    getLightMode,
    changePaletteMode,
    getIsApplying,
    getBasePalette,
    getBaseExtendedColors,
    getHistorySnapshot,
    restoreHistorySnapshot,
} from '$lib/stores/theme.svelte';
import {getCanUndo, getCanRedo, pushState} from '$lib/stores/history.svelte';
import {DEFAULT_ADJUSTMENTS} from '$lib/types/theme';
import {zoomIn, zoomOut, resetZoom} from '$lib/utils/zoom';
import {
    applyTheme,
    undoAction,
    redoAction,
    changeWallpaper,
    extractColors,
    saveThemeAsNew,
} from '$lib/actions/themeActions';
import {N_, t} from '$lib/i18n/i18n.svelte';

export type Command = {
    id: string;
    label: string;
    category: string;
    shortcut?: string;
    keywords?: string;
    run: () => void | Promise<void>;
    visible?: () => boolean;
    disabled?: () => string | undefined;
    colors?: string[];
};

const hasWallpaper = () => !!getWallpaperPath();

// The label and the category of a command in the active language. The
// palette searches the label, the category and the keywords. A translated
// command keeps its English label and category in the keywords, so an
// English search still finds it.
function translate(command: Command): Command {
    const label = t(command.label);
    const category = t(command.category);
    const english = [
        label === command.label ? '' : command.label,
        category === command.category ? '' : command.category,
    ]
        .filter(Boolean)
        .join(' ');
    if (!english) return command;
    return {
        ...command,
        label,
        category,
        keywords: [command.keywords, english].filter(Boolean).join(' '),
    };
}

// The commands of the palette. Call it in a `$derived` or in markup: the
// labels follow the active language.
export function buildCommands(): Command[] {
    const commands: Command[] = [
        {
            id: 'nav.editor',
            label: N_('Go to Editor'),
            category: N_('Navigate'),
            keywords: 'theme palette',
            run: () => setActiveTab('editor'),
        },
        {
            id: 'nav.wallhaven',
            label: N_('Go to Wallhaven'),
            category: N_('Navigate'),
            keywords: 'browse online wallpapers',
            run: () => setActiveTab('wallhaven'),
        },
        {
            id: 'nav.github',
            label: N_('Go to GitHub'),
            category: N_('Navigate'),
            keywords: 'repository wallpapers source',
            run: () => setActiveTab('github'),
        },
        {
            id: 'nav.local',
            label: N_('Go to Local'),
            category: N_('Navigate'),
            keywords: 'browse files',
            run: () => setActiveTab('local'),
        },
        {
            id: 'nav.favorites',
            label: N_('Go to Favorites'),
            category: N_('Navigate'),
            run: () => setActiveTab('favorites'),
        },
        {
            id: 'nav.blueprints',
            label: N_('Go to Blueprints'),
            category: N_('Navigate'),
            keywords: 'saved themes presets',
            run: () => setActiveTab('blueprints'),
        },
        {
            id: 'nav.system',
            label: N_('Go to Omarchy'),
            category: N_('Navigate'),
            keywords: 'themes omarchy',
            run: () => setActiveTab('system'),
        },
        {
            id: 'nav.settings',
            label: N_('Go to Settings'),
            category: N_('Navigate'),
            keywords: 'preferences wallpaper folder',
            run: () => setActiveTab('settings'),
        },

        {
            id: 'theme.apply',
            label: N_('Apply only'),
            category: N_('Theme'),
            shortcut: 'Ctrl+Enter',
            keywords: 'apply theme publish install',
            run: applyTheme,
            disabled: () =>
                getIsApplying() ? t('A theme is being applied') : undefined,
        },
        {
            id: 'theme.saveAs',
            label: N_('Save and apply as new theme...'),
            category: N_('Theme'),
            shortcut: 'Ctrl+J',
            keywords: 'name folder publish install',
            run: saveThemeAsNew,
            disabled: () =>
                getIsApplying() ? t('A theme is being applied') : undefined,
        },
        {
            id: 'theme.toggleLight',
            label: N_('Switch between light and dark mode'),
            category: N_('Theme'),
            keywords: 'invert appearance',
            run: () => changePaletteMode(!getLightMode()),
        },
        {
            id: 'theme.addPalette',
            label: getLightMode()
                ? N_('Add dark palette')
                : N_('Add light palette'),
            category: N_('Theme'),
            keywords: 'mode appearance',
            visible: canAddPalette,
            run: async () => {
                setActiveTab('editor');
                await addOtherPalette();
            },
        },
        {
            id: 'theme.resetAdjustments',
            label: N_('Reset palette adjustments'),
            category: N_('Theme'),
            keywords: 'revert sliders',
            run: () => {
                const snapshot = getHistorySnapshot();
                pushState(snapshot);
                restoreHistorySnapshot({
                    ...snapshot,
                    palette: [...getBasePalette()],
                    extendedColors: {...getBaseExtendedColors()},
                    adjustments: {...DEFAULT_ADJUSTMENTS},
                    paletteCurvePoints: [],
                    pendingAdjustment: null,
                });
            },
        },

        {
            id: 'edit.undo',
            label: N_('Undo'),
            category: N_('Edit'),
            shortcut: 'Ctrl+Z',
            run: undoAction,
            disabled: () => (getCanUndo() ? undefined : t('Nothing to undo')),
        },
        {
            id: 'edit.redo',
            label: N_('Redo'),
            category: N_('Edit'),
            shortcut: 'Ctrl+Shift+Z',
            run: redoAction,
            disabled: () => (getCanRedo() ? undefined : t('Nothing to redo')),
        },

        {
            id: 'wallpaper.change',
            label: N_('Change wallpaper…'),
            category: N_('Wallpaper'),
            keywords: 'open file browse image',
            run: changeWallpaper,
        },
        {
            id: 'wallpaper.extract',
            label: N_('Extract palette from wallpaper'),
            category: N_('Wallpaper'),
            keywords: 'colors generate',
            visible: hasWallpaper,
            run: extractColors,
        },
        {
            id: 'wallpaper.edit',
            label: N_('Open image editor'),
            category: N_('Wallpaper'),
            keywords: 'crop adjust filters rotate',
            visible: hasWallpaper,
            run: () => setImageEditorOpen(true),
        },

        {
            id: 'view.windows',
            label: N_('Show window settings'),
            category: N_('View'),
            keywords: 'gaps borders blur shadow opacity corners',
            visible: () => getLookAvailability() !== 'hidden',
            run: () => {
                setActiveTab('editor');
                setEditorView('windows');
            },
        },
        {
            id: 'view.colors',
            label: N_('Show colors'),
            category: N_('View'),
            keywords: 'palette editor',
            run: () => {
                setActiveTab('editor');
                setEditorView('colors');
            },
        },
        {
            id: 'view.zoomIn',
            label: N_('Zoom in'),
            category: N_('View'),
            shortcut: 'Ctrl++',
            run: zoomIn,
        },
        {
            id: 'view.zoomOut',
            label: N_('Zoom out'),
            category: N_('View'),
            shortcut: 'Ctrl+-',
            run: zoomOut,
        },
        {
            id: 'view.zoomReset',
            label: N_('Reset zoom'),
            category: N_('View'),
            shortcut: 'Ctrl+0',
            run: resetZoom,
        },
        {
            id: 'view.keymap',
            label: N_('Show keyboard shortcuts'),
            category: N_('View'),
            shortcut: 'Ctrl+K',
            keywords: 'help',
            run: () => setKeymapOpen(true),
        },
    ];
    return commands.map(translate);
}
