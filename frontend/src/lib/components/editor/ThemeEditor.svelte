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
    import {getWallpaperPath, getPalette} from '$lib/stores/theme.svelte';
    import {
        getSidebarVisible,
        getEyedropperActive,
        setImageEditorOpen,
        getOnboardingDismissed,
        dismissOnboarding,
    } from '$lib/stores/ui.svelte';
    import {DEFAULT_PALETTE} from '$lib/types/theme';

    let wallpaper = $derived(getWallpaperPath());
    let palette = $derived(getPalette());
    let hasContent = $derived(
        !!wallpaper || palette.some((c, i) => c !== DEFAULT_PALETTE[i])
    );
    let showOnboarding = $derived(!hasContent && !getOnboardingDismissed());
    let sidebarVisible = $derived(getSidebarVisible());
    let bodyHeight = $state(0);

    $effect(() => {
        if (hasContent && !getOnboardingDismissed()) {
            dismissOnboarding();
        }
    });
</script>

<!--
    From 1190 px: left panel, center and right column, and each one scrolls.
    Under 1190 px: the left panel stays beside the center, the right column
    moves below, and the body scrolls as 1 area.
-->
<div
    class="h-full min-h-0 overflow-y-auto min-[1190px]:overflow-hidden"
    bind:clientHeight={bodyHeight}
>
    <div
        class="flex flex-col min-[1190px]:grid min-[1190px]:h-full {sidebarVisible
            ? 'min-[1190px]:grid-cols-[300px_minmax(0,1fr)_auto]'
            : 'min-[1190px]:grid-cols-[minmax(0,1fr)_auto]'}"
    >
        <!-- Under 1190 px this wrapper holds the left panel and the center,
             so the sticky panel stops above the inspector. -->
        <div
            class="grid min-[1190px]:contents {sidebarVisible
                ? 'grid-cols-[280px_minmax(0,1fr)]'
                : 'grid-cols-[minmax(0,1fr)]'}"
        >
            {#if sidebarVisible}
                <aside
                    class="bg-bg-secondary border-border sticky top-0 flex flex-col self-start border-r min-[1190px]:self-stretch"
                    style:max-height={bodyHeight
                        ? `${bodyHeight}px`
                        : undefined}
                    aria-label="Theme settings"
                >
                    <LeftPanel />
                </aside>
            {/if}

            <div class="min-w-0 min-[1190px]:overflow-y-auto">
                {#if !showOnboarding}
                    <div
                        class="flex max-w-[1280px] flex-col gap-[22px] px-6 pb-7 pt-5"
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
                        <PreviewSection />
                        <SemanticColors />
                        <AppColorOverrides />
                        <AdditionalImages />
                    </div>
                {:else}
                    <HeroEmptyState />
                {/if}
            </div>
        </div>

        <aside
            aria-label="Color inspector"
            class="bg-bg-secondary border-border flex min-h-0 flex-col border-t min-[1190px]:w-[300px] min-[1190px]:border-l min-[1190px]:border-t-0"
        >
            <ColorPickerDialog />
        </aside>
    </div>
</div>

<ColorDragGhost />
