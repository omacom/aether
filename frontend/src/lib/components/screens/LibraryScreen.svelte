<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import BlueprintsView from '$lib/components/blueprints/BlueprintsView.svelte';
    import OmarchyThemes from '$lib/components/blueprints/OmarchyThemes.svelte';
    import {
        getLibraryTab,
        setLibraryTab,
        type LibraryTab,
    } from '$lib/stores/ui.svelte';
    import {getOmarchyAvailable} from '$lib/stores/omarchy.svelte';

    const TABS: {id: LibraryTab; label: string; omarchyOnly: boolean}[] = [
        {id: 'blueprints', label: 'My blueprints', omarchyOnly: false},
        {id: 'system', label: 'System themes', omarchyOnly: true},
    ];

    let tab = $derived(getLibraryTab());
    let omarchyAvailable = $derived(getOmarchyAvailable());
    let visibleTabs = $derived(
        TABS.filter(t => !t.omarchyOnly || omarchyAvailable)
    );
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar title="Library">
        <div class="flex items-center gap-1" role="group" aria-label="Library">
            {#each visibleTabs as t}
                <button
                    type="button"
                    class="h-[34px] px-3 text-[12px] font-medium transition-colors
                        {tab === t.id
                        ? 'text-fg-primary shadow-[inset_0_-2px_0_var(--color-accent)]'
                        : 'text-fg-secondary hover:text-fg-primary'}"
                    aria-pressed={tab === t.id}
                    onclick={() => setLibraryTab(t.id)}>{t.label}</button
                >
            {/each}
        </div>
    </TopBar>
    <div class="min-h-0 flex-1">
        {#key tab}
            {#if tab === 'system' && omarchyAvailable}
                <OmarchyThemes />
            {:else}
                <BlueprintsView />
            {/if}
        {/key}
    </div>
</div>
