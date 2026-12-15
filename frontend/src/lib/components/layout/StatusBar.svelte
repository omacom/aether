<script lang="ts">
    import {getPalette} from '$lib/stores/theme.svelte';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import {countPassingAA} from '$lib/utils/color';
    import {initOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
    import {tn, t} from '$lib/i18n/i18n.svelte';

    void initOmarchyCapabilities();

    let aaCount = $derived(countPassingAA(getPalette()));
    let overrideCount = $derived(
        Object.values(getNativeAppOverrides()).reduce(
            (sum, o) => sum + Object.keys(o).length,
            0
        )
    );
</script>

<footer
    class="bg-bg-secondary border-border text-fg-secondary flex min-h-[30px] shrink-0 flex-wrap items-center gap-x-4 gap-y-1 border-t px-4 py-1 text-[11.5px] leading-[1.4]"
>
    <span class="flex items-center gap-1.5">
        <span
            class="h-1.5 w-1.5 {aaCount === 7 ? 'bg-success' : 'bg-warning'}"
            aria-hidden="true"
        ></span>
        {tn(
            '{count} of {total} text colors passes AA',
            '{count} of {total} text colors pass AA',
            aaCount,
            {total: 7}
        )}
    </span>
    {#if overrideCount > 0}
        <span title={t('Active per-app template overrides')}
            >{tn(
                '{count} app override',
                '{count} app overrides',
                overrideCount
            )}</span
        >
    {/if}
    <span class="flex-1"></span>
    <span class="font-mono" title={t('Aether version')} dir="ltr"
        >v{__APP_VERSION__}</span
    >
</footer>
