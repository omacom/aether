<script lang="ts">
    import {getPalette} from '$lib/stores/theme.svelte';

    let p = $derived(getPalette());
</script>

<!-- A static sample. The text is fixed and the colors follow the palette. -->
<div
    class="border-border box-border h-[330px] overflow-hidden border px-[18px] py-4 font-mono text-[12.5px] leading-[1.7]"
    style:background-color={p[0]}
    style:color={p[7]}
    data-preview-sample="terminal"
    data-sample-window
>
    <div>
        <span style:color={p[4]}>~/code/aether</span>
        <span style:color={p[5]}>main</span>
    </div>
    <div><span style:color={p[2]}>❯</span> ls</div>
    <div>
        <span class="font-semibold" style:color={p[4]}>frontend/</span>
        <span class="font-semibold" style:color={p[4]}>internal/</span>
        <span style:color={p[3]}>app.go</span>
        <span style:color={p[3]}>main.go</span>
        <span style:color={p[5]}>icon.png</span> README.md
    </div>
    <div>
        <span style:color={p[2]}>❯</span> aether --extract-palette wall.jpg
    </div>
    <div class="flex gap-1 py-1">
        {#each p.slice(0, 8) as c}
            <span class="h-4 w-7" style:background-color={c}></span>
        {/each}
    </div>
    <div class="flex gap-1 pb-1">
        {#each p.slice(8, 16) as c}
            <span class="h-4 w-7" style:background-color={c}></span>
        {/each}
    </div>
    <div>
        <span style:color={p[3]}>warning:</span> color8 vs background is 2.4:1
    </div>
    <div>
        <span style:color={p[1]}>error:</span> template
        <span style:color={p[6]}>"zed.json"</span> missing key
        <span style:color={p[2]}>"accent"</span>
    </div>
    <div>
        <span style:color={p[2]}>❯</span>
        <span style:background-color={p[7]}>&nbsp;</span>
    </div>
</div>
