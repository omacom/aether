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
        withLoadedThumbnails,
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
        getSearchError,
        loadMore,
        search,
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
    import {computeGridWindow} from '$lib/utils/grid-window';
    import {t} from '$lib/i18n/i18n.svelte';

    // A grid of 10k Local cards freezes the renderer, so the grid mounts only
    // the rows in view, as the Local grid does.
    const CARD_GAP = 14; // matches gap-[14px]
    const GRID_PADDING = 20; // matches p-5 on the scroll container
    const CARD_BORDER = 1;
    const META_ROW_HEIGHT = 64;
    const BUFFER_ROWS = 3;

    let query = $derived(getAllQuery());
    let named = $derived(filterByName(getAllItems(), query));
    let hue = $derived(getHue());
    let items = $derived(
        hue ? named.filter(item => matchesActiveHue(item.key)) : named
    );
    // A GitHub image with no loaded thumbnail does not scan and does not show.
    let scanItems = $derived(hue ? withLoadedThumbnails(named) : []);
    $effect(() => {
        if (!hue) return;
        return startHueScan(scanItems);
    });
    let isLoading = $derived(getLocalIsLoading());
    let selectedKey = $derived(getSelectedKey());
    let previewIndex = $state(-1);
    let previewSrc = $state('');
    let current = true;
    let previewSequence = 0;
    let scrollContainer = $state<HTMLDivElement | null>(null);
    let scrollTop = $state(0);
    let containerHeight = $state(600);
    let containerWidth = $state(800);

    let minCardWidth = $derived(WALLPAPER_CARD_MIN_WIDTH[getCardSize()]);
    let gridWindow = $derived(
        computeGridWindow({
            containerWidth,
            containerHeight,
            scrollTop,
            itemCount: items.length,
            minCardWidth,
            gap: CARD_GAP,
            padding: GRID_PADDING,
            metaRowHeight: META_ROW_HEIGHT,
            cardBorder: CARD_BORDER,
            bufferRows: BUFFER_ROWS,
        })
    );
    let shown = $derived(
        items.slice(gridWindow.visibleStart, gridWindow.visibleEnd)
    );

    $effect(() => {
        if (!scrollContainer) return;
        const container = scrollContainer;
        const measure = () => {
            containerHeight = container.clientHeight;
            containerWidth = container.clientWidth;
        };
        measure();
        const ro = new ResizeObserver(measure);
        ro.observe(container);
        return () => ro.disconnect();
    });

    function handleScroll(e: Event) {
        scrollTop = (e.currentTarget as HTMLDivElement).scrollTop;
    }

    // The selection and the details panel read the whole filtered list.
    $effect(() => {
        setVisibleItems(items);
        return () => setVisibleItems([]);
    });

    // A new search text scrolls the grid to the top.
    $effect(() => {
        query;
        if (scrollContainer) scrollContainer.scrollTop = 0;
        scrollTop = 0;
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
            showToast(t('Couldn’t load Local wallpapers'));
    }

    async function resolvePreviewSrc(item: WallpaperItem): Promise<string> {
        if (item.source === 'favorites' && item.favoriteType === 'wallhaven') {
            const {DownloadWallpaper} = await import(
                '../../../../bindings/aether/app'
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
                showToast(t('Could not load the wallpaper preview'));
        }
    }

    let canLoadMore = $derived(
        getWallhavenResults().length > 0 && getHasMore()
    );
    let wallhavenError = $derived(getSearchError());
</script>

{#snippet wallhavenFailure(retry: () => void)}
    <div
        class="text-fg-secondary flex h-12 items-center justify-center gap-3 text-[11.5px]"
    >
        <span>{wallhavenError}</span>
        <button class="text-accent hover:text-accent-hover" onclick={retry}>
            {t('Retry')}
        </button>
    </div>
{/snippet}

<div class="flex h-full flex-col">
    <ViewHeader>
        <HueFilter items={scanItems} />
        <div class="ms-auto flex shrink-0 items-center gap-3">
            <span class="text-fg-secondary text-[12px]">
                {t('Palette preview on every card')}
            </span>
            <CardSizeToggle />
        </div>
    </ViewHeader>
    <div
        class="flex-1 overflow-y-auto p-5"
        bind:this={scrollContainer}
        onscroll={handleScroll}
    >
        <!-- A failed search has no Wallhaven items, so the error leads. -->
        {#if wallhavenError && getWallhavenResults().length === 0}
            {@render wallhavenFailure(search)}
        {/if}
        {#if items.length === 0 && isLoading}
            <LoadingState message={t('Loading wallpapers…')} />
        {:else if items.length === 0}
            {#if query || hue}
                <EmptyState
                    title={query
                        ? t('No matches for "{query}"', {query})
                        : t('No wallpapers with this color')}
                    body={t('Adjust your search to see more wallpapers.')}
                    actionLabel={query ? t('Clear search') : t('Clear filter')}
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
                    title={t('No wallpapers to show')}
                    body={t(
                        'Add images to your wallpaper folder, or open Wallhaven or GitHub to browse more.'
                    )}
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
            {#if gridWindow.topSpacer > 0}
                <div
                    aria-hidden="true"
                    style="height: {gridWindow.topSpacer}px"
                ></div>
            {/if}
            <div
                class="grid gap-[14px]"
                style:grid-template-columns="repeat(auto-fill, minmax({minCardWidth}px,
                1fr))"
            >
                {#each shown as item (item.key)}
                    <WallpaperCard
                        {item}
                        selected={selectedKey === item.key}
                        onselect={() => selectItem(item.key)}
                    />
                {/each}
            </div>
            {#if gridWindow.bottomSpacer > 0}
                <div
                    aria-hidden="true"
                    style="height: {gridWindow.bottomSpacer}px"
                ></div>
            {/if}
            {#if wallhavenError && getWallhavenResults().length > 0 && !getIsLoadingMore()}
                {@render wallhavenFailure(loadMore)}
            {:else if canLoadMore}
                <div class="flex justify-center pb-1 pt-[22px]">
                    <button
                        type="button"
                        class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-[34px] border px-4 text-[12px] font-medium transition-colors disabled:pointer-events-none disabled:opacity-50"
                        disabled={getIsLoadingMore()}
                        onclick={loadMore}
                    >
                        {getIsLoadingMore() ? t('Loading…') : t('Load more')}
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
