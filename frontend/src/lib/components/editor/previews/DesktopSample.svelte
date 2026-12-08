<script lang="ts">
    import {
        getActiveWallpaper,
        getColors,
        getNativeColors,
    } from '$lib/stores/editor.svelte';
    import {getCachedImage, loadImage} from '$lib/stores/imagecache.svelte';
    import {ansi16, parseHyprBorder, previewRoles} from '$lib/utils/preview-roles';
    import {mixColors} from '$lib/utils/color';
    import {THEME_APPLIED} from '$lib/constants/messages';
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

    const NO_WALLPAPER = '#000000';
    const WORKSPACES = [1, 2, 3, 4, 5];

    let r = $derived(previewRoles(getColors()));
    let cells = $derived(ansi16(r));
    let native = $derived(getNativeColors());
    let active = $derived(
        parseHyprBorder(native.hyprland_active_border) ?? {
            css: r.accent,
            solid: r.accent,
            gradient: false,
        }
    );
    let inactive = $derived(
        parseHyprBorder(native.hyprland_inactive_border)?.css ??
            mixColors(r.dark_bg, r.fg, 0.18)
    );
    let wallpaper = $derived(getActiveWallpaper());
    let image = $derived(wallpaper ? getCachedImage(wallpaper) : undefined);

    $effect(() => {
        if (wallpaper) void loadImage(wallpaper);
    });
</script>

<div
    class="border-border @container relative box-border h-[330px] overflow-hidden border font-mono"
    role="img"
    aria-label="Desktop sample"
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
        style:background-color={r.darker_bg}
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
                    /><path d="M4 3h4v6H4z" fill={r.darker_bg} /></svg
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
        <div class="flex h-6 items-center justify-end" style:color={r.muted}>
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
        class="absolute inset-x-2 bottom-2 top-8 grid grid-cols-2 gap-1"
        aria-hidden="true"
    >
        <div
            class="box-border min-h-0 overflow-hidden p-[2px]"
            style:background={active.css}
            data-part="window-border"
            data-focused="true"
        >
            <div
                class="box-border h-full overflow-hidden p-2 leading-[15px]"
                style:background-color={r.bg}
                style:color={r.fg}
                style:font-size="min(11px, calc((50cqw - 30px) / 22))"
                data-part="window"
                data-surface="background"
            >
                <TermRows
                    rows={DESKTOP_TERMINAL_ROWS}
                    {r}
                    {cells}
                    rowHeight={15}
                />
            </div>
        </div>

        <div class="grid min-h-0 grid-rows-2 gap-1">
            <div
                class="relative box-border min-h-0 overflow-hidden border-2 p-2"
                style:background-color={r.dark_bg}
                style:color={r.fg}
                style:border-color={inactive}
                data-surface="dark_background"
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
                                    style:background-color={row.sign === 'add'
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
                    data-part="statusline"
                >
                    <span
                        class="flex h-[14px] items-center px-1.5 font-bold"
                        style:background-color={r.blue}
                        style:color={r.bg}>{status.mode}</span
                    >
                    <span class="px-2" style:color={r.fg}>{status.file}</span>
                    <span class="flex-1"></span>
                    <span
                        class="flex h-[14px] items-center px-1.5 font-bold"
                        style:background-color={r.blue}
                        style:color={r.bg}>{status.position}</span
                    >
                </div>
            </div>

            <div
                class="relative box-border min-h-0 overflow-hidden border-2"
                style:background-color={r.dark_bg}
                style:color={r.fg}
                style:border-color={inactive}
                data-surface="dark_background"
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
                        style:background-color={r.dark_bg}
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
                                    id="btop-cpu-gradient"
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
                            ><g fill="url(#btop-cpu-gradient)">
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
                        style:background-color={r.dark_bg}
                        style:color={r.fg}
                        ><i class="not-italic" style:color={r.accent}>2</i
                        >mem</span
                    >
                    <div class="absolute inset-x-[7px] bottom-0.5 top-2">
                        {#each BTOP_METERS as m (m.label)}
                            <div class="flex h-[13px] items-center gap-[5px]">
                                <span class="w-[2.6em] shrink-0 leading-[13px]"
                                    >{m.label}</span
                                >
                                <span
                                    class="relative h-[5px] flex-1"
                                    style:background-color={r.selection}
                                    ><i
                                        class="absolute inset-y-0 left-0"
                                        style:width="{m.width}%"
                                        style:background="linear-gradient(90deg, {r[
                                            m.colors[0]
                                        ]}, {r[m.colors[1]]}, {r[m.colors[2]]})"
                                    ></i></span
                                >
                            </div>
                        {/each}
                    </div>
                </div>

                <div class="absolute bottom-0 left-[48.5%] right-0 top-[68px]">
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
                        style:background-color={r.dark_bg}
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
        </div>
    </div>

    <div
        class="@max-[600px]:w-[190px] absolute right-[5px] top-[29px] box-border flex w-[210px] items-center gap-2 border-2 px-2.5 py-1.5"
        style:background-color={r.lighter_bg}
        style:color={r.fg}
        style:border-color={r.accent}
        data-surface="lighter_background"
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
            data-part="notification-title">{THEME_APPLIED}</b
        >
    </div>
</div>
