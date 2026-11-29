<script lang="ts">
    import {
        getExtendedColors,
        getLightMode,
        getPalette,
    } from '$lib/stores/theme.svelte';
    import {previewRoles} from '$lib/utils/preview-roles';
    import {TERMINAL_ROWS} from '$lib/constants/preview-samples';

    let palette = $derived(getPalette());
    let r = $derived(
        previewRoles(palette, getExtendedColors(), getLightMode())
    );
</script>

{#snippet prompt(dirty: boolean)}
    <span data-part="prompt" style:color={r.cyan} style:font-weight="700"
        >aether</span
    >{' '}<span
        data-part="prompt"
        style:color={r.cyan}
        style:font-style="italic">main</span
    >{' '}{#if dirty}<span data-part="prompt" style:color={r.cyan}>?</span
        >{' '}{/if}<span
        data-part="prompt"
        style:color={r.cyan}
        style:font-weight="700"
        ><svg
            class="mr-[3px] inline-block align-[-1px]"
            width="7"
            height="9"
            viewBox="0 0 7 9"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            aria-hidden="true"><path d="M1.2 1l4 3.5-4 3.5" /></svg
        ></span
    >{' '}
{/snippet}

<!-- A static sample. The text is fixed and every color comes from previewRoles. -->
<div
    class="border-border box-border h-[330px] overflow-hidden border"
    role="img"
    aria-label="Terminal sample"
    data-preview-sample="terminal"
    data-part="sample"
>
    <div
        class="box-border h-full overflow-hidden border-2 p-2 font-mono text-[12px] leading-4"
        style:background-color={r.bg}
        style:color={r.fg}
        style:border-color={r.accent}
        style:font-variant-ligatures="none"
        style:font-feature-settings="'liga' 0, 'calt' 0"
        data-part="window"
        data-sample-window
        aria-hidden="true"
    >
        {#each TERMINAL_ROWS as row, i (i)}
            {#if row.kind === 'cells'}
                <div class="flex h-4 overflow-hidden" data-part="term-row">
                    {#each palette.slice(0, 16) as c, n (n)}
                        <span
                            class="h-4 w-[14px] shrink-0"
                            style:background-color={c}
                            data-part="color-cell"
                        ></span>
                    {/each}
                </div>
            {:else}
                <div
                    class="h-4 overflow-hidden whitespace-pre"
                    data-part="term-row"
                >
                    {#if row.kind === 'prompt'}
                        {@render prompt(row.dirty)}{row.cmd}
                    {:else if row.kind === 'cursor'}
                        {@render prompt(row.dirty)}<span
                            style:background-color={r.bright_fg}
                            data-part="cursor">&nbsp;</span
                        >
                    {:else if row.kind === 'text'}
                        {#each row.segs as seg, n (n)}<span
                                style:color={seg.role ? r[seg.role] : undefined}
                                style:font-style={seg.italic
                                    ? 'italic'
                                    : undefined}
                                style:font-weight={seg.bold ? '700' : undefined}
                                >{seg.text}</span
                            >{/each}
                    {/if}
                </div>
            {/if}
        {/each}
    </div>
</div>
