<script lang="ts">
    import {untrack} from 'svelte';
    import PaletteTerminal from './PaletteTerminal.svelte';
    import {
        cancelPreview,
        getPreview,
        requestPreview,
    } from '$lib/stores/previews.svelte';
    import {
        getExtractionMode,
        getLightMode,
        getPendingExtractionMode,
    } from '$lib/stores/theme.svelte';
    import {EXTRACTION_MODES} from '$lib/constants/colors';
    import {loadPalette, paletteKey} from '$lib/utils/preview-inputs';
    import type {WallpaperItem} from '$lib/utils/wallpaper-items';
    import {t} from '$lib/i18n/i18n.svelte';

    // The 16 preview colors of the selected item, with the current mode and
    // `Base`. A card and this panel share the result of 1 key.
    let {item}: {item: WallpaperItem} = $props();

    let mode = $derived(getPendingExtractionMode() ?? getExtractionMode());
    let light = $derived(getLightMode());
    let modeLabel = $derived.by(() => {
        const label = EXTRACTION_MODES.find(m => m.value === mode)?.label;
        return label ? t(label) : mode;
    });
    let key = $derived(paletteKey(item, light, mode));
    let colors = $derived(getPreview<string[]>(key));

    $effect(() => {
        const k = key;
        const l = light;
        const m = mode;
        untrack(() => {
            const current = item;
            requestPreview(k, () => loadPalette(current, l, m), {
                priority: 'high',
            });
        });
        return () => cancelPreview(k);
    });
</script>

<section class="flex flex-col gap-2" aria-label={t('Palette preview')}>
    <div class="flex items-baseline justify-between">
        <h3
            class="text-fg-secondary text-[11px] font-semibold uppercase tracking-[0.08em]"
        >
            {t('Palette preview')}
        </h3>
        <span class="text-fg-secondary text-[11.5px]" data-preview-mode
            >{modeLabel} · {light ? t('light') : t('dark')}</span
        >
    </div>
    <div class="grid grid-cols-8 gap-[3px]" dir="ltr" data-palette-grid>
        {#each Array.from({length: 16}, (_, i) => i) as i (i)}
            <span
                class="bg-bg-elevated h-7"
                style:background-color={colors?.[i]}
                style:box-shadow={colors?.[i]
                    ? 'inset 0 0 0 1px rgba(127,127,127,0.18)'
                    : undefined}
                title={colors?.[i]}
                data-palette-swatch
            ></span>
        {/each}
    </div>
    {#if colors && colors.length >= 8}
        <PaletteTerminal {colors} />
    {/if}
</section>
