<script lang="ts">
    import {N_, t} from '$lib/i18n/i18n.svelte';

    // Row of crop ratio buttons. It shows in the Crop tab and below the
    // canvas, and both places use this component.
    const CROP_RATIOS = [
        {label: N_('Free'), ratio: 0},
        {label: '1:1', ratio: 1},
        {label: '16:9', ratio: 16 / 9},
        {label: '21:9', ratio: 21 / 9},
        {label: '4:3', ratio: 4 / 3},
        {label: '3:2', ratio: 3 / 2},
        {label: '9:16', ratio: 9 / 16},
        {label: '3:4', ratio: 3 / 4},
        {label: '2:3', ratio: 2 / 3},
    ];

    let {
        ratio,
        monitor = null,
        onselect,
        class: className = '',
    }: {
        ratio: number;
        // The detected screen size. The button does not show without it.
        monitor?: {width: number; height: number} | null;
        onselect: (ratio: number) => void;
        class?: string;
    } = $props();

    const same = (a: number, b: number) => Math.abs(a - b) < 1e-6;
    const chip = (active: boolean) =>
        `h-6 border px-2 font-mono text-[10px] font-semibold transition-colors ${
            active
                ? 'border-accent text-accent bg-accent-muted'
                : 'border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'
        }`;
</script>

<div
    class="flex flex-wrap items-center gap-1.5 {className}"
    role="group"
    aria-label={t('Crop ratio')}
>
    {#each CROP_RATIOS as preset}
        <button
            type="button"
            class={chip(same(ratio, preset.ratio))}
            aria-pressed={same(ratio, preset.ratio)}
            onclick={() => onselect(preset.ratio)}
            >{preset.ratio === 0 ? t(preset.label) : preset.label}</button
        >
    {/each}
    {#if monitor}
        {@const monitorRatio = monitor.width / monitor.height}
        <button
            type="button"
            class="{chip(same(ratio, monitorRatio))} ms-auto"
            aria-pressed={same(ratio, monitorRatio)}
            onclick={() => onselect(monitorRatio)}
            >{t('Match my monitor · {width} × {height}', {
                width: String(monitor.width),
                height: String(monitor.height),
            })}</button
        >
    {/if}
</div>
