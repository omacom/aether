<script lang="ts">
    import {
        getExtendedColors,
        getLightMode,
        getPalette,
    } from '$lib/stores/theme.svelte';
    import {previewRoles} from '$lib/utils/preview-roles';
    import {
        CODE_ROWS,
        CURSOR_ROW,
        NVIM_STATUS as status,
    } from '$lib/constants/preview-samples';

    let r = $derived(
        previewRoles(getPalette(), getExtendedColors(), getLightMode())
    );
</script>

<!-- A static sample. The text is fixed and every color comes from previewRoles. -->
<div
    class="border-border box-border h-[330px] overflow-hidden border"
    role="img"
    aria-label="Neovim sample"
    data-preview-sample="neovim"
    data-part="sample"
>
    <div
        class="box-border flex h-full flex-col overflow-hidden border-2 p-2 font-mono text-[12px] leading-4"
        style:background-color={r.bg}
        style:color={r.fg}
        style:border-color={r.accent}
        style:font-variant-ligatures="none"
        style:font-feature-settings="'liga' 0, 'calt' 0"
        data-part="window"
        data-sample-window
        aria-hidden="true"
    >
        <div class="min-h-0 flex-1 overflow-hidden">
            {#each CODE_ROWS as row, i (i)}
                {@const cursor = i === CURSOR_ROW}
                {@const bg = cursor ? r.cursorline : undefined}
                <div
                    class="flex h-4 overflow-hidden whitespace-pre"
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
                        class="w-6 shrink-0 pr-2 text-right"
                        style:color={cursor ? r.orange : r.muted}
                        style:font-weight={cursor ? '700' : undefined}
                        data-part="line-nr">{i + 1}</span
                    >
                    <span
                        class="min-w-0 flex-1"
                        style:background-color={bg}
                        data-part="code-row"
                        >{#each row.segs as seg, n (n)}<span
                                style:color={seg.role ? r[seg.role] : undefined}
                                style:font-style={seg.italic
                                    ? 'italic'
                                    : undefined}
                                style:font-weight={seg.bold ? '700' : undefined}
                                >{seg.text}</span
                            >{/each}</span
                    >
                </div>
            {/each}
        </div>
        <div
            class="flex h-4 items-center whitespace-pre"
            style:background-color={r.bg}
            data-part="statusline"
        >
            <span
                class="flex h-4 items-center px-2 font-bold"
                style:background-color={r.blue}
                style:color={r.bg}>{status.mode}</span
            >
            <span class="flex items-center gap-1 px-2" style:color={r.fg}
                ><svg
                    width="10"
                    height="10"
                    viewBox="0 0 16 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.4"
                    aria-hidden="true"
                    ><circle cx="4" cy="3" r="1.6" /><circle
                        cx="4"
                        cy="13"
                        r="1.6"
                    /><circle cx="12" cy="6" r="1.6" /><path
                        d="M4 4.6v6.8M12 7.6c0 3-8 1-8 3.8"
                    /></svg
                >{status.branch}</span
            >
            <span style:color={r.fg}>{status.file}</span>
            <span class="flex-1"></span>
            <span class="px-2"
                ><span style:color={r.green}>{status.diff.added}</span
                >{' '}<span style:color={r.orange}>{status.diff.changed}</span
                >{' '}<span style:color={r.bright_red}
                    >{status.diff.removed}</span
                ></span
            >
            <span class="px-2" style:color={r.fg}>{status.progress}</span>
            <span
                class="flex h-4 items-center px-2 font-bold"
                style:background-color={r.blue}
                style:color={r.bg}>{status.position}</span
            >
        </div>
        <div
            class="h-4 overflow-hidden whitespace-pre"
            style:color={r.dark_fg}
            data-part="cmdline"
        >
            {status.cmdline}
        </div>
    </div>
</div>
