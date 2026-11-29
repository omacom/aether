<script lang="ts">
    import {onDestroy, onMount} from 'svelte';
    import WallpaperCard from '$lib/components/wallpapers/WallpaperCard.svelte';
    import ImagePreview from '$lib/components/shared/ImagePreview.svelte';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import LoadingState from '$lib/components/shared/LoadingState.svelte';
    import ViewHeader from '$lib/components/shared/ViewHeader.svelte';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import HueFilter from '$lib/components/wallpapers/HueFilter.svelte';
    import {
        getHue,
        matchesActiveHue,
        setHue,
        startHueScan,
    } from '$lib/stores/huefilter.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {
        getCardSize,
        WALLPAPER_CARD_MIN_WIDTH,
    } from '$lib/stores/cardsize.svelte';
    import {
        getCachedFullImage,
        loadFullImage,
    } from '$lib/stores/imagecache.svelte';
    import {
        getHasMore,
        getIsLoadingMore,
        getResults as getWallhavenResults,
        loadMore,
    } from '$lib/stores/wallhaven.svelte';
    import {
        getLocalError,
        getLocalIsLoading,
        loadLocalWallpapers,
    } from '$lib/stores/local.svelte';
    import {refreshFavorites} from '$lib/stores/favorites.svelte';
    import {
        getAllItems,
        getAllQuery,
        getSelectedKey,
        selectItem,
        setAllQuery,
        setPreviewHandler,
        setVisibleItems,
    } from '$lib/stores/wallpapers.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {filterByName, type WallpaperItem} from '$lib/utils/wallpaper-items';
    import {observeIntersection} from '$lib/utils/intersection';

    // A grid of 10k Local cards freezes the renderer, so the grid mounts a
    // slice and adds the next slice when the end of the grid scrolls in view.
    const SLICE = 240;

    let query = $derived(getAllQuery());
    let named = $derived(filterByName(getAllItems(), query));
    let hue = $derived(getHue());
    let items = $derived(
        hue ? named.filter(item => matchesActiveHue(item.key)) : named
    );
    let scanItems = $derived(hue ? named : []);
    $effect(() => {
        if (!hue) return;
        return startHueScan(scanItems);
    });
    let isLoading = $derived(getLocalIsLoading());
    let limit = $state(SLICE);
    let shown = $derived(items.slice(0, limit));
    let previewIndex = $state(-1);
    let previewSrc = $state('');
    let current = true;
    let previewSequence = 0;
    let scrollContainer = $state<HTMLDivElement | null>(null);
    let sentinel = $state<HTMLDivElement | null>(null);

    // The selection and the details panel read the whole filtered list.
    $effect(() => {
        setVisibleItems(items);
        return () => setVisibleItems([]);
    });

    // A new search text starts at the first slice again.
    $effect(() => {
        query;
        limit = SLICE;
    });

    $effect(() => {
        if (!sentinel || !scrollContainer) return;
        shown.length;
        return observeIntersection(
            sentinel,
            entry => {
                if (entry.isIntersecting && limit < items.length)
                    limit += SLICE;
            },
            {root: scrollContainer, rootMargin: '400px 0px'}
        );
    });

    onMount(() => {
        void refreshFavorites();
        void scanLocal();
        return setPreviewHandler(item => {
            const index = items.findIndex(i => i.key === item.key);
            if (index >= 0) void showPreview(index);
        });
    });
    onDestroy(() => {
        current = false;
        previewSequence++;
    });

    async function scanLocal() {
        await loadLocalWallpapers();
        if (current && getLocalError())
            showToast('Couldn’t load Local wallpapers');
    }

    async function resolvePreviewSrc(item: WallpaperItem): Promise<string> {
        if (item.source === 'favorites' && item.favoriteType === 'wallhaven') {
            const {DownloadWallpaper} = await import(
                '../../../../wailsjs/go/main/App'
            );
            return loadFullImage(await DownloadWallpaper(item.path));
        }
        if (item.remote) return item.path;
        return (
            getCachedFullImage(item.path) || (await loadFullImage(item.path))
        );
    }

    async function showPreview(index: number) {
        const item = items[index];
        if (!item) return;
        const sequence = ++previewSequence;
        try {
            const source = await resolvePreviewSrc(item);
            if (!current || sequence !== previewSequence) return;
            previewSrc = source;
            previewIndex = index;
        } catch {
            if (current && sequence === previewSequence)
                showToast('Could not load the wallpaper preview');
        }
    }

    let canLoadMore = $derived(
        getWallhavenResults().length > 0 && getHasMore()
    );
</script>

<div class="flex h-full flex-col">
    <ViewHeader>
        <HueFilter items={scanItems} />
        <div class="ml-auto flex shrink-0 items-center gap-3">
            <span class="text-fg-secondary text-[12px]"
                >Palette preview on every card</span
            >
            <CardSizeToggle />
        </div>
    </ViewHeader>
    <div class="flex-1 overflow-y-auto p-5" bind:this={scrollContainer}>
        {#if items.length === 0 && isLoading}
            <LoadingState message="Loading wallpapers…" />
        {:else if items.length === 0}
            {#if query || hue}
                <EmptyState
                    title={query
                        ? `No matches for "${query}"`
                        : 'No wallpapers with this color'}
                    body="Adjust your search to see more wallpapers."
                    actionLabel={query ? 'Clear search' : 'Clear filter'}
                    onaction={() => {
                        setAllQuery('');
                        setHue('');
                    }}
                >
                    {#snippet icon()}
                        <SearchIcon
                            size="h-[26px] w-[26px]"
                            strokeWidth={1.5}
                        />
                    {/snippet}
                </EmptyState>
            {:else}
                <EmptyState
                    title="No wallpapers to show"
                    body="Add images to your wallpaper folder, or open Wallhaven or GitHub to browse more."
                >
                    {#snippet icon()}
                        <SearchIcon
                            size="h-[26px] w-[26px]"
                            strokeWidth={1.5}
                        />
                    {/snippet}
                </EmptyState>
            {/if}
        {:else}
            <div
                class="grid gap-[14px]"
                style:grid-template-columns="repeat(auto-fill, minmax({WALLPAPER_CARD_MIN_WIDTH[
                    getCardSize()
                ]}px, 1fr))"
            >
                {#each shown as item (item.key)}
                    <WallpaperCard
                        {item}
                        selected={getSelectedKey() === item.key}
                        onselect={() => selectItem(item.key)}
                    />
                {/each}
            </div>
            <div bind:this={sentinel} class="h-1 w-full"></div>
            {#if canLoadMore}
                <div class="flex justify-center pb-1 pt-[22px]">
                    <button
                        type="button"
                        class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-[34px] border px-4 text-[12px] font-medium transition-colors disabled:pointer-events-none disabled:opacity-50"
                        disabled={getIsLoadingMore()}
                        onclick={loadMore}
                    >
                        {getIsLoadingMore() ? 'Loading…' : 'Load more'}
                    </button>
                </div>
            {/if}
        {/if}
    </div>
</div>

<ImagePreview
    src={previewSrc}
    alt={previewIndex >= 0 ? items[previewIndex]?.name : ''}
    open={previewIndex >= 0}
    onclose={() => {
        previewSequence++;
        previewIndex = -1;
        previewSrc = '';
    }}
    hasPrev={previewIndex > 0}
    hasNext={previewIndex < items.length - 1}
    onprev={() => showPreview(previewIndex - 1)}
    onnext={() => showPreview(previewIndex + 1)}
/>
