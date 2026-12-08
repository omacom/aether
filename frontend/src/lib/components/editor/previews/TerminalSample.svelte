<script lang="ts">
    import {getColors} from '$lib/stores/editor.svelte';
    import {ansi16, previewRoles} from '$lib/utils/preview-roles';
    import {TERMINAL_ROWS} from '$lib/constants/preview-samples';
    import TermRows from './TermRows.svelte';

    let r = $derived(previewRoles(getColors()));
    let cells = $derived(ansi16(r));
</script>

<div
    class="border-border @container box-border h-[330px] overflow-hidden border"
    role="img"
    aria-label="Terminal sample"
    data-preview-sample="terminal"
    data-part="sample"
>
    <div
        class="box-border h-full overflow-hidden border-2 p-2 font-mono leading-4"
        style:background-color={r.bg}
        style:color={r.fg}
        style:border-color={r.accent}
        style:font-size="min(12px, calc((100cqw - 20px) / 41.6))"
        style:font-variant-ligatures="none"
        style:font-feature-settings="'liga' 0, 'calt' 0"
        data-part="window"
        data-sample-window
        aria-hidden="true"
    >
        <TermRows rows={TERMINAL_ROWS} {r} {cells} rowHeight={16} />
    </div>
</div>
