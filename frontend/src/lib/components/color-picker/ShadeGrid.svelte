<script lang="ts">
    import {hslToHex} from '$lib/utils/color';
    import {t} from '$lib/i18n/i18n.svelte';

    // One row of shades: the current hue and saturation at 9 lightness
    // steps from 8 to 92. The shade nearest to the current lightness gets a ring.
    let {
        hue,
        saturation,
        lightness,
        disabled = false,
        onselect,
    }: {
        hue: number;
        saturation: number;
        lightness: number;
        disabled?: boolean;
        onselect: (color: string) => void;
    } = $props();

    const STEPS = 9;
    const L_MIN = 8;
    const L_MAX = 92;
    const L_STEP = (L_MAX - L_MIN) / (STEPS - 1);

    let shades = $derived(
        Array.from({length: STEPS}, (_, i) => {
            const l = L_MIN + i * L_STEP;
            return {
                hex: hslToHex(hue, saturation, l),
                current: Math.abs(l - lightness) < L_STEP / 2,
            };
        })
    );
</script>

<div class="flex gap-[2px]" dir="ltr">
    {#each shades as shade}
        <button
            type="button"
            class="h-[26px] flex-1 transition-transform hover:-translate-y-px disabled:opacity-40
                {shade.current
                ? 'shadow-[inset_0_0_0_2px_var(--color-fg-primary)]'
                : ''}"
            style:background-color={shade.hex}
            onclick={() => onselect(shade.hex)}
            {disabled}
            title={shade.hex}
            aria-label={t('Use shade {hex}', {hex: shade.hex})}
        ></button>
    {/each}
</div>
