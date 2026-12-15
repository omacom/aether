<script lang="ts">
    import {onMount, onDestroy} from 'svelte';
    import {setActiveTab, showToast} from '$lib/stores/ui.svelte';
    import {
        loadFullImage,
        getCachedFullImage,
    } from '$lib/stores/imagecache.svelte';
    import {getLabels, getAssignments} from '$lib/stores/tags.svelte';
    import {
        getExportBusy,
        startExport,
    } from '$lib/stores/favoritesExport.svelte';
    import {
        getSelectedKey,
        selectItem,
        setPreviewHandler,
        setVisibleItems,
    } from '$lib/stores/wallpapers.svelte';
    import WallpaperCard from '$lib/components/wallpapers/WallpaperCard.svelte';
    import HueFilter from '$lib/components/wallpapers/HueFilter.svelte';
    import {
        getHue,
        matchesActiveHue,
        setHue,
        startHueScan,
    } from '$lib/stores/huefilter.svelte';
    import ImagePreview from '$lib/components/shared/ImagePreview.svelte';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import LoadingState from '$lib/components/shared/LoadingState.svelte';
    import ViewHeader from '$lib/components/shared/ViewHeader.svelte';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import {
        getCardSize,
        WALLPAPER_CARD_MIN_WIDTH,
    } from '$lib/stores/cardsize.svelte';
    import {fromFavorite} from '$lib/utils/wallpaper-items';
    import {
        getFavorites,
        getFavoritesError,
        refreshFavorites,
        type Favorite,
    } from '$lib/stores/favorites.svelte';
    import {t, tn} from '$lib/i18n/i18n.svelte';

    let favorites = $derived(getFavorites());
    let loadError = $derived(getFavoritesError());
    let isLoading = $state(true);
    let filterTag = $state<string>('');
    let previewIndex = $state(-1);
    let previewSrc = $state<string>('');
    let current = true;
    let previewSequence = 0;
    onDestroy(() => {
        current = false;
        previewSequence++;
    });

    let allLabels = $derived(getLabels());
    let allAssignments = $derived(getAssignments());

    let beforeHue = $derived(
        filterTag
            ? favorites.filter(f => allAssignments[f.path] === filterTag)
            : favorites
    );
    let selectedKey = $derived(getSelectedKey());
    let hue = $derived(getHue());
    let filtered = $derived(
        hue ? beforeHue.filter(f => matchesActiveHue(f.path)) : beforeHue
    );
    let scanItems = $derived(hue ? beforeHue.map(fromFavorite) : []);
    $effect(() => {
        if (!hue) return;
        return startHueScan(scanItems);
    });

    let items = $derived(filtered.map(fromFavorite));
    let countText = $derived(
        filterTag || hue
            ? tn(
                  '{shown} of {count} wallpaper',
                  '{shown} of {count} wallpapers',
                  favorites.length,
                  {shown: filtered.length}
              )
            : tn('{count} wallpaper', '{count} wallpapers', favorites.length)
    );
    $effect(() => {
        setVisibleItems(items);
        return () => setVisibleItems([]);
    });

    onMount(() => {
        void loadFavorites();
        // `Preview full-size` of the details panel opens the preview here.
        return setPreviewHandler(item => {
            const index = filtered.findIndex(f => f.path === item.key);
            if (index >= 0) void handlePreview(index);
        });
    });

    // Re-sync with the backend on every mount so favourites added via the
    // CLI/IPC while this tab was closed show up. The cards load their own
    // thumbnails when they come into view.
    async function loadFavorites() {
        isLoading = true;
        try {
            await refreshFavorites();
        } finally {
            isLoading = false;
        }
    }

    async function resolvePreviewSrc(fav: Favorite): Promise<string> {
        if (fav.type === 'github') {
            const {DownloadWallpaper} = await import(
                '../../../../wailsjs/go/main/App'
            );
            return loadFullImage(await DownloadWallpaper(fav.path));
        }
        if (fav.path?.startsWith('http')) return fav.path;
        const cached = getCachedFullImage(fav.path);
        return cached || (await loadFullImage(fav.path));
    }

    async function handlePreview(index: number) {
        const selected = filtered[index];
        if (!selected) return;
        const sequence = ++previewSequence;
        try {
            const source = await resolvePreviewSrc(selected);
            if (
                !current ||
                sequence !== previewSequence ||
                filtered[index]?.path !== selected.path
            )
                return;
            previewSrc = source;
            previewIndex = index;
        } catch {
            if (current && sequence === previewSequence)
                showToast(t('Could not load the wallpaper preview'));
        }
    }
</script>

