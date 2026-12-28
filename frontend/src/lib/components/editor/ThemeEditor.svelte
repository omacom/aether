<script lang="ts">
    import WallpaperHero from './WallpaperHero.svelte';
    import WallpaperPicker from './WallpaperPicker.svelte';
    import ColorPaletteGrid from './ColorPaletteGrid.svelte';
    import PreviewSection from './PreviewSection.svelte';
    import HeroEmptyState from './HeroEmptyState.svelte';
    import SemanticColors from './SemanticColors.svelte';
    import AppColorOverrides from './AppColorOverrides.svelte';
    import AdditionalImages from './AdditionalImages.svelte';
    import LeftPanel from '../sidebar/LeftPanel.svelte';
    import ColorPickerDialog from '../color-picker/ColorPickerDialog.svelte';
    import ColorDragGhost from './ColorDragGhost.svelte';
    import ThemeBar from './ThemeBar.svelte';
    import WindowsView from './settings/WindowsView.svelte';
    import {announce, getAnnouncement} from './settings/announce.svelte';
    import {
        getLookAvailability,
        getShownMode,
        hasTwoPalettes,
    } from '$lib/stores/themeDocument.svelte';
    import {followThemeNotes} from './themeNotes.svelte';
    import {
        getExtendedColors,
        getWallpaperPath,
        hasThemeContent,
    } from '$lib/stores/theme.svelte';
    import {colorTarget} from '$lib/utils/color-target';
    import {tick, untrack} from 'svelte';
    import {
        getSidebarVisible,
        getEyedropperActive,
        setImageEditorOpen,
        getOnboardingDismissed,
        dismissOnboarding,
        getEditorView,
        getSettingTarget,
        setSettingTarget,
        openColorPicker,
        openExtendedColorPicker,
        openNativeColorPicker,
    } from '$lib/stores/ui.svelte';
    import {getCanUndo} from '$lib/stores/history.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let wallpaper = $derived(getWallpaperPath());
    let hasContent = $derived(getCanUndo() || hasThemeContent());
    let showOnboarding = $derived(!getOnboardingDismissed() && !hasContent);
    let sidebarVisible = $derived(getSidebarVisible());
    let width = $state(0);
    let combined = $derived(width < 1120 && sidebarVisible);
    let stacked = $derived(width < 650);
    let overrides = $state<AppColorOverrides>();

    let windows = $derived(getLookAvailability() !== 'hidden');
    let view = $derived(windows ? getEditorView() : 'colors');
    // A plain theme on an Omarchy without theme.toml has nothing to put in the
    // bar, and looks as before.
    const notes = followThemeNotes();
    let showBar = $derived(
        windows || hasTwoPalettes() || notes().list.length > 0
    );

    let colorsView = $state<HTMLElement>();

    // `Show setting` of a refused color: focus and mark its control.
    $effect(() => {
        const target = getSettingTarget();
        if (!target || view !== 'colors' || !colorsView) return;
        untrack(() => {
            const place = colorTarget(target.key, getExtendedColors());
            if (!place) return;
            setSettingTarget(null);
            let selector = '';
            if (place.kind === 'slot') {
                openColorPicker(place.index);
                selector = `[data-swatch-idx="${place.index}"]`;
            } else if (place.kind === 'app') {
                if (place.app === 'neovim') void overrides?.focusNeovim();
                else overrides?.showApp(place.app);
                return;
            } else {
                if (place.kind === 'native') openNativeColorPicker(place.key);
                else openExtendedColorPicker(place.key);
                selector = `[data-color-role="${CSS.escape(place.key)}"]`;
            }
            void tick().then(() => {
                const control =
                    colorsView?.querySelector<HTMLElement>(selector);
                if (!control) return;
                control.focus();
                control.setAttribute('aria-invalid', 'true');
                control.scrollIntoView?.({block: 'center'});
                control.addEventListener(
                    'blur',
                    () => control.removeAttribute('aria-invalid'),
                    {once: true}
                );
            });
        });
    });

    // Say which palette is on screen, whatever changed it, undo included.
    let lastMode = getShownMode();
    let lastTwo = hasTwoPalettes();
    $effect(() => {
        const mode = getShownMode();
        const two = hasTwoPalettes();
        if (mode !== lastMode && (two || lastTwo)) {
            announce(
                mode === 'light'
                    ? t('Editing the light palette')
                    : t('Editing the dark palette')
            );
        }
        lastMode = mode;
        lastTwo = two;
    });

    $effect(() => {
        if (!getOnboardingDismissed() && hasContent) {
            dismissOnboarding();
        }
    });
</script>

<!-- Use the available editor width so the layout also follows UI zoom. -->
<div bind:clientWidth={width} class="flex h-full min-h-0 flex-col">
    {#if showOnboarding}
        <div class="min-h-0 w-full flex-1 overflow-y-auto">
            <HeroEmptyState />
        </div>
    {:else}
        {#if showBar}<ThemeBar {view} {windows} notes={notes()} />{/if}
        <!-- Hidden, not removed, so scroll positions and open tabs stay. -->
        <div
            bind:this={colorsView}
            id="editor-view-colors"
            class="min-h-0 flex-1 {view === 'colors'
                ? 'flex'
                : 'hidden'} {stacked ? 'flex-col' : ''}"
        >
            {#if sidebarVisible && !combined}
                <aside
                    class="bg-bg-secondary border-border flex w-[300px] shrink-0 flex-col border-e"
                    aria-label={t('Theme settings')}
                >
                    <LeftPanel />
                </aside>
            {/if}
            <div class="@container min-h-0 min-w-0 flex-1 overflow-y-auto">
                <div
                    class="@[640px]:px-6 @[640px]:pt-5 mx-auto flex max-w-[1280px] flex-col gap-5 px-4 pb-7 pt-4"
                >
                    {#if wallpaper}
                        <WallpaperHero
                            expanded={getEyedropperActive()}
                            onedit={() => setImageEditorOpen(true)}
                        />
                    {:else}
                        <WallpaperPicker />
                    {/if}
                    <ColorPaletteGrid />
                    <SemanticColors />
                    <PreviewSection
                        onchooseneovim={() => overrides?.focusNeovim()}
                    />
                    <AppColorOverrides bind:this={overrides} />
                    <AdditionalImages />
                </div>
            </div>
            <aside
                aria-label={combined ? t('Theme tools') : t('Color inspector')}
                class="bg-bg-secondary border-border flex min-h-0 shrink-0 flex-col {stacked
                    ? 'h-[44%] border-t'
                    : 'w-[292px] border-s'} {stacked && getEyedropperActive()
                    ? 'hidden'
                    : ''}"
            >
                {#if combined}
                    <LeftPanel withInspector />
                {:else}
                    <ColorPickerDialog />
                {/if}
            </aside>
        </div>
        {#if view === 'windows'}
            <div id="editor-view-windows" class="min-h-0 flex-1">
                <WindowsView stacked={width < 700} />
            </div>
        {/if}
    {/if}
    <div class="sr-only" aria-live="polite" data-announcer>
        {getAnnouncement()}
    </div>
</div>

<ColorDragGhost />
