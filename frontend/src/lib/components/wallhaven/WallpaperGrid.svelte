<script lang="ts">
    import {onMount} from 'svelte';
    import WallpaperCard from '$lib/components/wallpapers/WallpaperCard.svelte';
    import ImagePreview from '$lib/components/shared/ImagePreview.svelte';
    import {
        getCardSize,
        WALLPAPER_CARD_MIN_WIDTH,
    } from '$lib/stores/cardsize.svelte';
    import {
        getSelectedKey,
        selectItem,
        setPreviewHandler,
    } from '$lib/stores/wallpapers.svelte';
    import {fromWallhaven} from '$lib/utils/wallpaper-items';
    import type * as wallhaven from '../../../../bindings/aether/internal/wallhaven/models';

    type Wallpaper = wallhaven.WallpaperInfo;

    let {wallpapers}: {wallpapers: Wallpaper[]} = $props();
    let previewIndex = $state(-1);
    let selectedKey = $derived(getSelectedKey());
    let items = $derived(wallpapers.map(fromWallhaven));

    function getPreviewSrc(wp: Wallpaper): string {
        return wp.path || wp.thumbs?.original || wp.thumbs?.large || '';
    }

    // `Preview full-size` of the details panel opens the preview here.
    onMount(() =>
        setPreviewHandler(item => {
            const index = items.findIndex(i => i.key === item.key);
            if (index >= 0) previewIndex = index;
        })
    );
</script>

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

<ImagePreview
    src={previewIndex >= 0 ? getPreviewSrc(wallpapers[previewIndex]) : ''}
    alt={previewIndex >= 0 ? wallpapers[previewIndex].id : ''}
    open={previewIndex >= 0}
    onclose={() => (previewIndex = -1)}
    hasPrev={previewIndex > 0}
    hasNext={previewIndex < wallpapers.length - 1}
    onprev={() => previewIndex--}
    onnext={() => previewIndex++}
/>
