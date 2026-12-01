<script lang="ts">
    import {getPalette} from '$lib/stores/theme.svelte';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import {countPassingAA} from '$lib/utils/color';
    import {initOmarchyCapabilities} from '$lib/stores/omarchy.svelte';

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
        {aaCount} of 7 text colors pass AA
    </span>
    {#if overrideCount > 0}
        <span title="Active per-app template overrides"
            >{overrideCount} app override{overrideCount === 1 ? '' : 's'}</span
        >
    {/if}
    <span class="flex-1"></span>
    <span class="font-mono" title="Aether version">v{__APP_VERSION__}</span>
</footer>
