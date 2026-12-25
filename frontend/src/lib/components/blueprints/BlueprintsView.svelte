<script lang="ts">
    import {onMount, tick} from 'svelte';
    import BlueprintCard from './BlueprintCard.svelte';
    import ThemeCardSkeleton from './ThemeCardSkeleton.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {
        loadBlueprintIntoEditor,
        applyBlueprintFromLibrary,
    } from '$lib/actions/blueprintActions';
    import {importThemeFile} from '$lib/actions/importActions';
    import type {Blueprint} from '$lib/types/theme';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {
        LIBRARY_CARD_MIN_WIDTH,
        getLibraryCardSize,
    } from '$lib/stores/cardsize.svelte';
    import {
        getBlueprints,
        getBlueprintsLoading,
        filterByQuery,
        getLibraryQuery,
        setLibraryQuery,
        getFocusAfterSave,
        setFocusAfterSave,
        loadBlueprints,
        removeBlueprint,
    } from '$lib/stores/library.svelte';
    import {
        forgetBlueprint,
        sortBlueprints,
    } from '$lib/stores/activeTheme.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let {onsave}: {onsave: () => void} = $props();

    let grid = $state<HTMLElement | null>(null);
    let blueprints = $derived(sortBlueprints(getBlueprints()));
    let shown = $derived(filterByQuery(blueprints, b => b.name));
    let query = $derived(getLibraryQuery());
    let isLoading = $derived(getBlueprintsLoading());

    onMount(() => {
        loadBlueprints();
    });

    // A saved card shows at its place in the sort order and takes the focus.
    $effect(() => {
        const name = getFocusAfterSave();
        if (!name || isLoading || !grid) return;
        const exists = blueprints.some(b => b.name === name);
        if (!exists) return;
        setFocusAfterSave('');
        tick().then(() => {
            grid?.querySelector<HTMLElement>(
                `[data-theme-card="${CSS.escape(name)}"]`
            )?.focus();
        });
    });

    async function handleDelete({name, filename = ''}: Blueprint) {
        try {
            const {DeleteBlueprint} = await import(
                '../../../../bindings/aether/app'
            );
            await DeleteBlueprint(filename);
            removeBlueprint(filename);
            forgetBlueprint(
                name,
                filename,
                getBlueprints().some(b => b.name === name)
            );
            showToast(t('Deleted: {name}', {name}));
        } catch {
            showToast(t('Couldn’t delete that theme'));
        }
    }

    function handleEdit(bp: Blueprint) {
        try {
            loadBlueprintIntoEditor(bp);
        } catch {
            showToast(t('Couldn’t load that blueprint'));
        }
    }
</script>

{#if isLoading}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getLibraryCardSize()
        ]}px, 1fr))"
    >
        {#each Array(8) as _, i (i)}
            <ThemeCardSkeleton />
        {/each}
    </div>
{:else if blueprints.length === 0}
    <EmptyState
        title={t('No blueprints yet')}
        body={t(
            'A blueprint saves the full theme. Save the current theme, or import a file.'
        )}
        actionLabel={t('Save current theme')}
        onaction={onsave}
        secondaryLabel={t('Import')}
        onsecondary={() => importThemeFile('blueprint')}
    >
        {#snippet icon()}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
            >
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 17 12 22 22 17"></polyline>
                <polyline points="2 12 12 17 22 12"></polyline>
            </svg>
        {/snippet}
    </EmptyState>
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
        bind:this={grid}
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getLibraryCardSize()
        ]}px, 1fr))"
    >
        {#each shown as bp (bp.filename || bp.name)}
            <BlueprintCard
                blueprint={bp}
                onedit={() => handleEdit(bp)}
                onapply={() => applyBlueprintFromLibrary(bp)}
                ondelete={() => handleDelete(bp)}
            />
        {/each}
    </div>
{/if}
