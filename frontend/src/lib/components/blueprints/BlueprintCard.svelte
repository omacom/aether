<script lang="ts">
    import ThemeCard from './ThemeCard.svelte';
    import {
        getCachedThumbnail,
        loadThumbnail,
    } from '$lib/stores/imagecache.svelte';
    import {isActive} from '$lib/stores/activeTheme.svelte';
    import {getIsApplying} from '$lib/stores/theme.svelte';
    import {formatBlueprintMeta} from '$lib/utils/format';
    import type {Blueprint} from '$lib/types/theme';
    import {t} from '$lib/i18n/i18n.svelte';

    let {
        blueprint,
        onedit,
        onapply,
        ondelete,
    }: {
        blueprint: Blueprint;
        onedit: () => void;
        onapply: () => void;
        ondelete: () => void;
    } = $props();

    let wallpaperPath = $derived(blueprint.palette?.wallpaper ?? '');
    let colors = $derived(blueprint.palette?.colors || []);
    let twoPalettes = $derived(
        !!(blueprint as {otherMode?: unknown}).otherMode
    );
    // A theme with both palettes has a tag instead of the `light` word.
    let isLight = $derived(
        !twoPalettes &&
            (blueprint.palette?.mode
                ? blueprint.palette.mode === 'light'
                : !!blueprint.palette?.lightMode)
    );
    let overrideCount = $derived(
        Object.values(blueprint.appOverrides ?? {}).filter(
            overrides => Object.keys(overrides).length > 0
        ).length
    );
    let meta = $derived(
        formatBlueprintMeta({
            timestamp: blueprint.timestamp,
            light: isLight,
            overrideCount,
        })
    );
    let active = $derived(
        isActive('blueprint', blueprint.name, blueprint.filename)
    );
    let slug = $derived(
        blueprint.name
            .toLowerCase()
            .replace(/[^a-z0-9]+/g, '-')
            .replace(/^-+|-+$/g, '') || 'theme'
    );

    $effect(() => {
        if (wallpaperPath) loadThumbnail(wallpaperPath);
    });
</script>

<ThemeCard
    name={blueprint.name}
    {colors}
    thumbnail={wallpaperPath ? getCachedThumbnail(wallpaperPath) || '' : ''}
    {slug}
    {meta}
    {active}
    editTitle={t(
        'Load into the editor. Nothing is applied until you click Apply theme.'
    )}
    {onedit}
    applyLabel={active ? t('Applied') : t('Apply')}
    applyDisabled={active || getIsApplying()}
    {onapply}
    {ondelete}
>
    {#snippet tags()}
        {#if twoPalettes}
            <span
                class="border-border text-fg-secondary whitespace-nowrap border px-1.5 py-0.5 text-[10.5px]"
                >{t('Light and dark')}</span
            >
        {/if}
    {/snippet}
</ThemeCard>
