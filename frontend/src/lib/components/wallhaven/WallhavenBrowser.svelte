<script lang="ts">
    import {onMount} from 'svelte';
    import WallhavenFilters from './WallhavenFilters.svelte';
    import WallpaperGrid from './WallpaperGrid.svelte';
    import {
        getResults,
        getIsSearching,
        getIsLoadingMore,
        getHasMore,
        getSearchError,
        getQuery,
        setQuery,
        search,
        loadMore,
        initializeSearch,
    } from '$lib/stores/wallhaven.svelte';
    import {observeIntersection} from '$lib/utils/intersection';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import LoadingState from '$lib/components/shared/LoadingState.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {setVisibleItems} from '$lib/stores/wallpapers.svelte';
    import {fromWallhaven} from '$lib/utils/wallpaper-items';
    import {t} from '$lib/i18n/i18n.svelte';

    let scrollContainer = $state<HTMLDivElement | null>(null);
    let sentinel = $state<HTMLDivElement | null>(null);

    onMount(() => {
        void initializeSearch();
    });

    // The details panel and the selection read the list that the grid shows.
    $effect(() => {
        setVisibleItems(getResults().map(fromWallhaven));
        return () => setVisibleItems([]);
    });

    // Re-observe on every results change so the sentinel fires again even if it
    // stays intersecting — IntersectionObserver only reports *transitions*, so
    // a sentinel that's permanently in-view (first page smaller than viewport)
    // would otherwise trigger only once. Re-observing pumps loadMore until the
    // viewport fills or hasMore becomes false.
    $effect(() => {
        if (!sentinel || !scrollContainer) return;
        getResults().length;
        return observeIntersection(
            sentinel,
            entry => {
                if (
                    entry.isIntersecting &&
                    getHasMore() &&
                    !getIsSearching() &&
                    !getIsLoadingMore() &&
                    !getSearchError()
                ) {
                    loadMore();
                }
            },
            {root: scrollContainer, rootMargin: '400px 0px'}
        );
    });
</script>

<div class="flex h-full flex-col">
    <WallhavenFilters />

    <div class="flex-1 overflow-y-auto p-5" bind:this={scrollContainer}>
        {#if getIsSearching() && getResults().length === 0}
            <LoadingState message={t('Searching wallhaven…')} />
        {:else if getSearchError() && getResults().length === 0}
            <EmptyState
                title={t('Search failed')}
                body={getSearchError()}
                actionLabel={t('Retry')}
                onaction={search}
            />
        {:else if getResults().length === 0}
            <EmptyState
                title={getQuery()
                    ? t('No matches found')
                    : t('No wallpapers to show')}
                body={getQuery()
                    ? t(
                          'Nothing on wallhaven matches "{query}" with the current filters. Try a different query or reset filters.',
                          {query: getQuery()}
                      )
                    : t(
                          'Try a search term, or browse by category and purity to discover wallpapers.'
                      )}
                actionLabel={getQuery() ? t('Clear search') : undefined}
                onaction={getQuery()
                    ? () => {
                          setQuery('');
                          search();
                      }
                    : undefined}
            >
                {#snippet icon()}
                    <SearchIcon size="h-[26px] w-[26px]" strokeWidth={1.5} />
                {/snippet}
            </EmptyState>
        {:else}
            <WallpaperGrid wallpapers={getResults()} />

            <div bind:this={sentinel} class="h-1 w-full"></div>

            {#if getSearchError() && !getIsLoadingMore()}
                <div
                    class="text-fg-secondary flex h-12 items-center justify-center gap-3 text-[11.5px]"
                >
                    <span>{getSearchError()}</span>
                    <button
                        class="text-accent hover:text-accent-hover"
                        onclick={loadMore}>{t('Retry')}</button
                    >
                </div>
            {:else if getHasMore()}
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
            {:else}
                <div
                    class="text-fg-secondary flex h-12 items-center justify-center text-[11.5px]"
                >
                    {t('End of results')}
                </div>
            {/if}
        {/if}
    </div>
</div>
