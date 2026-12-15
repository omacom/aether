<script lang="ts">
    // Match the editor: normal colors above their bright counterparts.
    let {
        colors,
        class: className = 'h-2 w-full',
    }: {colors?: string[] | null; class?: string} = $props();

    let segments = $derived(colors?.slice(0, 16) ?? []);
</script>

<span
    class="bg-bg-elevated grid grid-cols-8 {segments.length > 8
        ? 'grid-rows-2'
        : ''} {className}"
    data-palette-strip
    dir="ltr"
    data-ready={segments.length > 0}
    aria-hidden="true"
>
    {#each segments as color, i (i)}
        <span class="min-w-0" style:background-color={color} data-strip-segment
        ></span>
    {/each}
</span>
