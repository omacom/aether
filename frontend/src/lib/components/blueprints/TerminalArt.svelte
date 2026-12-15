<script lang="ts">
    // A terminal window sample in the colors of a theme. It sits at the bottom
    // of the card art. The top offset leaves room for a wallpaper above it.
    let {
        colors,
        slug,
        topOffset = 40,
    }: {colors: string[]; slug: string; topOffset?: number} = $props();

    let comment = $derived(
        `color-mix(in srgb, ${colors[8]} 60%, ${colors[7]} 40%)`
    );
</script>

<div
    class="absolute bottom-3.5 left-3.5 right-3.5 overflow-hidden border-2 px-2.5 py-2 font-mono text-[10.5px] leading-[1.65]"
    style:top="{topOffset}px"
    style:background-color={colors[0]}
    style:border-color={colors[4]}
    style:color={colors[7]}
    aria-hidden="true"
    dir="ltr"
    data-terminal-art
>
    <div class="whitespace-nowrap">
        <span style:color={colors[4]}>~/dotfiles</span>
        <span style:color={colors[5]}>main</span>
        <span style:color={colors[2]}>❯</span> nvim
    </div>
    <div class="whitespace-nowrap">
        <span style:color={colors[5]}>local</span> theme =
        <span style:color={colors[2]}>"{slug}"</span>
        <span style:color={comment}>-- 16 colors</span>
    </div>
    <div class="whitespace-nowrap">
        <span style:color={colors[1]}>E</span>
        <span style:color={colors[3]}>W</span>
        <span style:color={colors[6]}>I</span>
        <span style:color={comment}>3 problems</span>
    </div>
</div>
