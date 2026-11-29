<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import TargetAppsStrip from '$lib/components/layout/TargetAppsStrip.svelte';
    import ActionBar from '$lib/components/layout/ActionBar.svelte';
    import ThemeEditor from '$lib/components/editor/ThemeEditor.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import Kbd from '$lib/components/shared/Kbd.svelte';
    import {getWallpaperPath} from '$lib/stores/theme.svelte';
    import {getSavedThemeFolders} from '$lib/stores/themeFolders.svelte';
    import {getTargetsVisible, openCommandPalette} from '$lib/stores/ui.svelte';
    import {getOmarchyAvailable} from '$lib/stores/omarchy.svelte';

    // The name of the folder that the last save used for this wallpaper.
    let title = $derived(
        getSavedThemeFolders()[getWallpaperPath()] || '' || 'Untitled theme'
    );
    let omarchyAvailable = $derived(getOmarchyAvailable());
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar {title}>
        {#snippet actions()}
            <button
                type="button"
                class="bg-bg-surface border-border text-fg-secondary hover:border-border-focus flex h-[34px] min-w-0 items-center gap-2 border pl-2.5 pr-1.5 text-[12px] transition-colors xl:w-[232px]"
                onclick={openCommandPalette}
                aria-label="Search commands"
                title="Search commands (Ctrl+P)"
            >
                <SearchIcon size="h-[13px] w-[13px]" />
                <span class="hidden flex-1 truncate text-left xl:inline"
                    >Search commands…</span
                >
                <Kbd class="text-fg-secondary">Ctrl P</Kbd>
            </button>
        {/snippet}
    </TopBar>
    <div class="min-h-0 flex-1 overflow-hidden">
        <ThemeEditor />
    </div>
    {#if getTargetsVisible() && !omarchyAvailable}
        <TargetAppsStrip />
    {/if}
    <ActionBar />
</div>
