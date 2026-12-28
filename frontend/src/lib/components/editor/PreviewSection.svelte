<script lang="ts">
    import DesktopSample from './previews/DesktopSample.svelte';
    import TerminalSample from './previews/TerminalSample.svelte';
    import NeovimSample from './previews/NeovimSample.svelte';
    import {
        getPreviewTab,
        setPreviewTab,
        type PreviewTab,
    } from '$lib/stores/ui.svelte';
    import {
        getTerminalBlur,
        resolvedLook,
    } from '$lib/stores/themeDocument.svelte';
    import {drawnLook, hasValues} from '$lib/constants/theme-settings';
    import {t, N_} from '$lib/i18n/i18n.svelte';

    let {onchooseneovim}: {onchooseneovim?: () => void} = $props();

    const TABS: {id: PreviewTab; label: string}[] = [
        {id: 'desktop', label: N_('Desktop')},
        {id: 'terminal', label: N_('Terminal')},
        // A product name. It is not translated.
        {id: 'neovim', label: 'Neovim'},
    ];

    let active = $derived(getPreviewTab());
    // A theme with no window settings keeps the plain samples.
    let values = $derived(resolvedLook());
    let look = $derived(hasValues(values) ? values : undefined);
    let terminalBlur = $derived(getTerminalBlur());
    let capped = $derived(
        active === 'desktop' && !!look && drawnLook(look).capped
    );
    let tabEls = $state<HTMLButtonElement[]>([]);

    function select(index: number, focus = false) {
        setPreviewTab(TABS[index].id);
        if (focus) tabEls[index]?.focus();
    }

    function handleKeydown(e: KeyboardEvent) {
        const current = TABS.findIndex(tab => tab.id === active);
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

<section class="flex flex-col gap-2.5" aria-labelledby="preview-heading">
    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5">
            <h2
                id="preview-heading"
                class="text-fg-primary shrink-0 text-[14px] font-semibold"
            >
                {t('Preview')}
            </h2>
        </div>
        <!-- svelte-ignore a11y_interactive_supports_focus -->
        <div
            class="border-border flex border"
            role="tablist"
            aria-label={t('Preview')}
            onkeydown={handleKeydown}
        >
            {#each TABS as tab, i (tab.id)}
                {@const selected = active === tab.id}
                <button
                    bind:this={tabEls[i]}
                    type="button"
                    role="tab"
                    id="preview-tab-{tab.id}"
                    aria-selected={selected}
                    aria-controls="preview-panel"
                    tabindex={selected ? 0 : -1}
                    class="h-7 px-3 text-[12px] font-medium transition-colors duration-100 {selected
                        ? 'bg-bg-elevated text-fg-primary'
                        : 'text-fg-secondary hover:text-fg-primary'}"
                    onclick={() => select(i)}>{t(tab.label)}</button
                >
            {/each}
        </div>
    </div>

    <div
        id="preview-panel"
        role="tabpanel"
        aria-labelledby="preview-tab-{active}"
    >
        {#if active === 'desktop'}
            <DesktopSample {look} {terminalBlur} />
        {:else if active === 'terminal'}
            <TerminalSample {look} {terminalBlur} />
        {:else}
            {#if onchooseneovim}
                <div
                    class="text-fg-secondary mb-2 flex flex-wrap items-center justify-between gap-x-3 text-[12px]"
                >
                    <span>{t('The sample uses the editor palette.')}</span>
                    <button
                        type="button"
                        class="text-accent flex h-7 items-center gap-1 hover:underline"
                        onclick={onchooseneovim}
                    >
                        {t('Choose colorscheme')}
                        <svg
                            class="h-3.5 w-3.5"
                            viewBox="0 0 16 16"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.5"
                            aria-hidden="true"
                            ><path d="M8 2v12m-5-5 5 5 5-5" /></svg
                        >
                    </button>
                </div>
            {/if}
            <NeovimSample />
        {/if}
        {#if capped}
            <p class="text-fg-secondary mt-2 text-[11.5px]">
                {t('The preview draws large values smaller.')}
            </p>
        {/if}
    </div>
</section>
