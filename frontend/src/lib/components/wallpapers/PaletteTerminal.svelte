<script lang="ts">
    // A static 3-line sample in the colors of the preview palette.
    let {colors}: {colors: string[]} = $props();
</script>

<div
    class="border-border border px-[14px] py-3 font-mono text-[11.5px] leading-[1.7]"
    style:background-color={colors[0]}
    style:color={colors[7]}
    dir="ltr"
    data-palette-terminal
>
    <div>
        <span style:color={colors[4]} data-term="path">~/pictures</span>
        <span style:color={colors[2]} data-term="prompt">❯</span> aether apply
    </div>
    <div>
        <span style:color={colors[2]} data-term="check">✓</span> hyprland
        <span style:color={colors[2]} data-term="check">✓</span> waybar
        <span style:color={colors[2]} data-term="check">✓</span> kitty
    </div>
    <div>
        <span style:color={colors[3]} data-term="warn">!</span> 1 override kept
        <span style:color={colors[5]} data-term="branch">main</span>
    </div>
</div>
