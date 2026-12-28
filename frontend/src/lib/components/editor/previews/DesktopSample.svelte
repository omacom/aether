<script lang="ts">
    import {
        getExtendedColors,
        getLightMode,
        getPalette,
        getWallpaperPath,
        getBlurredWallpaperPath,
    } from '$lib/stores/theme.svelte';
    import {getCachedFullImage} from '$lib/stores/imagecache.svelte';
    import {previewRoles} from '$lib/utils/preview-roles';
    import {
        drawnLook,
        gradientPalette,
        ringBackground,
        seeThrough,
    } from '$lib/constants/theme-settings';
    import {
        blurredBackground,
        blurredCopy,
        sampleSize,
    } from '$lib/utils/preview-blur.svelte';
    import type {LookValues} from '$lib/types/themeToml';
    import {
        BTOP_METERS,
        BTOP_PROC,
        CPU_BARS,
        DESKTOP_CODE_ROWS,
        DESKTOP_CURSOR_ROW,
        DESKTOP_NVIM_STATUS as status,
        DESKTOP_TERMINAL_ROWS,
    } from '$lib/constants/preview-samples';
    import Segs from './Segs.svelte';
    import TermRows from './TermRows.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let {
        look,
        terminalBlur = false,
        fill = false,
    }: {
        // The window settings of the shown palette. Without it the sample is
        // the plain one.
        look?: LookValues;
        terminalBlur?: boolean;
        // Take the height of the parent.
        fill?: boolean;
    } = $props();

    // Omarchy does not use a theme color for the inactive window border.
    const INACTIVE_BORDER = 'rgba(89, 89, 89, 0.667)';
    // The area behind the windows with no wallpaper image.
    const NO_WALLPAPER = '#000000';
    const WORKSPACES = [1, 2, 3, 4, 5];

    let palette = $derived(getPalette());
    let r = $derived(
        previewRoles(palette, getExtendedColors(), getLightMode())
    );
    let wallpaper = $derived(getBlurredWallpaperPath() || getWallpaperPath());
    // The Windows view and the hidden Colors view draw a sample at once.
    let cpuGradient = $derived(
        fill ? 'btop-cpu-gradient-fill' : 'btop-cpu-gradient'
    );
    let image = $derived(wallpaper ? getCachedFullImage(wallpaper) : undefined);

    let drawn = $derived(look && drawnLook(look, terminalBlur));
    let names = $derived(
        gradientPalette(palette, getExtendedColors(), getLightMode())
    );
    let windowBg = $derived(drawn ? seeThrough(r.bg, drawn.opacity) : r.bg);
    let size = $state.raw({width: 0, height: 0});
    // Window 1 fills the left half; windows 2 and 3 share the right half.
    let origins = $derived.by(() => {
        if (!drawn) return [];
        const [top, right, bottom, left] = drawn.gapsOut;
        const width = (size.width - left - right - drawn.gapsIn) / 2;
        const height = (size.height - 24 - top - bottom - drawn.gapsIn) / 2;
        const x = left + width + drawn.gapsIn;
        const y = 24 + top;
        return [
            {x: left, y},
            {x, y},
            {x, y: y + height + drawn.gapsIn},
        ];
    });
    let copy = $derived(
        drawn?.blur && drawn.opacity < 1 && image && size.width
            ? blurredCopy(image, drawn.blur, size.width)
            : undefined
    );
    let glass = $derived(
        copy
            ? origins.map(origin =>
                  blurredBackground(copy, windowBg, size, origin.x, origin.y)
              )
            : []
    );
    let radius = $derived(drawn ? `${drawn.rounding}px` : undefined);
    let innerGap = $derived(drawn ? `${drawn.gapsIn}px` : undefined);
    const move =
        'transition-[top,right,bottom,left,gap,border-width,padding,border-radius,box-shadow,background-color] duration-[120ms] ease-out motion-reduce:transition-none';
</script>

