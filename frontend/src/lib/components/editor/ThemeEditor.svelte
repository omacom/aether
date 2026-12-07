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
        toggleSidebar,
        setSidebarVisible,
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
             so the sticky panel stops above the inspector. Under 640 px the
             left panel opens as a full-width sheet instead of crushing the center. -->
        <div
            class="grid min-[1190px]:contents {sidebarVisible
                ? 'grid-cols-1 sm:grid-cols-[280px_minmax(0,1fr)]'
                : 'grid-cols-[minmax(0,1fr)]'}"
        >
            {#if sidebarVisible}
                <aside
                    class="bg-bg-secondary border-border max-sm:fixed max-sm:inset-x-0 max-sm:top-0 max-sm:bottom-14 max-sm:z-40 max-sm:max-h-none max-sm:border-r-0 flex flex-col self-start border-r sm:sticky sm:top-0 min-[1190px]:self-stretch"
                    style:max-height={bodyHeight
                        ? `${bodyHeight}px`
                        : undefined}
                    aria-label="Theme settings"
                >
                    <div
                        class="border-border flex h-12 shrink-0 items-center justify-between border-b px-3 sm:hidden"
                    >
                        <span
                            class="text-fg-primary text-[13px] font-semibold"
                            >Theme settings</span
                        >
                        <button
                            type="button"
                            class="border-border text-fg-primary hover:bg-bg-hover h-8 border px-3 text-[12px] font-medium transition-colors"
                            onclick={() => setSidebarVisible(false)}
                            >Done</button
                        >
                    </div>
                    <LeftPanel />
                </aside>
            {/if}

            <div class="min-w-0 min-[1190px]:overflow-y-auto">
                {#if !showOnboarding}
                    <div
                        class="flex max-w-[1280px] flex-col gap-4 px-3 pb-5 pt-3 sm:gap-[22px] sm:px-6 sm:pb-7 sm:pt-5"
                    >
                        <div class="flex items-center justify-between gap-2 sm:hidden">
                            <button
                                type="button"
                                class="border-border bg-bg-secondary text-fg-primary hover:bg-bg-hover flex h-9 flex-1 items-center justify-center gap-2 border px-3 text-[12px] font-medium transition-colors"
                                onclick={toggleSidebar}
                                aria-expanded={sidebarVisible}
                                title="Open extraction, adjustment, and preset controls"
                            >
                                <svg
                                    class="h-3.5 w-3.5"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    stroke-width="2"
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    aria-hidden="true"
                                    ><line x1="4" y1="21" x2="4" y2="14"
                                    ></line><line x1="4" y1="10" x2="4" y2="3"
                                    ></line><line x1="12" y1="21" x2="12" y2="12"
                                    ></line><line x1="12" y1="8" x2="12" y2="3"
                                    ></line><line x1="20" y1="21" x2="20" y2="16"
                                    ></line><line x1="20" y1="12" x2="20" y2="3"
                                    ></line><line x1="1" y1="14" x2="7" y2="14"
                                    ></line><line x1="9" y1="8" x2="15" y2="8"
                                    ></line><line
                                        x1="17"
                                        y1="16"
                                        x2="23"
                                        y2="16"
                                    ></line></svg
                                >
                                Extract, Adjust &amp; Presets
                            </button>
                        </div>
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
