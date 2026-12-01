<script lang="ts">
    import {HUES} from '$lib/utils/hue-filter';
    import {
        countScanned,
        getHue,
        setHue,
        toggleHue,
    } from '$lib/stores/huefilter.svelte';
    import type {WallpaperItem} from '$lib/utils/wallpaper-items';

    // `items` are the cards of the source before the hue filter. While a hue
    // is on, the source reads the dominant colors of each item. The bar shows
    // the progress of that work.
    let {items = []}: {items?: WallpaperItem[]} = $props();

    let hue = $derived(getHue());
    let done = $derived(hue ? countScanned(items) : 0);
</script>

<div class="flex items-center gap-1.5">
    <span class="text-fg-secondary mr-1 text-[12px]">Filter by color</span>
    {#each HUES as h (h.id)}
        <button
            type="button"
            class="h-[22px] w-[22px] border transition-shadow
                {hue === h.id
                ? 'border-fg-primary ring-accent ring-1'
                : 'border-border hover:border-fg-dimmed'}"
            style:background-color={h.hex}
            onclick={() => toggleHue(h.id)}
            title={h.label.replace('Filter ', '')}
            aria-label={h.label}
            aria-pressed={hue === h.id}
        ></button>
    {/each}
    {#if hue}
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary ml-1 text-[12px] transition-colors"
            onclick={() => setHue('')}>Clear</button
        >
        {#if done < items.length}
            <span
                class="text-fg-secondary ml-1 text-[12px] tabular-nums"
                role="status">Scanning colors {done} / {items.length}</span
            >
        {/if}
    {/if}
</div>
