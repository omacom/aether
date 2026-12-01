<script lang="ts">
    // The strip under the image of a card. 7 segments, colors 0 to 6 of the
    // preview palette. With no result it shows 1 block in `bg-bg-elevated`.
    let {colors}: {colors?: string[] | null} = $props();

    let segments = $derived(colors?.slice(0, 7) ?? []);
</script>

<span
    class="bg-bg-elevated flex h-2 w-full"
    data-palette-strip
    data-ready={segments.length > 0}
    aria-hidden="true"
>
    {#each segments as color, i (i)}
        <span
            class="min-w-0 flex-1"
            style:background-color={color}
            data-strip-segment
        ></span>
    {/each}
</span>
