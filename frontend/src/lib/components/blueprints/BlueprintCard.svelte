<script lang="ts">
    import ThemeCard from './ThemeCard.svelte';
    import {
        getCachedThumbnail,
        loadThumbnail,
    } from '$lib/stores/imagecache.svelte';
    import {getApplyRecord, isActive} from '$lib/stores/activeTheme.svelte';
    import {getIsApplying} from '$lib/stores/theme.svelte';
    import {formatBlueprintMeta} from '$lib/utils/format';
    import type {Blueprint} from '$lib/types/theme';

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
    let isLight = $derived(
        blueprint.palette?.mode
            ? blueprint.palette.mode === 'light'
            : !!blueprint.palette?.lightMode
    );
    let overrideCount = $derived(
        Object.values(blueprint.appOverrides ?? {}).filter(
            overrides => Object.keys(overrides).length > 0
        ).length
    );
    let record = $derived(getApplyRecord(blueprint.name));
    let meta = $derived(
        formatBlueprintMeta({
            timestamp: blueprint.timestamp,
            light: isLight,
            appCount: record?.appCount,
            overrideCount,
        })
    );
    let active = $derived(isActive('blueprint', blueprint.name));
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
    editTitle="Load into the editor. Nothing is applied until you click Apply theme."
    {onedit}
    applyLabel={active ? 'Applied' : 'Apply'}
    applyDisabled={active || getIsApplying()}
    {onapply}
    {ondelete}
/>
