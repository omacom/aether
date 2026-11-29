<script lang="ts">
    import {getPalette, getWallpaperPath} from '$lib/stores/theme.svelte';
    import {getCachedFullImage} from '$lib/stores/imagecache.svelte';
    import {contrastInk, mixColors} from '$lib/utils/color';

    let p = $derived(getPalette());
    let wallpaper = $derived(getWallpaperPath());
    // The cached full image shows behind the windows. Without it, color 0
    // shows.
    let image = $derived(wallpaper ? getCachedFullImage(wallpaper) : undefined);
    let comment = $derived(mixColors(p[8], p[7], 0.38));
    let barBg = $derived(mixColors(p[0], '#000000', 0.05) + 'e8');
</script>

<!-- A static sample. The text is fixed and the colors follow the palette. -->
<div
    class="border-border relative h-[330px] overflow-hidden border bg-cover bg-center font-mono"
    style:background-color={p[0]}
    style:background-image={image ? `url("${image}")` : undefined}
    data-preview-sample="desktop"
>
    <div
        class="absolute inset-x-1.5 top-1.5 flex h-[26px] items-center justify-between px-2 text-[11px]"
        style:background-color={barBg}
        style:color={p[7]}
    >
        <div class="flex gap-0.5">
            <span
                class="px-2 py-0.5 font-semibold"
                style:background-color={p[4]}
                style:color={contrastInk(p[4])}
                data-workspace-active>1</span
            >
            <span class="px-2 py-0.5">2</span>
            <span class="px-2 py-0.5" style:color={comment}>3</span>
            <span class="px-2 py-0.5" style:color={comment}>4</span>
        </div>
        <span>Sun 29 Nov 10:24</span>
        <div class="flex gap-3.5">
            <span style:color={p[6]}>cpu 12%</span>
            <span style:color={p[5]}>mem 4.1G</span>
            <span style:color={p[3]}>vol 60%</span>
            <span style:color={p[2]}>bat 86%</span>
        </div>
    </div>
    <div
        class="absolute inset-x-1.5 bottom-1.5 top-10 grid grid-cols-2 gap-1.5"
    >
        <div
            class="overflow-hidden border-2 px-3 py-2.5 text-[11.5px] leading-[1.65]"
            style:background-color={p[0]}
            style:color={p[7]}
            style:border-color={p[4]}
            data-sample-window
        >
            <div>
                <span style:color={p[4]}>~/code/aether</span>
                <span style:color={p[5]}>main</span>
                <span style:color={p[2]}>✓</span>
            </div>
            <div><span style:color={p[2]}>❯</span> git status -s</div>
            <div>
                <span style:color={p[3]}> M</span> frontend/src/App.svelte
            </div>
            <div>
                <span style:color={p[2]}> A</span> internal/theme/preview.go
            </div>
            <div><span style:color={p[1]}> D</span> docs/old-sidebar.md</div>
            <div><span style:color={p[2]}>❯</span> go test ./internal/...</div>
            <div>
                <span style:color={p[2]}>ok </span> aether/internal/color
                <span style:color={comment}>0.21s</span>
            </div>
            <div>
                <span style:color={p[1]}>FAIL</span> aether/internal/theme
                <span style:color={comment}>0.48s</span>
            </div>
            <div>
                <span style:color={p[2]}>❯</span>
                <span style:background-color={p[7]}>&nbsp;</span>
            </div>
        </div>
        <div class="grid grid-rows-2 gap-1.5">
            <div
                class="overflow-hidden border-2 px-3 py-2.5 text-[11.5px] leading-[1.65]"
                style:background-color={p[0]}
                style:color={p[7]}
                style:border-color={p[8]}
            >
                <div style:color={comment}>// Apply writes every template</div>
                <div>
                    <span style:color={p[5]}>func</span> (a *App)
                    <span style:color={p[4]}>Apply</span>(p
                    <span style:color={p[6]}>Palette</span>)
                    <span style:color={p[6]}>error</span>
                    {'{'}
                </div>
                <div>
                    n := <span style:color={p[3]}>16</span>
                </div>
                <div>
                    <span style:color={p[5]}>return</span> a.<span
                        style:color={p[4]}>write</span
                    >(<span style:color={p[2]}>"hyprland"</span>, n)
                </div>
            </div>
            <div
                class="flex flex-col gap-[5px] overflow-hidden border-2 px-3 py-2.5 text-[11px] leading-[1.6]"
                style:background-color={p[0]}
                style:color={p[7]}
                style:border-color={p[8]}
            >
                <div class="flex justify-between" style:color={comment}>
                    <span>btop</span><span>8 cores</span>
                </div>
                {#each [{label: 'cpu', parts: [[p[2], 34], [p[3], 18]]}, {label: 'mem', parts: [[p[6], 52]]}, {label: 'gpu', parts: [[p[1], 71]]}] as row (row.label)}
                    <div class="flex items-center gap-2">
                        <span class="w-[30px]">{row.label}</span>
                        <span
                            class="flex h-1.5 flex-1"
                            style:background-color={p[8]}
                        >
                            {#each row.parts as [color, width]}
                                <span
                                    style:width="{width}%"
                                    style:background-color={color}
                                ></span>
                            {/each}
                        </span>
                    </div>
                {/each}
            </div>
        </div>
    </div>
    <div
        class="absolute right-3.5 top-11 w-[232px] border-2 px-3 py-2.5 text-[12px]"
        style:background-color={p[0]}
        style:color={p[7]}
        style:border-color={p[4]}
    >
        <div class="font-semibold">Theme applied</div>
        <div class="text-[11.5px]" style:color={comment}>
            18 apps updated · 0.4s
        </div>
    </div>
</div>
