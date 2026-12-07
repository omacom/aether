<script lang="ts">
    import WallpaperThumb from './WallpaperThumb.svelte';
    import PalettePreview from './PalettePreview.svelte';
    import TagPicker from '$lib/components/shared/TagPicker.svelte';
    import {getIsApplying, getAdditionalImages} from '$lib/stores/theme.svelte';
    import {
        getSelectedItem,
        getUseBusy,
        previewItem,
    } from '$lib/stores/wallpapers.svelte';
    import {
        addExtra,
        itemDimensions,
        openSourcePage,
        setWallpaperOnly,
        useAndExtract,
    } from '$lib/actions/wallpaperActions';
    import {
        getCachedWallhavenTags,
        loadWallhavenTags,
    } from '$lib/stores/wallhaventags.svelte';
    import {formatFileSize} from '$lib/utils/format';
    import {formatResolution, sourceName} from '$lib/utils/wallpaper-items';

    let item = $derived(getSelectedItem());
    let dims = $derived(item ? itemDimensions(item) : undefined);
    let meta = $derived(
        item
            ? [
                  dims ? formatResolution(dims.width, dims.height) : '',
                  sourceName(item),
                  item.size ? formatFileSize(item.size) : '',
              ]
                  .filter(Boolean)
                  .join(' · ')
            : ''
    );
    // The label picker shows for the same items as on `main`: local paths and
    // favorites.
    let canLabel = $derived(
        !!item && (item.source === 'local' || item.source === 'favorites')
    );
    let isAdded = $derived(
        !!item && !item.remote && getAdditionalImages().includes(item.path)
    );

    // Wallhaven tags load 1 time for each ID in a session. A failure shows none.
    let wallhavenId = $derived(item?.wallhavenId ?? '');
    let wallhavenTags = $derived(
        wallhavenId ? getCachedWallhavenTags(wallhavenId) : []
    );
    $effect(() => {
        if (wallhavenId) void loadWallhavenTags(wallhavenId);
    });

    const ICON_BUTTON =
        'border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[34px] w-[34px] items-center justify-center border transition-colors disabled:opacity-45';
</script>

<aside
    class="bg-bg-secondary border-border flex max-h-[42vh] w-full shrink-0 flex-col gap-3 overflow-y-auto border-t px-3 py-3 sm:max-h-none sm:w-[280px] sm:gap-[18px] sm:border-l sm:border-t-0 sm:px-4 sm:py-[18px] min-[1200px]:w-[320px]"
    aria-label="Wallpaper details"
>
    {#if !item}
        <div class="my-auto text-center">
            <p class="text-fg-primary text-[13px] font-semibold">
                Select a wallpaper
            </p>
            <p class="text-fg-secondary mt-1 text-[12px]">
                Its details and actions show here.
            </p>
        </div>
    {:else}
        {#key item.key}
            <div
                class="border-border aspect-[16/10] w-full shrink-0 overflow-hidden border"
            >
                <WallpaperThumb thumb={item.thumb} alt="" eager />
            </div>
        {/key}

        <div class="min-w-0">
            <h2
                class="text-fg-primary break-words text-[14px] font-semibold leading-[1.3]"
            >
                {item.name}
            </h2>
            <p class="text-fg-secondary mt-1 font-mono text-[11px]">{meta}</p>
        </div>

        {#key item.key}
            <PalettePreview {item} />
        {/key}

        <div class="flex flex-col gap-2">
            <button
                type="button"
                class="bg-accent hover:bg-accent-hover text-accent-fg h-[38px] w-full text-[13px] font-semibold transition-colors disabled:opacity-60"
                disabled={getUseBusy()}
                aria-busy={getUseBusy()}
                onclick={() => item && void useAndExtract(item)}
            >
                {getUseBusy()
                    ? item.remote
                        ? 'Downloading…'
                        : 'Applying…'
                    : 'Use and extract palette'}
            </button>
            <button
                type="button"
                class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-9 w-full border text-[12px] font-medium transition-colors disabled:opacity-60"
                disabled={getIsApplying()}
                title="Apply this wallpaper without changing the current palette"
                onclick={() => item && void setWallpaperOnly(item)}
            >
                Set as wallpaper only
            </button>
            <div class="flex gap-2">
                <button
                    type="button"
                    class={ICON_BUTTON}
                    aria-label="Preview full-size"
                    title="Preview wallpaper full-size"
                    onclick={() => item && previewItem(item)}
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
                        ><path d="M15 3h6v6 M9 21H3v-6 M21 3l-7 7 M3 21l7-7"
                        ></path></svg
                    >
                </button>
                <button
                    type="button"
                    class={ICON_BUTTON}
                    aria-label={isAdded
                        ? 'Already in additional images'
                        : 'Add to additional images'}
                    title={isAdded
                        ? 'Already in additional images'
                        : 'Add to additional images (blend into extraction)'}
                    onclick={() => item && void addExtra(item)}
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
                        ><path
                            d={isAdded ? 'M20 6 9 17l-5-5' : 'M12 5v14M5 12h14'}
                        ></path></svg
                    >
                </button>
                {#if item.sourcePage}
                    <button
                        type="button"
                        class={ICON_BUTTON}
                        aria-label="Open source page"
                        title={item.wallhavenId
                            ? 'Open on wallhaven.cc'
                            : 'Open source page'}
                        onclick={() => item && openSourcePage(item)}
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
                            ><path
                                d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6 M15 3h6v6 M10 14 21 3"
                            ></path></svg
                        >
                    </button>
                {/if}
            </div>
        </div>

        {#if canLabel || wallhavenTags.length > 0}
            <div
                class="text-fg-secondary flex flex-wrap items-center gap-x-2 gap-y-1 text-[12px]"
                data-tags-line
            >
                {#if canLabel}
                    <span>Tags:</span>
                    {#key item.key}
                        <TagPicker path={item.path} />
                    {/key}
                    {#if wallhavenTags.length > 0}
                        <span>{wallhavenTags.join(', ')}</span>
                    {/if}
                {:else}
                    <span>Tags: {wallhavenTags.join(', ')}</span>
                {/if}
            </div>
        {/if}
    {/if}
</aside>
