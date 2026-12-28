<script lang="ts">
    import {tick} from 'svelte';
    import {
        canAddPalette,
        getPaletteColors,
        getShownMode,
        hasTwoPalettes,
        isOtherPaletteEdited,
        switchPalette,
    } from '$lib/stores/themeDocument.svelte';
    import {
        addOtherPalette,
        getIsAddingPalette,
    } from '$lib/actions/paletteActions.svelte';
    import {t, N_} from '$lib/i18n/i18n.svelte';
    import type {ThemeMode} from '$lib/types/themeToml';
    import {rovingIndex} from './settings/roving';

    const MODES: {mode: ThemeMode; label: string}[] = [
        {mode: 'dark', label: N_('Dark')},
        {mode: 'light', label: N_('Light')},
    ];

    let shown = $derived(getShownMode());
    let two = $derived(hasTwoPalettes());
    let adding = $derived(getIsAddingPalette());
    let edited = $derived(isOtherPaletteEdited());
    let radios = $state<HTMLButtonElement[]>([]);

    async function add() {
        if (!(await addOtherPalette())) return;
        await tick();
        radios[MODES.findIndex(m => m.mode === getShownMode())]?.focus();
    }

    function keydown(e: KeyboardEvent) {
        if (e.ctrlKey || e.altKey || e.metaKey) return;
        const current = MODES.findIndex(m => m.mode === shown);
        const next = rovingIndex(e, current, MODES.length);
        if (next < 0) return;
        e.preventDefault();
        switchPalette(MODES[next].mode);
        radios[next]?.focus();
    }
</script>

{#if two}
    <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
        <span class="text-fg-secondary text-[12px]" id="palette-switch-label"
            >{t('Editing')}</span
        >
        <div
            class="border-border-input flex gap-[2px] border p-[2px]"
            role="radiogroup"
            tabindex="-1"
            aria-labelledby="palette-switch-label"
            onkeydown={keydown}
        >
            {#each MODES as { mode, label }, i (mode)}
                {@const checked = shown === mode}
                {@const colors = getPaletteColors(mode)}
                <button
                    bind:this={radios[i]}
                    type="button"
                    role="radio"
                    aria-checked={checked}
                    tabindex={checked ? 0 : -1}
                    class="flex min-h-7 items-center gap-2 border pe-2.5 ps-1.5 text-[12px] font-medium {checked
                        ? 'bg-bg-elevated text-fg-primary border-accent'
                        : 'text-fg-secondary hover:text-fg-primary border-transparent'}"
                    onclick={() => switchPalette(mode)}
                >
                    {#if colors}
                        <span
                            class="border-border-focus flex h-[18px] w-[30px] shrink-0 items-end gap-0.5 border p-[3px]"
                            style:background-color={colors.palette[0]}
                            aria-hidden="true"
                            dir="ltr"
                            data-chip={mode}
                        >
                            {#each [colors.palette[7], colors.extendedColors.accent || colors.palette[4], colors.palette[1], colors.palette[2]] as bar, n (n)}
                                <i
                                    class="block w-1 {n === 0
                                        ? 'h-[10px]'
                                        : 'h-1.5'}"
                                    style:background-color={bar}
                                ></i>
                            {/each}
                        </span>
                    {/if}
                    <span>{t(label)}</span>
                    {#if edited && !checked}
                        <span
                            class="bg-warning h-1.5 w-1.5 shrink-0"
                            title={t('Edited')}
                            aria-hidden="true"
                            data-edited
                        ></span>
                        <span class="sr-only">, {t('Edited')}</span>
                    {/if}
                </button>
            {/each}
        </div>
    </div>
{:else if canAddPalette()}
    <!-- aria-disabled keeps the focus on the button while it works. -->
    <button
        type="button"
        class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex min-h-7 items-center gap-2 px-2.5 text-[12px] font-medium aria-disabled:cursor-default aria-disabled:opacity-50"
        aria-disabled={adding || undefined}
        onclick={add}
    >
        <svg
            class="h-[13px] w-[13px] shrink-0"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg
        >
        {adding
            ? t('Adding…')
            : shown === 'light'
              ? t('Add dark palette')
              : t('Add light palette')}
    </button>
{/if}
