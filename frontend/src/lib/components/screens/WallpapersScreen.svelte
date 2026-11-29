<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import SourceSwitch from '$lib/components/wallpapers/SourceSwitch.svelte';
    import WallhavenBrowser from '$lib/components/wallhaven/WallhavenBrowser.svelte';
    import GitHubBrowser from '$lib/components/github/GitHubBrowser.svelte';
    import LocalBrowser from '$lib/components/local/LocalBrowser.svelte';
    import FavoritesView from '$lib/components/favorites/FavoritesView.svelte';
    import {getWallpaperSource} from '$lib/stores/ui.svelte';

    let source = $derived(getWallpaperSource());
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar title="Wallpapers">
        <SourceSwitch />
    </TopBar>
    <div class="min-h-0 flex-1">
        {#key source}
            {#if source === 'github'}
                <GitHubBrowser />
            {:else if source === 'local'}
                <LocalBrowser />
            {:else if source === 'favorites'}
                <FavoritesView />
            {:else}
                <WallhavenBrowser />
            {/if}
        {/key}
    </div>
</div>
