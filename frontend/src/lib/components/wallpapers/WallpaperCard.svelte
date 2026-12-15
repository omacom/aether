<script lang="ts">
    import {untrack} from 'svelte';
    import PaletteStrip from '$lib/components/shared/PaletteStrip.svelte';
    import WallpaperThumb from './WallpaperThumb.svelte';
    import {
        getAdditionalImages,
        getExtractionMode,
        getLightMode,
        getPendingExtractionMode,
    } from '$lib/stores/theme.svelte';
    import {
        cancelPreview,
        clearFailedPreview,
        getPreview,
        requestPreview,
    } from '$lib/stores/previews.svelte';
    import {
        dominantKey,
        loadPalette,
        paletteKey,
    } from '$lib/utils/preview-inputs';
    import {observeIntersection} from '$lib/utils/intersection';
    import {isFavorite} from '$lib/stores/favorites.svelte';
    import {
        hasThumbnailFailed,
        loadGitHubThumbnail,
    } from '$lib/stores/imagecache.svelte';
    import {
        itemDimensions,
        toggleItemFavorite,
    } from '$lib/actions/wallpaperActions';
    import {
        formatResolution,
        sourceName,
        type WallpaperItem,
    } from '$lib/utils/wallpaper-items';
    import {t} from '$lib/i18n/i18n.svelte';

    // 1 card for the 4 sources. The card body is a button that selects the
    // item. The heart is a second button on top of the image.
    let {
        item,
        selected = false,
        onselect,
    }: {
        item: WallpaperItem;
        selected?: boolean;
        onselect: () => void;
    } = $props();

    const HEART =
        'M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z';

    let favorited = $derived(isFavorite(item.key));
    let isAdded = $derived(
        !item.remote && getAdditionalImages().includes(item.path)
    );
    let dims = $derived(itemDimensions(item));
    let detail = $derived(
        [
            dims ? formatResolution(dims.width, dims.height) : item.detail,
            sourceName(item),
        ]
            .filter(Boolean)
            .join(' · ')
    );

    // The strip asks for its palette when the card comes into view and drops a
    // job that still waits when the card leaves. The queue keeps the results.
    let root = $state<HTMLDivElement | null>(null);
    let inView = $state(false);
    let mode = $derived(getPendingExtractionMode() ?? getExtractionMode());
    let light = $derived(getLightMode());
    let key = $derived(paletteKey(item, light, mode));
    let strip = $derived(getPreview<string[]>(key));

    $effect(() => {
        if (!root) return;
        return observeIntersection(root, entry => {
            inView = entry.isIntersecting;
        });
    });

    $effect(() => {
        if (!inView) return;
        const k = key;
        const l = light;
        const m = mode;
        untrack(() => {
            const current = item;
            requestPreview(k, () => loadPalette(current, l, m));
        });
        return () => cancelPreview(k);
    });

    // A retry loads the thumbnail again. The strip and the hue scan need a
    // new run too, because the queue keeps a failed result for the session.
    async function retryPreview() {
        if (item.thumb.kind !== 'github') return;
        await loadGitHubThumbnail(item.thumb.url);
        clearFailedPreview(paletteKey(item, light, mode));
        clearFailedPreview(dominantKey(item));
        const current = item;
        const l = light;
        const m = mode;
        requestPreview(key, () => loadPalette(current, l, m));
    }

    let previewFailed = $derived(
        item.thumb.kind === 'github' && hasThumbnailFailed(item.thumb.url)
    );
</script>

<div
    bind:this={root}
    class="bg-bg-secondary group relative border transition-colors duration-100
        {selected
        ? 'border-accent ring-accent ring-1'
        : 'border-border hover:border-border-focus'}"
>
    <button
        type="button"
        class="flex w-full min-w-0 flex-col text-start"
        aria-pressed={selected}
        onclick={onselect}
    >
        <span
            class="bg-bg-primary relative block aspect-[16/10] overflow-hidden"
        >
            <span
                class="block h-full w-full transition-transform duration-300 group-hover:scale-[1.03]"
            >
                <WallpaperThumb thumb={item.thumb} alt="" />
            </span>
        </span>
        <PaletteStrip colors={strip} />
        <span
            class="flex h-[56px] min-w-0 flex-col justify-center gap-0.5 px-3"
        >
            <span
                class="text-fg-primary block truncate text-[13px] font-semibold leading-[1.3]"
                title={item.name}>{item.name}</span
            >
            <span class="text-fg-secondary block truncate font-mono text-[11px]"
                >{detail}</span
            >
        </span>
    </button>

    {#if isAdded}
        <span
            class="bg-overlay text-overlay-fg pointer-events-none absolute start-2 top-2 z-[1] flex h-[26px] items-center px-2 text-[11px] font-medium"
            aria-hidden="true">{t('Extra')}</span
        >
    {/if}

    {#if previewFailed && item.thumb.kind === 'github'}
        <button
            type="button"
            class="bg-overlay text-overlay-fg absolute bottom-[70px] start-2 z-[1] h-[26px] px-2 text-[11px] font-medium"
            onclick={() => void retryPreview()}>{t('Retry preview')}</button
        >
    {/if}

    <button
        type="button"
        class="bg-overlay text-overlay-fg absolute end-2 top-2 z-[1] flex h-[30px] w-[30px] items-center justify-center backdrop-blur-[8px] transition-colors hover:bg-black/80"
        aria-label={t('Favorite {name}', {name: item.name})}
        aria-pressed={favorited}
        title={favorited ? t('Remove from favorites') : t('Add to favorites')}
        onclick={() => void toggleItemFavorite(item)}
    >
        <svg
            class="h-3.5 w-3.5 {favorited ? 'text-destructive' : ''}"
            viewBox="0 0 24 24"
            fill={favorited ? 'currentColor' : 'none'}
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"><path d={HEART}></path></svg
        >
    </button>
</div>
