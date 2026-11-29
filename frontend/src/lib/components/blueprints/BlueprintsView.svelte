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
    import {
        LIBRARY_CARD_MIN_WIDTH,
        getCardSize,
    } from '$lib/stores/cardsize.svelte';
    import {
        getBlueprints,
        getBlueprintsLoading,
        getFocusAfterSave,
        setFocusAfterSave,
        loadBlueprints,
        removeBlueprint,
    } from '$lib/stores/library.svelte';
    import {
        forgetBlueprint,
        sortBlueprints,
    } from '$lib/stores/activeTheme.svelte';

    let {onsave}: {onsave: () => void} = $props();

    let grid = $state<HTMLElement | null>(null);
    let blueprints = $derived(sortBlueprints(getBlueprints()));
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

    async function handleDelete(name: string) {
        try {
            const {DeleteBlueprint} = await import(
                '../../../../wailsjs/go/main/App'
            );
            await DeleteBlueprint(name);
            removeBlueprint(name);
            forgetBlueprint(name);
            showToast(`Deleted: ${name}`);
        } catch {
            showToast('Couldn’t delete that theme');
        }
    }

    function handleEdit(bp: Blueprint) {
        try {
            loadBlueprintIntoEditor(bp);
        } catch {
            showToast('Couldn’t load that blueprint');
        }
    }
</script>

{#if isLoading}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getCardSize()
        ]}px, 1fr))"
    >
        {#each Array(8) as _, i (i)}
            <ThemeCardSkeleton />
        {/each}
    </div>
{:else if blueprints.length === 0}
    <EmptyState
        title="No blueprints yet"
        body="A blueprint saves the full theme. Save the current theme, or import a file."
        actionLabel="Save current theme"
        onaction={onsave}
        secondaryLabel="Import"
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
{:else}
    <div
        bind:this={grid}
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getCardSize()
        ]}px, 1fr))"
    >
        {#each blueprints as bp (bp.filename || bp.name)}
            <BlueprintCard
                blueprint={bp}
                onedit={() => handleEdit(bp)}
                onapply={() => applyBlueprintFromLibrary(bp)}
                ondelete={() => handleDelete(bp.name)}
            />
        {/each}
    </div>
{/if}