{#snippet chip(
    active: boolean,
    label: string,
    color: string,
    onclick: () => void
)}
    <button
        class="flex h-[30px] items-center gap-1.5 border px-2.5 text-[12px] transition-colors {active
            ? ''
            : 'text-fg-secondary border-border hover:text-fg-primary'}"
        style={active && color
            ? `background: ${color}24; border-color: ${color}; color: ${color};`
            : ''}
        class:text-accent={active && !color}
        class:border-accent={active && !color}
        class:bg-accent-muted={active && !color}
        aria-pressed={active}
        {onclick}
    >
        {#if color}
            <span class="h-2 w-2 shrink-0" style:background-color={color}
            ></span>
        {/if}
        {label}
    </button>
{/snippet}

<div class="flex h-full flex-col">
    <ViewHeader>
        <HueFilter items={scanItems} />
        <span class="bg-border h-4 w-px"></span>
        <span class="text-fg-secondary me-2 shrink-0 text-[12px] tabular-nums"
            >{countText}</span
        >

        {#if allLabels.length > 0}
            <span class="bg-border h-4 w-px"></span>
            <div class="flex flex-wrap items-center gap-1">
                {@render chip(!filterTag, t('All'), '', () => (filterTag = ''))}
                {#each allLabels as label}
                    {@render chip(
                        filterTag === label.id,
                        label.name,
                        label.color,
                        () =>
                            (filterTag = filterTag === label.id ? '' : label.id)
                    )}
                {/each}
            </div>
        {/if}

        <div class="ms-auto flex shrink-0 items-center gap-2">
            <button
                class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-[30px] border px-3 text-[12px] font-medium transition-colors disabled:pointer-events-none disabled:opacity-45"
                disabled={filtered.length === 0 || getExportBusy()}
                onclick={() => startExport(filtered.map(f => f.path))}
                title={t('Export the listed favorites as a .zip archive')}
                >{t('Export as .zip')}</button
            >
            <span class="text-fg-secondary text-[12px]"
                >{t('Palette preview on every card')}</span
            >
            <CardSizeToggle />
        </div>
    </ViewHeader>

    <div class="flex-1 overflow-y-auto p-5">
        {#if loadError}
            <div
                class="border-destructive/40 bg-destructive/8 text-fg-primary mb-4 flex items-center justify-between gap-3 border px-3.5 py-2.5 text-[12px]"
                role="alert"
            >
                <span>{loadError}</span>
                <button
                    class="text-accent hover:text-accent-hover shrink-0 px-2 py-1 text-[12px] font-medium transition-colors"
                    onclick={loadFavorites}
                    disabled={isLoading}>{t('Retry')}</button
                >
            </div>
        {/if}
        {#if isLoading}
            <LoadingState message={t('Loading favorites…')} />
        {:else if filtered.length === 0 && !loadError}
            {#if filterTag || hue}
                <EmptyState
                    title={filterTag
                        ? t('No favorites with this label')
                        : t('No favorites with this color')}
                    body={t(
                        'Try a different label or remove the filter to see all favorites.'
                    )}
                    actionLabel={t('Clear filter')}
                    onaction={() => {
                        filterTag = '';
                        setHue('');
                    }}
                >
                    {#snippet icon()}
                        <svg
                            class="h-[26px] w-[26px]"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.5"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                        >
                            <path
                                d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                            ></path>
                        </svg>
                    {/snippet}
                </EmptyState>
            {:else}
                <EmptyState
                    title={t('No favorites yet')}
                    body={t(
                        'Tap the heart on any wallpaper in Wallhaven or Local to save it here for quick access.'
                    )}
                    actionLabel={t('Browse Wallhaven')}
                    onaction={() => setActiveTab('wallhaven')}
                    secondaryLabel={t('Browse Local')}
                    onsecondary={() => setActiveTab('local')}
                >
                    {#snippet icon()}
                        <svg
                            class="h-[26px] w-[26px]"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.5"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                        >
                            <path
                                d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                            ></path>
                        </svg>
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
                {#each items as item (item.key)}
                    <WallpaperCard
                        {item}
                        selected={selectedKey === item.key}
                        onselect={() => selectItem(item.key)}
                    />
                {/each}
            </div>
        {/if}
    </div>
</div>

<ImagePreview
    src={previewSrc}
    alt={previewIndex >= 0
        ? filtered[previewIndex]?.data?.name || t('Favorite wallpaper')
        : ''}
    open={previewIndex >= 0}
    onclose={() => {
        previewSequence++;
        previewIndex = -1;
        previewSrc = '';
    }}
    hasPrev={previewIndex > 0}
    hasNext={previewIndex < filtered.length - 1}
    onprev={() => handlePreview(previewIndex - 1)}
    onnext={() => handlePreview(previewIndex + 1)}
/>
