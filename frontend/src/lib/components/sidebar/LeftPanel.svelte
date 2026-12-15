<script lang="ts">
    import ExtractTab from './ExtractTab.svelte';
    import AdjustTab from './AdjustTab.svelte';
    import PresetsTab from './PresetsTab.svelte';
    import ColorPickerDialog from '$lib/components/color-picker/ColorPickerDialog.svelte';
    import {
        getColorPickerOpen,
        setColorPickerOpen,
    } from '$lib/stores/ui.svelte';
    import {t, N_} from '$lib/i18n/i18n.svelte';

    let {withInspector = false}: {withInspector?: boolean} = $props();

    const TABS = [
        {id: 'extract', label: N_('Extract')},
        {id: 'adjust', label: N_('Adjust')},
        {id: 'presets', label: N_('Presets')},
    ] as const;
    type TabId = (typeof TABS)[number]['id'];

    let tabs = $derived(
        withInspector
            ? [...TABS, {id: 'color', label: N_('Color')} as const]
            : TABS
    );
    let tool = $state<TabId>('extract');
    let active = $derived(
        withInspector && getColorPickerOpen() ? 'color' : tool
    );
    let tabEls = $state<HTMLButtonElement[]>([]);

    function select(index: number, focus = false) {
        const next = tabs[index].id;
        if (withInspector) setColorPickerOpen(next === 'color');
        if (next !== 'color') tool = next;
        if (focus) tabEls[index]?.focus();
    }

    function handleKeydown(e: KeyboardEvent) {
        const current = tabs.findIndex(tab => tab.id === active);
        let next = -1;
        if (e.key === 'ArrowRight') next = (current + 1) % tabs.length;
        else if (e.key === 'ArrowLeft')
            next = (current - 1 + tabs.length) % tabs.length;
        else if (e.key === 'Home') next = 0;
        else if (e.key === 'End') next = tabs.length - 1;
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
        aria-label={t('Theme tools')}
        onkeydown={handleKeydown}
    >
        {#each tabs as tab, i (tab.id)}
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
                {t(tab.label)}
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
        class="min-h-0 flex-1 {active === 'color'
            ? 'flex flex-col'
            : 'overflow-y-auto pb-6'}"
        role="tabpanel"
        id="left-panel-{active}"
        aria-labelledby="left-tab-{active}"
    >
        {#if active === 'color'}
            <ColorPickerDialog />
        {:else if active === 'extract'}
            <ExtractTab />
        {:else if active === 'adjust'}
            <AdjustTab />
        {:else}
            <PresetsTab />
        {/if}
    </div>
</div>
