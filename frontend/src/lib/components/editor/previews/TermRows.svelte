<script lang="ts">
    import type {TermRow} from '$lib/constants/preview-samples';
    import type {PreviewRoles} from '$lib/utils/preview-roles';
    import Segs from './Segs.svelte';

    // The rows of a terminal window. The Terminal tab and the Desktop tab
    // share them. The row height follows the font size of the window.
    let {
        rows,
        r,
        palette,
        rowHeight,
    }: {
        rows: TermRow[];
        r: PreviewRoles;
        palette: string[];
        rowHeight: number;
    } = $props();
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

{#each rows as row, i (i)}
    {#if row.kind === 'cells'}
        <div
            class="flex overflow-hidden"
            style:height="{rowHeight}px"
            data-part="term-row"
        >
            {#each palette.slice(0, 16) as c, n (n)}
                <span
                    class="w-[14px] shrink-0"
                    style:height="{rowHeight}px"
                    style:background-color={c}
                    data-part="color-cell"
                ></span>
            {/each}
        </div>
    {:else}
        <div
            class="overflow-hidden whitespace-pre"
            style:height="{rowHeight}px"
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
                <Segs segs={row.segs} {r} />
            {/if}
        </div>
    {/if}
{/each}
