<script lang="ts">
    import {onMount} from 'svelte';
    import EditorScreen from '$lib/components/screens/EditorScreen.svelte';
    import Toast from '$lib/components/shared/Toast.svelte';
    import KeymapDialog from '$lib/components/shared/KeymapDialog.svelte';
    import {
        applyBackendSnapshot,
        redo,
        saveTheme,
        startEditorSync,
        undo,
        type EditorSnapshotLike,
    } from '$lib/stores/editor.svelte';
    import {getKeymapOpen, pulseMcp, setKeymapOpen, toggleKeymap} from '$lib/stores/ui.svelte';
    import {initKeyboardShortcuts, registerShortcut} from '$lib/utils/keyboard';
    import {bestInk, contrastInk, hexToRgb, isLightRgb, wcagAlphaForContrast} from '$lib/utils/color';
    import {resetZoom, setZoom, getZoom, zoomIn, zoomOut} from '$lib/utils/zoom';
    import {STORAGE_KEYS} from '$lib/constants/storage';
    import {GetEditorState, GetThemeColors} from '../wailsjs/go/main/App';
    import {EventsOff, EventsOn, WindowSetBackgroundColour, WindowShow} from '../wailsjs/runtime/runtime';

    const BG_SECONDARY_SHIFT = 10;
    const OVERLAY_TOKENS: ReadonlyArray<[string, number, number]> = [
        ['--color-bg-surface', 0.03, 0.035],
        ['--color-bg-elevated', 0.065, 0.075],
        ['--color-bg-hover', 0.05, 0.055],
        ['--color-border', 0.11, 0.075],
        ['--color-border-focus', 0.28, 0.2],
    ];
    const FG_SECONDARY_ALPHA = 0.74;
    const FG_DIMMED_ALPHA = 0.52;

    function applyThemeColors(colors: Record<string, string>) {
        const root = document.documentElement;
        for (const [name, value] of Object.entries(colors)) {
            root.style.setProperty(`--aether-${name}`, value);
        }
        const bg = colors.background ? hexToRgb(colors.background) : null;
        if (bg) {
            const light = isLightRgb(bg.r, bg.g, bg.b);
            const shift = light ? -BG_SECONDARY_SHIFT : BG_SECONDARY_SHIFT;
            const clamp = (n: number) => Math.max(0, Math.min(255, n));
            const overlay = light ? '0, 0, 0' : '255, 255, 255';
            root.style.setProperty('--color-bg-primary', colors.background);
            root.style.setProperty(
                '--color-bg-secondary',
                `rgb(${clamp(bg.r + shift)}, ${clamp(bg.g + shift)}, ${clamp(bg.b + shift)})`
            );
            for (const [token, lightA, darkA] of OVERLAY_TOKENS) {
                root.style.setProperty(token, `rgba(${overlay}, ${light ? lightA : darkA})`);
            }
            document.body.style.background = colors.background;
            try {
                WindowSetBackgroundColour(bg.r, bg.g, bg.b, 255);
            } catch {}
        }
        if (colors.foreground) {
            const fg = hexToRgb(colors.foreground);
            root.style.setProperty('--color-fg-primary', colors.foreground);
            const secondary = bg ? wcagAlphaForContrast(fg, bg, FG_SECONDARY_ALPHA, 4.5) : FG_SECONDARY_ALPHA;
            const dimmed = bg ? wcagAlphaForContrast(fg, bg, FG_DIMMED_ALPHA, 3) : FG_DIMMED_ALPHA;
            root.style.setProperty('--color-fg-secondary', `rgba(${fg.r}, ${fg.g}, ${fg.b}, ${secondary})`);
            root.style.setProperty('--color-fg-dimmed', `rgba(${fg.r}, ${fg.g}, ${fg.b}, ${dimmed})`);
            document.body.style.color = colors.foreground;
        }
        const accent = colors.accent || colors.blue;
        if (accent) {
            root.style.setProperty('--color-accent', accent);
            root.style.setProperty('--color-accent-fg', contrastInk(accent));
        }
        if (colors.red) {
            root.style.setProperty('--color-destructive', colors.red);
            root.style.setProperty('--color-destructive-fg', contrastInk(colors.red));
        }
        if (colors.green) {
            root.style.setProperty('--color-success', colors.green);
            root.style.setProperty('--color-success-fg', bestInk(colors.green));
        }
        if (colors.yellow) {
            root.style.setProperty('--color-warning', colors.yellow);
            root.style.setProperty('--color-warning-fg', bestInk(colors.yellow));
        }
        try {
            localStorage.setItem(STORAGE_KEYS.themeColors, JSON.stringify(colors));
        } catch {}
    }

    onMount(() => {
        const stopSync = startEditorSync();
        const stopKeys = initKeyboardShortcuts();
        registerShortcut('ctrl+z', undo);
        registerShortcut('ctrl+shift+z', redo);
        registerShortcut('ctrl+y', redo);
        registerShortcut('ctrl+s', () => void saveTheme(false));
        registerShortcut('ctrl+enter', () => void saveTheme(true));
        registerShortcut('ctrl+k', toggleKeymap);
        registerShortcut('shift+?', toggleKeymap);
        registerShortcut('escape', () => setKeymapOpen(false));
        registerShortcut('ctrl++', zoomIn);
        registerShortcut('ctrl+shift++', zoomIn);
        registerShortcut('ctrl+=', zoomIn);
        registerShortcut('ctrl+-', zoomOut);
        registerShortcut('ctrl+0', resetZoom);
        setZoom(getZoom());

        try {
            WindowShow();
        } catch {}

        GetEditorState()
            .then(snap => applyBackendSnapshot(snap, {resetHistory: true}))
            .catch(() => {});

        try {
            EventsOn('theme-colors-changed', applyThemeColors);
            EventsOn('editor-state-changed', (snap: EditorSnapshotLike) => {
                applyBackendSnapshot(snap, {recordHistory: true});
                pulseMcp();
            });
        } catch {}

        GetThemeColors()
            .then(colors => {
                if (colors && Object.keys(colors).length) applyThemeColors(colors);
            })
            .catch(() => {});

        return () => {
            stopSync();
            stopKeys();
            try {
                EventsOff('theme-colors-changed', 'editor-state-changed');
            } catch {}
        };
    });
</script>

<div class="bg-bg-primary flex h-screen">
    <EditorScreen />
    <Toast />
    <KeymapDialog open={getKeymapOpen()} onclose={() => setKeymapOpen(false)} />
</div>
