<script lang="ts">
    import ExtractTab from './ExtractTab.svelte';
    import AdjustTab from './AdjustTab.svelte';
    import PresetsTab from './PresetsTab.svelte';

    const TABS = [
        {id: 'extract', label: 'Extract'},
        {id: 'adjust', label: 'Adjust'},
        {id: 'presets', label: 'Presets'},
    ] as const;
    type TabId = (typeof TABS)[number]['id'];

    let active = $state<TabId>('extract');
    let tabEls = $state<HTMLButtonElement[]>([]);

    function select(index: number, focus = false) {
        active = TABS[index].id;
        if (focus) tabEls[index]?.focus();
    }

    function handleKeydown(e: KeyboardEvent) {
        const current = TABS.findIndex(t => t.id === active);
        let next = -1;
        if (e.key === 'ArrowRight') next = (current + 1) % TABS.length;
        else if (e.key === 'ArrowLeft')
            next = (current - 1 + TABS.length) % TABS.length;
        else if (e.key === 'Home') next = 0;
        else if (e.key === 'End') next = TABS.length - 1;
        if (next < 0) return;
        e.preventDefault();
        select(next, true);
    }
</script>

<div class="flex min-h-0 flex-1 flex-col">
    <!-- svelte-ignore a11y_interactive_supports_focus -->
    <div
        class="border-border flex shrink-0 border-b px-2"
        role="tablist"
        aria-label="Left panel"
        onkeydown={handleKeydown}
    >
        {#each TABS as tab, i (tab.id)}
            {@const selected = active === tab.id}
            <button
                bind:this={tabEls[i]}
                type="button"
                role="tab"
                id="left-tab-{tab.id}"
                aria-selected={selected}
                aria-controls="left-panel-{tab.id}"
                tabindex={selected ? 0 : -1}
                class="relative h-[42px] flex-1 text-[12.5px] font-medium transition-colors duration-100 focus-visible:outline-offset-[-2px]
                    {selected
                    ? 'text-fg-primary'
                    : 'text-fg-secondary hover:text-fg-primary'}"
                onclick={() => select(i)}
            >
                {tab.label}
                {#if selected}
                    <span
                        class="bg-accent absolute inset-x-0 bottom-[-1px] h-0.5"
                        aria-hidden="true"
                    ></span>
                {/if}
            </button>
        {/each}
    </div>

    <div
        class="min-h-0 flex-1 overflow-y-auto pb-6"
        role="tabpanel"
        id="left-panel-{active}"
        aria-labelledby="left-tab-{active}"
    >
        {#if active === 'extract'}
            <ExtractTab />
        {:else if active === 'adjust'}
            <AdjustTab />
        {:else}
            <PresetsTab />
        {/if}
    </div>
</div>
