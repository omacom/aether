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
    import {getWallpaperPath, hasThemeContent} from '$lib/stores/theme.svelte';
    import {
        getSidebarVisible,
        getEyedropperActive,
        setImageEditorOpen,
        getOnboardingDismissed,
        dismissOnboarding,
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

    $effect(() => {
        if (!getOnboardingDismissed() && hasContent) {
            dismissOnboarding();
        }
    });
</script>

<!-- Use the available editor width so the layout also follows UI zoom. -->
<div
    bind:clientWidth={width}
    class="flex h-full min-h-0 {stacked ? 'flex-col' : ''}"
>
    {#if showOnboarding}
        <div class="w-full overflow-y-auto"><HeroEmptyState /></div>
    {:else}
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
    {/if}
</div>

<ColorDragGhost />
