<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import BlueprintsView from '$lib/components/blueprints/BlueprintsView.svelte';
    import OmarchyThemes from '$lib/components/blueprints/OmarchyThemes.svelte';
    import {
        getLibraryTab,
        setLibraryTab,
        type LibraryTab,
    } from '$lib/stores/ui.svelte';
    import {importThemeFile} from '$lib/actions/importActions';
    import {getOmarchyAvailable} from '$lib/stores/omarchy.svelte';

    const TABS: {id: LibraryTab; label: string; omarchyOnly: boolean}[] = [
        {id: 'blueprints', label: 'My blueprints', omarchyOnly: false},
        {id: 'system', label: 'System themes', omarchyOnly: true},
    ];

    const importOptions = [
        {type: 'base16', label: 'Base16', ext: '.yaml'},
        {type: 'toml', label: 'Colors', ext: '.toml'},
        {type: 'blueprint', label: 'Blueprint', ext: '.json'},
    ] as const;
    let showImportMenu = $state(false);

    let tab = $derived(getLibraryTab());
    let omarchyAvailable = $derived(getOmarchyAvailable());
    let visibleTabs = $derived(
        TABS.filter(t => !t.omarchyOnly || omarchyAvailable)
    );
</script>

<svelte:window
    onkeydown={e => {
        if (e.key === 'Escape' && showImportMenu) showImportMenu = false;
    }}
/>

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
        {#snippet actions()}
            <div class="relative">
                <button
                    type="button"
                    class="border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus flex h-[34px] items-center gap-[5px] border px-3 text-[12px] font-medium transition-colors"
                    onclick={() => (showImportMenu = !showImportMenu)}
                    aria-haspopup="menu"
                    aria-expanded={showImportMenu}
                    >Import<svg
                        class="h-[11px] w-[11px]"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2.2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
                    ></button
                >
                {#if showImportMenu}
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <div
                        class="fixed inset-0 z-30"
                        onclick={() => (showImportMenu = false)}
                        role="presentation"
                    ></div>
                    <div
                        class="bg-bg-secondary border-border shadow-(--shadow-panel) absolute right-0 top-[calc(100%+8px)] z-40 min-w-[200px] border py-1"
                        role="menu"
                    >
                        {#each importOptions as option}
                            <button
                                type="button"
                                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] w-full items-center justify-between gap-4 px-3 text-left text-[12px] transition-colors"
                                role="menuitem"
                                onclick={() => {
                                    showImportMenu = false;
                                    importThemeFile(option.type);
                                }}
                            >
                                <span>{option.label}</span>
                                <span
                                    class="text-fg-secondary font-mono text-[10.5px] font-medium"
                                    >{option.ext}</span
                                >
                            </button>
                        {/each}
                    </div>
                {/if}
            </div>
        {/snippet}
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
