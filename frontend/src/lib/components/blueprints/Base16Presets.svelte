<script lang="ts">
    import {onMount} from 'svelte';
    import ThemeCard from './ThemeCard.svelte';
    import ThemeCardSkeleton from './ThemeCardSkeleton.svelte';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {
        LIBRARY_CARD_MIN_WIDTH,
        getLibraryCardSize,
    } from '$lib/stores/cardsize.svelte';
    import {
        filterByQuery,
        getBase16Presets,
        getBase16Loading,
        getLibraryQuery,
        loadBase16Presets,
        setLibraryQuery,
    } from '$lib/stores/library.svelte';
    import {isActive} from '$lib/stores/activeTheme.svelte';
    import {getIsApplying} from '$lib/stores/theme.svelte';
    import {
        applyBase16Preset,
        editBase16Preset,
    } from '$lib/actions/importActions';
    import {t} from '$lib/i18n/i18n.svelte';

    let presets = $derived(getBase16Presets());
    let shown = $derived(filterByQuery(presets, p => p.name));
    let isLoading = $derived(getBase16Loading());
    let query = $derived(getLibraryQuery());
    let columns = $derived(LIBRARY_CARD_MIN_WIDTH[getLibraryCardSize()]);

    onMount(() => {
        void loadBase16Presets();
    });

    function slugOf(name: string): string {
        return (
            name
                .toLowerCase()
                .replace(/[^a-z0-9]+/g, '-')
                .replace(/^-+|-+$/g, '') || 'theme'
        );
    }
</script>

{#if isLoading}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({columns}px, 1fr))"
    >
        {#each Array(8) as _, i (i)}
            <ThemeCardSkeleton />
        {/each}
    </div>
{:else if presets.length === 0}
    <EmptyState title={t('No Base16 presets found')} />
{:else if shown.length === 0}
    <EmptyState
        title={t('No themes match "{query}"', {query: query.trim()})}
        actionLabel={t('Clear')}
        onaction={() => setLibraryQuery('')}
    >
        {#snippet icon()}
            <SearchIcon size="h-[26px] w-[26px]" strokeWidth={1.5} />
        {/snippet}
    </EmptyState>
{:else}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({columns}px, 1fr))"
    >
        {#each shown as preset (preset.id)}
            {@const active = isActive('base16', preset.id)}
            <ThemeCard
                name={preset.name}
                colors={preset.colors ?? []}
                slug={slugOf(preset.name)}
                meta={t('Base16 · import to edit')}
                {active}
                editTitle={t(
                    'Load the colors into the editor. Nothing is applied until you click Apply theme.'
                )}
                onedit={() => editBase16Preset(preset)}
                applyLabel={active ? t('Applied') : t('Apply')}
                applyDisabled={active || getIsApplying()}
                onapply={() => applyBase16Preset(preset)}
            />
        {/each}
    </div>
{/if}
