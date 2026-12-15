<script lang="ts">
    import {
        getExtendedColors,
        getLightMode,
        getPalette,
    } from '$lib/stores/theme.svelte';
    import {previewRoles} from '$lib/utils/preview-roles';
    import {TERMINAL_ROWS} from '$lib/constants/preview-samples';
    import TermRows from './TermRows.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let palette = $derived(getPalette());
    let r = $derived(
        previewRoles(palette, getExtendedColors(), getLightMode())
    );
</script>

<!-- A static sample. The text is fixed and every color comes from previewRoles. -->
<div
    class="border-border @container box-border h-[330px] overflow-hidden border"
    role="img"
    aria-label={t('Terminal sample')}
    dir="ltr"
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
        <TermRows rows={TERMINAL_ROWS} {r} {palette} rowHeight={16} />
    </div>
</div>
