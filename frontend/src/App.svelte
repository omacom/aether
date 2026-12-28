<script lang="ts">
    import {onMount, onDestroy} from 'svelte';
    import {fade} from 'svelte/transition';
    import Rail from '$lib/components/layout/Rail.svelte';
    import EditorScreen from '$lib/components/screens/EditorScreen.svelte';
    import WallpapersScreen from '$lib/components/screens/WallpapersScreen.svelte';
    import LibraryScreen from '$lib/components/screens/LibraryScreen.svelte';
    import SettingsScreen from '$lib/components/screens/SettingsScreen.svelte';
    import WallpaperEditor from '$lib/components/wallpaper-editor/WallpaperEditor.svelte';
    import ExportProgress from '$lib/components/favorites/ExportProgress.svelte';
    import {initExportEvents} from '$lib/stores/favoritesExport.svelte';
    import {
        getScreen,
        getImageEditorOpen,
        setImageEditorOpen,
        setActiveTab,
        showToast,
        getOnboardingDismissed,
        setSaveBlueprintOpen,
        getEyedropperActive,
        setEyedropperActive,
        getCommandPaletteOpen,
        openCommandPalette,
        closeCommandPalette,
        getKeymapOpen,
        setKeymapOpen,
        toggleKeymap,
        toggleSidebar,
        getLiveApply,
        getLiveApplySession,
        invalidateLiveApplySession,
        setLivePending,
        getApplySaveDialogOpen,
        setApplySaveDialogOpen,
        type Tab,
    } from '$lib/stores/ui.svelte';

    const VALID_TABS: readonly Tab[] = [
        'editor',
        'wallhaven',
        'github',
        'local',
        'favorites',
        'blueprints',
        'system',
        'settings',
        'about',
    ] as const;
    const isValidTab = (tab: string): tab is Tab =>
        (VALID_TABS as readonly string[]).includes(tab);
    import {
        setWallpaperPath,
        setWallpaperBlur,
        setPalette,
        setExtendedColors,
        setNativeColors,
        setLightMode,
        setLockedColor,
        setAdditionalImages,
        setAppOverrides,
        applyBackendState,
        getThemeSnapshot,
        getThemeSignature,
        getThemeRevision,
        getLastAppliedSignature,
        getIsApplying,
        getIsAdjusting,
        getIsExtracting,
        setLastExtractedPath,
        adoptThemeFiles,
        type BackendStatePayload,
    } from '$lib/stores/theme.svelte';
    import {debounce} from '$lib/utils/debounce';
    import {applyInspectorColor} from '$lib/actions/colorActions';
    import {STORAGE_KEYS} from '$lib/constants/storage';
    import {
        applyTheme,
        applyThemeLive,
        extractColors,
        saveThemeAsNew,
        undoAction,
        redoAction,
    } from '$lib/actions/themeActions';
    import {
        zoomIn,
        zoomOut,
        resetZoom,
        setZoom,
        getZoom,
    } from '$lib/utils/zoom';
    import Toast from '$lib/components/shared/Toast.svelte';
    import KeymapDialog from '$lib/components/shared/KeymapDialog.svelte';
    import CommandPalette from '$lib/components/shared/CommandPalette.svelte';
    import ExternalImportDialog from '$lib/components/ExternalImportDialog.svelte';
    import ApplySaveDialog from '$lib/components/layout/ApplySaveDialog.svelte';
    import WriteGateDialogs from '$lib/components/shared/WriteGateDialogs.svelte';
    import {initKeyboardShortcuts, registerShortcut} from '$lib/utils/keyboard';
    import {
        hexToRgb,
        isLightRgb,
        wcagAlphaForContrast,
        bestInk,
    } from '$lib/utils/color';
    import {prefersReducedMotion, readClipboardText} from '$lib/utils/browser';
    import {buildCommands} from '$lib/commands/commands.svelte';
    import type * as main from '../bindings/aether/models';
    import {initOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
    import {t} from '$lib/i18n/i18n.svelte';
    import {readThemeFiles} from '$lib/actions/themeBackend';

    let screen = $derived(getScreen());
    let commands = $derived(buildCommands());

    void initOmarchyCapabilities();

    const TAB_FADE_DURATION = prefersReducedMotion() ? 0 : 100;

    // RGB step between bg-primary and bg-secondary so panels stay
    // visually layered on any theme bg.
    const BG_SECONDARY_SHIFT = 10;
    // CSS tokens layered over bg-primary, paired with their alpha values
    // for light and dark backgrounds. Order: [token, lightBgAlpha,
    // darkBgAlpha]. The values match the tokens in app.css. Borders need
    // more alpha on a light bg to separate panels from the page.
    const OVERLAY_TOKENS: ReadonlyArray<[string, number, number]> = [
        ['--color-bg-surface', 0.03, 0.035],
        ['--color-bg-elevated', 0.065, 0.075],
        ['--color-bg-hover', 0.05, 0.055],
        ['--color-border', 0.11, 0.075],
        ['--color-border-focus', 0.28, 0.2],
    ];
    // Design alpha for fg-secondary/dimmed; bumped at apply-time when needed
    // to satisfy WCAG against the actual theme bg/fg pair.
    const FG_SECONDARY_DESIGN_ALPHA = 0.74;
    const FG_DIMMED_DESIGN_ALPHA = 0.52;
    const WCAG_AA_RATIO = 4.5;
    const WCAG_AA_LARGE_RATIO = 3;

    // Mirror editor state into Go (debounced) so `aether status` and other IPC
    // readers reflect live edits without waiting for an Apply. Long enough
    // to cover slider drags; first sync on mount posts the initial snapshot.
    const STATE_SYNC_DEBOUNCE_MS = 300;
    const syncStateToBackend = debounce((snapshot: main.SyncStateRequest) => {
        import('../bindings/aether/app')
            .then(({SyncState}) => SyncState(snapshot))
            .catch(() => {});
    }, STATE_SYNC_DEBOUNCE_MS);

    // Send only snapshots that differ from the last mirrored state, so a
    // backend push of equal values does not cause another SyncState call.
    let lastSyncedSignature = '';
    $effect(() => {
        const snapshot = getThemeSnapshot();
        // Switching palettes is no edit, but Go must know the shown one.
        // The source is not part of the theme's look, but Go needs it for an
        // IPC apply.
        const {toml, dirs, neovimChanged} = snapshot.source ?? {};
        const signature = `${snapshot.lightMode} ${getThemeSignature(snapshot)} ${JSON.stringify([toml, dirs, neovimChanged])}`;
        if (signature === lastSyncedSignature) return;
        lastSyncedSignature = signature;
        syncStateToBackend(snapshot as unknown as main.SyncStateRequest);
    });

    // Arming records the initial state without applying it. Queuing is not an
    // acknowledgement: only a completed apply advances the applied signature.
    const LIVE_APPLY_DEBOUNCE_MS = 1500;
    let initialStateLoaded = $state(false);
    let initialLiveSignature = '';
    type LiveAttempt = {signature: string; session: number};
    let queuedLive: LiveAttempt | null = null;
    let lastLiveAttempt = $state.raw<LiveAttempt | null>(null);
    const debouncedLiveApply = debounce(async () => {
        const attempt = queuedLive;
        queuedLive = null;
        if (
            !attempt ||
            !getLiveApply() ||
            attempt.session !== getLiveApplySession() ||
            attempt.signature !== getThemeSignature() ||
            getIsApplying() ||
            getIsAdjusting() ||
            getIsExtracting()
        )
            return;
        lastLiveAttempt = attempt;
        const result = await applyThemeLive();
        if (result !== 'failed' && lastLiveAttempt === attempt)
            lastLiveAttempt = null;
    }, LIVE_APPLY_DEBOUNCE_MS);
    $effect(() => {
        const enabled = getLiveApply();
        const session = getLiveApplySession();
        const signature = getThemeSignature();
        const applied = getLastAppliedSignature();
        if (
            lastLiveAttempt &&
            (lastLiveAttempt.signature !== signature ||
                lastLiveAttempt.session !== session ||
                lastLiveAttempt.signature === applied)
        ) {
            lastLiveAttempt = null;
        }
        if (!initialStateLoaded) initialLiveSignature = signature;
        if (
            !initialStateLoaded ||
            !enabled ||
            signature === (applied || initialLiveSignature)
        ) {
            debouncedLiveApply.cancel();
            queuedLive = null;
            setLivePending(false);
            return;
        }
        if (getIsApplying() || getIsAdjusting() || getIsExtracting()) {
            debouncedLiveApply.cancel();
            queuedLive = null;
            setLivePending(true);
            return;
        }
        // Don't loop on a failed request. A new edit or OFF/ON session retries it.
        if (
            lastLiveAttempt?.signature === signature &&
            lastLiveAttempt.session === session
        ) {
            setLivePending(false);
            return;
        }
        queuedLive = {signature, session};
        setLivePending(true);
        debouncedLiveApply();
    });

    onDestroy(() => {
        cleanupFileDrop?.();
        cleanupOpenImage?.();
        invalidateLiveApplySession();
        debouncedLiveApply.cancel();
        syncStateToBackend.cancel();
        setLivePending(false);
    });

    // main.go forwards dropped files as absolute paths. HandleDroppedFiles
    // picks the first supported image and rejects everything else.
    let cleanupFileDrop: (() => void) | null = null;
    let cleanupOpenImage: (() => void) | null = null;

    async function handleWallpaperDrop(paths: string[]): Promise<void> {
        try {
            const {HandleDroppedFiles} = await import('../bindings/aether/app');
            const path = await HandleDroppedFiles(paths);
            setActiveTab('editor');
            const firstImage = !getOnboardingDismissed();
            setWallpaperPath(path);
            if (firstImage) await extractColors();
            else showToast(t('Wallpaper changed. The palette stays the same.'));
        } catch {
            showToast(t('Drop an image file to use as wallpaper'));
        }
    }

    // An image from `aether <image>` or `Open With` goes the same way as a
    // file drop. Go keeps the path until this call takes it.
    async function openPendingImage(): Promise<void> {
        try {
            const {TakeOpenImage} = await import('../bindings/aether/app');
            const path = await TakeOpenImage();
            if (path) await handleWallpaperDrop([path]);
        } catch (e) {
            console.warn('Open image failed:', e);
        }
    }

    onMount(async () => {
        const startRevision = getThemeRevision();
        // Register file drops before showing the window. Importing the runtime
        // installs preventDefault handlers for file drags, which stops WebKit
        // from navigating to the dropped file instead of keeping the UI.
        try {
            const {Events} = await import('@wailsio/runtime');
            cleanupFileDrop = Events.On('files-dropped', event => {
                void handleWallpaperDrop(event.data as string[]);
            });
        } catch (e) {
            console.warn('File drop setup failed:', e);
        }

        // Show window now that the DOM is ready (started hidden to avoid white flash)
        try {
            const {Window} = await import('@wailsio/runtime');
            await Window.Show();
        } catch {}

        await initOmarchyCapabilities();

        // Focus a specific tab if requested via --tab flag
        try {
            const {GetFocusTab} = await import('../bindings/aether/app');
            const tab = await GetFocusTab();
            if (tab && isValidTab(tab)) {
                setActiveTab(tab);
            }
        } catch {}

        // Overwrite module-load DEFAULT_PALETTE with backend defaults
        // before any user interaction so history starts clean.
        try {
            const {GetInitialState} = await import('../bindings/aether/app');
            const state = await GetInitialState();
            // The window is already visible. Keep the choice of a user who was
            // faster, because setPalette cancels an extraction that runs.
            const s = getThemeRevision() === startRevision ? state : null;
            if (s?.palette && s.palette.length >= 16) {
                setPalette(s.palette, true /* skipHistory */);
            }
            if (s?.extendedColors) {
                setExtendedColors(s.extendedColors as Record<string, string>);
            }
            if (s?.nativeColors) {
                setNativeColors(s.nativeColors as Record<string, string>);
            }
            if (s?.lightMode !== undefined) setLightMode(s.lightMode);
            if (s?.appOverrides)
                setAppOverrides(
                    s.appOverrides as Record<string, Record<string, string>>
                );
            for (const [index, locked] of Object.entries(
                s?.lockedColors ?? {}
            )) {
                if (locked) setLockedColor(Number(index), true);
            }
            if (s?.wallpaperPath) {
                setWallpaperPath(s.wallpaperPath);
                // Treat the restored wallpaper as already-extracted so a
                // re-extract on the same image doesn't clear overrides.
                setLastExtractedPath(s.wallpaperPath);
            }
            if (s) setWallpaperBlur(!!s.wallpaperBlur, true);
            if (s?.additionalImages) setAdditionalImages(s.additionalImages);
            if (s?.source || s?.otherMode || s?.look)
                adoptThemeFiles(readThemeFiles(s));
        } catch (e) {
            console.warn('GetInitialState failed:', e);
        }
        initialLiveSignature = getThemeSignature();
        initialStateLoaded = true;

        // Listen first, then take the image that arrived during the load. The
        // initial state above must not replace the opened image.
        try {
            const {Events} = await import('@wailsio/runtime');
            cleanupOpenImage = Events.On(
                'open-image',
                () => void openPendingImage()
            );
        } catch {}
        void openPendingImage();

        initKeyboardShortcuts();

        registerShortcut('ctrl+z', undoAction);
        registerShortcut('ctrl+shift+z', redoAction);
        registerShortcut('ctrl+enter', applyTheme);
        registerShortcut('ctrl+j', saveThemeAsNew);

        // Ctrl+S - Save blueprint
        registerShortcut('ctrl+s', () => {
            if (
                getScreen() === 'editor' &&
                getOnboardingDismissed() &&
                !getImageEditorOpen() &&
                !getIsApplying() &&
                !getIsExtracting() &&
                !getIsAdjusting() &&
                !document.querySelector('[role="dialog"]')
            ) {
                setSaveBlueprintOpen(true);
            }
        });

        // Shift+C - Copy hex from active color picker
        registerShortcut('shift+c', () => {
            if (getScreen() !== 'editor') return;
            // Read the hex value straight from the picker's input field
            const input = document.querySelector<HTMLInputElement>(
                '[data-color-hex-input]'
            );
            const hex = input?.value || '';
            if (hex) {
                navigator.clipboard.writeText(hex).then(() => {
                    showToast(t('Copied {hex}', {hex}));
                });
            }
        });

        // Shift+V - Paste hex into active swatch
        registerShortcut('shift+v', () => {
            if (getScreen() !== 'editor') return;
            void readClipboardText().then(text => {
                let hex = text.trim();
                // Accept with or without # prefix
                if (/^[0-9a-fA-F]{6}$/.test(hex)) {
                    hex = '#' + hex;
                }
                if (!/^#[0-9a-fA-F]{6}$/.test(hex)) {
                    showToast(t('Clipboard is not a valid hex color'));
                    return;
                }
                showToast(
                    applyInspectorColor(hex)
                        ? t('Pasted {hex}', {hex})
                        : t('Color is locked')
                );
            });
        });

        setZoom(getZoom());
        registerShortcut('ctrl+shift++', zoomIn);
        registerShortcut('ctrl++', zoomIn);
        registerShortcut('ctrl+-', zoomOut);
        registerShortcut('ctrl+0', resetZoom);

        registerShortcut('ctrl+b', toggleSidebar);
        registerShortcut('ctrl+k', toggleKeymap);
        // ? mirrors Ctrl+K — universal convention for "show shortcuts".
        registerShortcut('shift+?', toggleKeymap);
        registerShortcut('ctrl+p', () => {
            if (getCommandPaletteOpen()) closeCommandPalette();
            else openCommandPalette();
        });

        registerShortcut('escape', () => {
            if (getCommandPaletteOpen()) closeCommandPalette();
            else if (getEyedropperActive()) setEyedropperActive(false);
            else if (getKeymapOpen()) setKeymapOpen(false);
        });

        // Favorites export progress. Wired here rather than in FavoritesView
        // so an export keeps reporting after the user switches tabs.
        initExportEvents().catch(error =>
            console.error('Favorites export events unavailable:', error)
        );

        // Listen for events from Go
        (async () => {
            try {
                const {Events, Window} = await import('@wailsio/runtime');

                const applyThemeColors = (colors: Record<string, string>) => {
                    const root = document.documentElement;
                    for (const [name, value] of Object.entries(colors)) {
                        root.style.setProperty(`--aether-${name}`, value);
                    }
                    if (colors.background) {
                        const bg = hexToRgb(colors.background);
                        const isLightBg = isLightRgb(bg.r, bg.g, bg.b);
                        root.classList.toggle('light-mode', isLightBg);
                        const shift = isLightBg
                            ? -BG_SECONDARY_SHIFT
                            : BG_SECONDARY_SHIFT;
                        const clamp = (n: number) =>
                            Math.max(0, Math.min(255, n));
                        const overlay = isLightBg ? '0, 0, 0' : '255, 255, 255';
                        root.style.setProperty(
                            '--color-bg-primary',
                            colors.background
                        );
                        root.style.setProperty(
                            '--color-bg-secondary',
                            `rgb(${clamp(bg.r + shift)}, ${clamp(bg.g + shift)}, ${clamp(bg.b + shift)})`
                        );
                        for (const [token, lightA, darkA] of OVERLAY_TOKENS) {
                            root.style.setProperty(
                                token,
                                `rgba(${overlay}, ${isLightBg ? lightA : darkA})`
                            );
                        }
                        document.body.style.background = colors.background;
                        void Window.SetBackgroundColour(bg.r, bg.g, bg.b, 255);
                    }
                    if (colors.foreground) {
                        root.style.setProperty(
                            '--color-fg-primary',
                            colors.foreground
                        );
                        // Pick alpha that satisfies WCAG AA / AA-Large
                        // against the actual theme bg, falling back to the
                        // designed dim levels when contrast budget allows.
                        const fg = hexToRgb(colors.foreground);
                        const bg = colors.background
                            ? hexToRgb(colors.background)
                            : null;
                        const secondaryAlpha = bg
                            ? wcagAlphaForContrast(
                                  fg,
                                  bg,
                                  FG_SECONDARY_DESIGN_ALPHA,
                                  WCAG_AA_RATIO
                              )
                            : FG_SECONDARY_DESIGN_ALPHA;
                        const dimmedAlpha = bg
                            ? wcagAlphaForContrast(
                                  fg,
                                  bg,
                                  FG_DIMMED_DESIGN_ALPHA,
                                  WCAG_AA_LARGE_RATIO
                              )
                            : FG_DIMMED_DESIGN_ALPHA;
                        root.style.setProperty(
                            '--color-fg-secondary',
                            `rgba(${fg.r}, ${fg.g}, ${fg.b}, ${secondaryAlpha})`
                        );
                        root.style.setProperty(
                            '--color-fg-dimmed',
                            `rgba(${fg.r}, ${fg.g}, ${fg.b}, ${dimmedAlpha})`
                        );
                        document.body.style.color = colors.foreground;
                    }
                    const accent = colors.accent || colors.blue;
                    if (accent) {
                        root.style.setProperty('--color-accent', accent);
                        root.style.setProperty(
                            '--color-accent-fg',
                            bestInk(accent)
                        );
                    }
                    if (colors.red) {
                        root.style.setProperty(
                            '--color-destructive',
                            colors.red
                        );
                        root.style.setProperty(
                            '--color-destructive-fg',
                            bestInk(colors.red)
                        );
                    }
                    if (colors.green) {
                        root.style.setProperty('--color-success', colors.green);
                        root.style.setProperty(
                            '--color-success-fg',
                            bestInk(colors.green)
                        );
                    }
                    if (colors.yellow) {
                        root.style.setProperty(
                            '--color-warning',
                            colors.yellow
                        );
                        root.style.setProperty(
                            '--color-warning-fg',
                            bestInk(colors.yellow)
                        );
                    }
                    // Read synchronously by index.html at first paint to
                    // avoid a flash before the Wails bridge is ready.
                    try {
                        localStorage.setItem(
                            STORAGE_KEYS.themeColors,
                            JSON.stringify(colors)
                        );
                    } catch {}
                };

                Events.On('theme-colors-changed', event =>
                    applyThemeColors(event.data as Record<string, string>)
                );

                // Pull before subscribing-is-too-late: Events.On attaches
                // after the watcher's startup emit has already fired.
                try {
                    const {GetThemeColors} = await import(
                        '../bindings/aether/app'
                    );
                    const colors = await GetThemeColors();
                    if (colors && Object.keys(colors).length > 0) {
                        applyThemeColors(colors as Record<string, string>);
                    }
                } catch {}

                // Listen for IPC remote control state changes. The applier
                // skips fields that already match, so an echo of our own
                // SyncState cannot re-arm the sync effect above.
                Events.On('ipc-state-changed', event => {
                    const state = event.data as BackendStatePayload;
                    const files = readThemeFiles(state);
                    applyBackendState({...state, ...files});
                    if (files.fromThemeToml)
                        showToast(
                            t('Imported the colors only from theme.toml')
                        );
                });
            } catch {}
        })();
    });
</script>

<div class="bg-bg-primary h-screen">
    <!-- The shell takes no focus and no click while Edit image shows. -->
    <div class="flex h-full" inert={getImageEditorOpen()}>
        <Rail />
        <main class="min-w-0 flex-1 overflow-hidden">
            {#key screen}
                <div
                    class="flex h-full"
                    in:fade={{duration: TAB_FADE_DURATION}}
                >
                    {#if screen === 'editor'}
                        <EditorScreen />
                    {:else if screen === 'wallpapers'}
                        <WallpapersScreen />
                    {:else if screen === 'library'}
                        <LibraryScreen />
                    {:else if screen === 'settings'}
                        <SettingsScreen />
                    {/if}
                </div>
            {/key}
        </main>
    </div>
    <WallpaperEditor
        open={getImageEditorOpen()}
        onclose={() => setImageEditorOpen(false)}
    />
    <ExportProgress />
    <Toast />
    <KeymapDialog open={getKeymapOpen()} onclose={() => setKeymapOpen(false)} />
    <CommandPalette
        open={getCommandPaletteOpen()}
        {commands}
        onclose={closeCommandPalette}
    />
    <ExternalImportDialog />
    <ApplySaveDialog
        open={getApplySaveDialogOpen()}
        onclose={() => setApplySaveDialogOpen(false)}
    />
    <WriteGateDialogs />
</div>