<!-- A window and its border. Without a look the wrapper takes no box. With
     one, the border is a masked ring, so a gradient follows the corners and
     does not show through a see-through window. -->
{#snippet frame(active: boolean, window: import('svelte').Snippet)}
    <div
        class={drawn ? `relative flex min-h-0 min-w-0 ${move}` : 'contents'}
        style:--preview-radius={radius}
        style:box-shadow={drawn?.shadow
            ? `0 0 ${drawn.shadow}px ${drawn.shadow / 4}px rgba(0, 0, 0, 0.65)`
            : undefined}
        data-part="frame"
    >
        {@render window()}
        {#if drawn && drawn.border > 0}
            <div
                class="pointer-events-none absolute inset-0 ring {move}"
                style:padding="{drawn.border}px"
                style:background={ringBackground(
                    active ? drawn.active : drawn.inactive,
                    names
                )}
                style:--preview-radius={radius}
                data-part="ring"
            ></div>
        {/if}
    </div>
{/snippet}

<!-- A static sample. The text is fixed and every color comes from
     previewRoles. The font sizes shrink when the sample is narrow. Windows 1
     and 2 use the same font size. The longest row of window 1 and of window 3
     fits. The longest row of window 2 clips at the window edge, as in a real
     window. The row heights do not change. -->
<div
    class="border-border @container relative box-border overflow-hidden border font-mono {fill
        ? 'h-full'
        : 'h-[330px]'}"
    {@attach sampleSize(next => (size = next))}
    role="img"
    aria-label={t('Desktop sample')}
    dir="ltr"
    data-preview-sample="desktop"
    data-part="sample"
    style:font-variant-ligatures="none"
    style:font-feature-settings="'liga' 0, 'calt' 0"
>
    <div
        class="absolute inset-0 bg-cover bg-center"
        style:background-color={NO_WALLPAPER}
        style:background-image={image ? `url("${image}")` : undefined}
        data-part="wallpaper"
        aria-hidden="true"
    ></div>

    <div
        class="absolute inset-x-0 top-0 grid h-6 grid-cols-[1fr_auto_1fr] items-center text-[11px]"
        style:background-color={r.bg}
        style:color={r.fg}
        data-part="bar"
        aria-hidden="true"
    >
        <div class="flex h-6 items-center">
            <span class="flex h-6 w-[26px] items-center justify-center"
                ><svg
                    width="12"
                    height="12"
                    viewBox="0 0 12 12"
                    aria-hidden="true"
                    ><path
                        d="M3 1h6v1h1v8H9v1H3v-1H2V2h1z"
                        fill="currentColor"
                    /><path d="M4 3h4v6H4z" fill={r.bg} /></svg
                ></span
            >
            <div class="ml-0.5 flex gap-0.5">
                {#each WORKSPACES as n (n)}
                    <span
                        class="flex h-6 w-5 items-center justify-center"
                        style:opacity={n <= 2 ? 1 : 0.5}
                        data-part="workspace"
                        >{#if n === 1}<svg
                                width="12"
                                height="12"
                                viewBox="0 0 16 16"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="1.4"
                                aria-hidden="true"
                                ><rect
                                    x="2"
                                    y="2"
                                    width="12"
                                    height="12"
                                /><path d="M8 2v12M8 8h6" /></svg
                            >{:else}{n}{/if}</span
                    >
                {/each}
            </div>
        </div>
        <div class="whitespace-pre" data-part="clock">Sunday 10:24</div>
        <div class="flex h-6 items-center justify-end">
            <span
                class="flex h-6 w-[22px] items-center justify-center"
                data-part="bar-icon"
                ><svg
                    width="13"
                    height="13"
                    viewBox="0 0 16 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.4"
                    stroke-linecap="square"
                    aria-hidden="true"
                    ><path d="M4 5l8 6-4 3.5V1.5L12 5 4 11" /></svg
                ></span
            >
            <span
                class="flex h-6 w-[22px] items-center justify-center"
                data-part="bar-icon"
                ><svg
                    width="13"
                    height="13"
                    viewBox="0 0 16 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.4"
                    stroke-linecap="round"
                    aria-hidden="true"
                    ><path
                        d="M2 6.5a8 8 0 0112 0M4.2 9a5 5 0 017.6 0M6.4 11.4a2 2 0 013.2 0"
                    /><circle
                        cx="8"
                        cy="13.4"
                        r=".8"
                        fill="currentColor"
                        stroke="none"
                    /></svg
                ></span
            >
            <span
                class="flex h-6 w-[22px] items-center justify-center"
                data-part="bar-icon"
                ><svg
                    width="13"
                    height="13"
                    viewBox="0 0 16 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.4"
                    stroke-linecap="square"
                    aria-hidden="true"
                    ><path d="M2 6h3l4-3v10l-4-3H2z" /><path
                        d="M11.5 5.5a3.5 3.5 0 010 5"
                        stroke-linecap="round"
                    /></svg
                ></span
            >
            <span
                class="flex h-6 w-[22px] items-center justify-center"
                data-part="bar-icon"
                ><svg
                    width="14"
                    height="13"
                    viewBox="0 0 16 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.4"
                    stroke-linecap="square"
                    aria-hidden="true"
                    ><rect x="1.5" y="4.5" width="11" height="7" /><path
                        d="M14 7v2"
                    /><rect
                        x="3"
                        y="6"
                        width="7"
                        height="4"
                        fill="currentColor"
                        stroke="none"
                    /></svg
                ></span
            >
            <span class="w-1"></span>
        </div>
    </div>

    <div
        class="absolute inset-x-2 bottom-2 top-8 grid grid-cols-2 gap-1 {drawn
            ? move
            : ''}"
        style:top={drawn ? `${24 + drawn.gapsOut[0]}px` : undefined}
        style:right={drawn ? `${drawn.gapsOut[1]}px` : undefined}
        style:bottom={drawn ? `${drawn.gapsOut[2]}px` : undefined}
        style:left={drawn ? `${drawn.gapsOut[3]}px` : undefined}
        style:gap={innerGap}
        data-part="tiles"
        aria-hidden="true"
    >
        <!-- Window 1: the terminal. 36 characters is the longest row. -->
        {@render frame(true, window0)}
        {#snippet window0()}
            <div
                class="box-border min-h-0 overflow-hidden border-2 p-2 leading-[15px] {drawn
                    ? `min-w-0 flex-1 bg-clip-padding ${move}`
                    : ''}"
                style:background-color={copy ? undefined : windowBg}
                style:border-width={drawn && `${drawn.border}px`}
                style:--preview-radius={radius}
                style:background-image={glass[0]?.image}
                style:background-size={glass[0]?.size}
                style:background-position={glass[0]?.position}
                style:background-origin={glass[0] && 'border-box'}
                style:color={r.fg}
                style:border-color={drawn ? 'transparent' : r.accent}
                style:font-size="min(11px, calc((50cqw - 30px) / 22))"
                data-part="window"
            >
                <TermRows
                    rows={DESKTOP_TERMINAL_ROWS}
                    {r}
                    {palette}
                    rowHeight={15}
                />
            </div>
        {/snippet}

        <div
            class="grid min-h-0 grid-rows-2 gap-1 {drawn ? move : ''}"
            style:gap={innerGap}
        >
            <!-- Window 2: Neovim. 43 characters is the longest row, and it clips. -->
            {@render frame(false, window1)}
            {#snippet window1()}
                <div
                    class="relative box-border min-h-0 overflow-hidden border-2 p-2 {drawn
                        ? `min-w-0 flex-1 bg-clip-padding ${move}`
                        : ''}"
                    style:background-color={copy ? undefined : windowBg}
                    style:border-width={drawn && `${drawn.border}px`}
                    style:--preview-radius={radius}
                    style:background-image={glass[1]?.image}
                    style:background-size={glass[1]?.size}
                    style:background-position={glass[1]?.position}
                    style:background-origin={glass[1] && 'border-box'}
                    style:color={r.fg}
                    style:border-color={drawn ? 'transparent' : INACTIVE_BORDER}
                    style:font-size="min(11px, calc((50cqw - 30px) / 22))"
                    data-part="window"
                >
                    {#each DESKTOP_CODE_ROWS as row, i (i)}
                        {@const cursor = i === DESKTOP_CURSOR_ROW}
                        {@const bg = cursor ? r.cursorline : undefined}
                        <div
                            class="flex h-[14px] overflow-hidden whitespace-pre leading-[14px]"
                            style:background-color={bg}
                        >
                            <span class="relative w-2 shrink-0"
                                >{#if row.sign}<i
                                        class="absolute bottom-0 left-px top-0 w-0.5"
                                        style:background-color={row.sign ===
                                        'add'
                                            ? r.green
                                            : r.orange}
                                    ></i>{/if}</span
                            >
                            <span
                                class="w-5 shrink-0 pr-2 text-right"
                                style:color={cursor ? r.orange : r.muted}
                                style:font-weight={cursor ? '700' : undefined}
                                >{i + 1}</span
                            >
                            <span
                                class="min-w-0 flex-1"
                                style:background-color={bg}
                                data-part="code-row"
                                ><Segs segs={row.segs} {r} /></span
                            >
                        </div>
                    {/each}
                    <div
                        class="absolute inset-x-2 bottom-[6px] flex h-[14px] items-center whitespace-pre leading-[14px]"
                        style:background-color={fill ? r.bg : undefined}
                        data-part="statusline"
                    >
                        <span
                            class="flex h-[14px] items-center px-1.5 font-bold"
                            style:background-color={r.blue}
                            style:color={r.bg}>{status.mode}</span
                        >
                        <span class="px-2" style:color={r.fg}
                            >{status.file}</span
                        >
                        <span class="flex-1"></span>
                        <span
                            class="flex h-[14px] items-center px-1.5 font-bold"
                            style:background-color={r.blue}
                            style:color={r.bg}>{status.position}</span
                        >
                    </div>
                </div>
            {/snippet}

            <!-- Window 3: btop. The boxes sit inside a window with no padding. -->
            {@render frame(false, window2)}
            {#snippet window2()}
                <div
                    class="relative box-border min-h-0 overflow-hidden border-2 {drawn
                        ? `min-w-0 flex-1 bg-clip-padding ${move}`
                        : ''}"
                    style:background-color={copy ? undefined : windowBg}
                    style:border-width={drawn && `${drawn.border}px`}
                    style:--preview-radius={radius}
                    style:background-image={glass[2]?.image}
                    style:background-size={glass[2]?.size}
                    style:background-position={glass[2]?.position}
                    style:background-origin={glass[2] && 'border-box'}
                    style:color={r.fg}
                    style:border-color={drawn ? 'transparent' : INACTIVE_BORDER}
                    style:font-size="min(10px, calc((25.75cqw - 21.2px) / 13.4))"
                    data-part="window"
                >
                    <div
                        class="absolute inset-x-0 top-2 h-14"
                        data-part="btop-frame"
                    >
                        <svg
                            class="absolute inset-0 h-full w-full"
                            aria-hidden="true"
                            ><rect
                                x=".5"
                                y=".5"
                                width="calc(100% - 1px)"
                                height="calc(100% - 1px)"
                                rx="4"
                                fill="none"
                                stroke={r.magenta}
                                stroke-width="1"
                                data-part="btop-box"
                            /></svg
                        >
                        <span
                            class="absolute -top-2 left-[9px] px-[3px] leading-[15px]"
                            style:background-color={r.bg}
                            style:color={r.fg}
                            ><i class="not-italic" style:color={r.accent}>1</i
                            >cpu</span
                        >
                        <div class="absolute inset-x-[7px] bottom-1 top-[9px]">
                            <svg
                                width="100%"
                                height="100%"
                                viewBox="0 0 100 20"
                                preserveAspectRatio="none"
                                aria-hidden="true"
                                ><defs
                                    ><linearGradient
                                        id={cpuGradient}
                                        x1="0"
                                        y1="1"
                                        x2="0"
                                        y2="0"
                                        ><stop
                                            offset="0"
                                            stop-color={r.cyan}
                                        /><stop
                                            offset=".5"
                                            stop-color={r.blue}
                                        /><stop
                                            offset="1"
                                            stop-color={r.magenta}
                                        /></linearGradient
                                    ></defs
                                ><g fill="url(#{cpuGradient})">
                                    {#each CPU_BARS as h, i (i)}
                                        <rect
                                            x={i}
                                            y={20 - h * 20}
                                            width=".8"
                                            height={h * 20}
                                        />
                                    {/each}
                                </g></svg
                            >
                        </div>
                    </div>

                    <div class="absolute bottom-0 left-0 top-[68px] w-[46%]">
                        <svg
                            class="absolute inset-0 h-full w-full"
                            aria-hidden="true"
                            ><rect
                                x=".5"
                                y=".5"
                                width="calc(100% - 1px)"
                                height="calc(100% - 1px)"
                                rx="4"
                                fill="none"
                                stroke={r.green}
                                stroke-width="1"
                                data-part="btop-box"
                            /></svg
                        >
                        <span
                            class="absolute -top-2 left-[9px] px-[3px] leading-[15px]"
                            style:background-color={r.bg}
                            style:color={r.fg}
                            ><i class="not-italic" style:color={r.accent}>2</i
                            >mem</span
                        >
                        <div class="absolute inset-x-[7px] bottom-0.5 top-2">
                            {#each BTOP_METERS as m (m.label)}
                                <div
                                    class="flex h-[13px] items-center gap-[5px]"
                                >
                                    <span
                                        class="w-[2.6em] shrink-0 leading-[13px]"
                                        >{m.label}</span
                                    >
                                    <span
                                        class="relative h-[5px] flex-1"
                                        style:background-color={r.selection}
                                        ><i
                                            class="absolute inset-y-0 left-0"
                                            style:width="{m.width}%"
                                            style:background="linear-gradient(90deg,
                                            {r[m.colors[0]]}, {r[m.colors[1]]}, {r[
                                                m.colors[2]
                                            ]})"
                                        ></i></span
                                    >
                                </div>
                            {/each}
                        </div>
                    </div>

                    <div
                        class="absolute bottom-0 left-[48.5%] right-0 top-[68px]"
                    >
                        <svg
                            class="absolute inset-0 h-full w-full"
                            aria-hidden="true"
                            ><rect
                                x=".5"
                                y=".5"
                                width="calc(100% - 1px)"
                                height="calc(100% - 1px)"
                                rx="4"
                                fill="none"
                                stroke={r.accent}
                                stroke-width="1"
                                data-part="btop-box"
                            /></svg
                        >
                        <span
                            class="absolute -top-2 left-[9px] px-[3px] leading-[15px]"
                            style:background-color={r.bg}
                            style:color={r.fg}
                            ><i class="not-italic" style:color={r.accent}>4</i
                            >proc</span
                        >
                        <div
                            class="absolute inset-x-0 bottom-0.5 top-2 leading-[13px]"
                        >
                            <div
                                class="h-[13px] overflow-hidden whitespace-pre px-[7px]"
                                style:color={r.fg}
                            >
                                {BTOP_PROC.header}
                            </div>
                            <div
                                class="h-[13px] overflow-hidden whitespace-pre px-[7px]"
                                style:background-color={r.selection}
                                style:color={r.accent}
                                data-part="btop-selected"
                            >
                                {BTOP_PROC.selected}
                            </div>
                            {#each BTOP_PROC.rows as row (row)}
                                <div
                                    class="h-[13px] overflow-hidden whitespace-pre px-[7px]"
                                    style:color={r.fg}
                                >
                                    {row}
                                </div>
                            {/each}
                        </div>
                    </div>
                </div>
            {/snippet}
        </div>
    </div>

    <div
        class="@max-[600px]:w-[190px] absolute right-[5px] top-[29px] box-border flex w-[210px] items-center gap-2 border-2 px-2.5 py-1.5"
        style:background-color={r.bg}
        style:color={r.fg}
        style:border-color={r.accent}
        style:font-family="'Inter Variable', 'Inter', system-ui, sans-serif"
        data-part="notification"
        aria-hidden="true"
    >
        <span class="flex" style:color={r.accent}
            ><svg
                width="14"
                height="14"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                stroke-width="1.4"
                stroke-linecap="square"
                aria-hidden="true"
                ><path
                    d="M8 1.5a6.5 6.5 0 100 13c1 0 1.4-.8 1-1.6-.5-1 .1-2 1.2-2H12a2.5 2.5 0 002.5-2.5C14.5 4.4 11.6 1.5 8 1.5z"
                /><circle
                    cx="5"
                    cy="7"
                    r=".9"
                    fill="currentColor"
                    stroke="none"
                /><circle
                    cx="8"
                    cy="4.8"
                    r=".9"
                    fill="currentColor"
                    stroke="none"
                /><circle
                    cx="11"
                    cy="7"
                    r=".9"
                    fill="currentColor"
                    stroke="none"
                /></svg
            ></span
        >
        <b
            class="text-[12px] font-bold leading-4"
            data-part="notification-title">Theme preview</b
        >
    </div>
</div>

<style>
    .ring {
        -webkit-mask:
            linear-gradient(#000 0 0) content-box,
            linear-gradient(#000 0 0);
        -webkit-mask-composite: xor;
        mask:
            linear-gradient(#000 0 0) content-box,
            linear-gradient(#000 0 0);
        mask-composite: exclude;
    }
</style>
