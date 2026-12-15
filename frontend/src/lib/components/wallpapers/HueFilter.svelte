<script lang="ts">
    import {HUES, type HueId} from '$lib/utils/hue-filter';
    import {N_, t} from '$lib/i18n/i18n.svelte';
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

    // The tooltip of each swatch names its color.
    const HUE_NAMES: Record<HueId, string> = {
        red: N_('red'),
        yellow: N_('yellow'),
        green: N_('green'),
        cyan: N_('cyan'),
        blue: N_('blue'),
        magenta: N_('magenta'),
    };
</script>

<div class="flex items-center gap-1.5">
    <span class="text-fg-secondary me-1 text-[12px]"
        >{t('Filter by color')}</span
    >
    {#each HUES as h (h.id)}
        <button
            type="button"
            class="h-[22px] w-[22px] border transition-shadow
                {hue === h.id
                ? 'border-fg-primary ring-accent ring-1'
                : 'border-border hover:border-fg-dimmed'}"
            style:background-color={h.hex}
            onclick={() => toggleHue(h.id)}
            title={t(HUE_NAMES[h.id])}
            aria-label={t(h.label)}
            aria-pressed={hue === h.id}
        ></button>
    {/each}
    {#if hue}
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary ms-1 text-[12px] transition-colors"
            onclick={() => setHue('')}>{t('Clear')}</button
        >
        {#if done < items.length}
            <span
                class="text-fg-secondary ms-1 text-[12px] tabular-nums"
                role="status"
                >{t('Scanning colors {done} / {total}', {
                    done,
                    total: items.length,
                })}</span
            >
        {/if}
    {/if}
</div>
