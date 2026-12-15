<script lang="ts">
    import {loadPreset, getPalette} from '$lib/stores/theme.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {PRESET_THEMES} from '$lib/constants/colors';
    import PaletteStrip from '$lib/components/shared/PaletteStrip.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    const presetNames = Object.keys(PRESET_THEMES);

    function applyPreset(name: string) {
        loadPreset(PRESET_THEMES[name]);
        showToast(t('Loaded {name} preset', {name}));
    }
</script>

<section class="border-border border-b px-2 py-3" aria-label={t('Presets')}>
    <ul class="flex flex-col">
        {#each presetNames as name (name)}
            <li>
                <button
                    type="button"
                    class="text-fg-primary hover:bg-bg-hover aria-pressed:bg-accent-muted flex w-full items-center gap-3 px-2 py-[7px] text-start text-[12.5px] transition-colors duration-100"
                    aria-pressed={PRESET_THEMES[name].every(
                        (hex, i) => hex === getPalette()[i]
                    )}
                    onclick={() => applyPreset(name)}
                    title={t('Load {name} into the editor', {name})}
                    data-preset={name}
                >
                    <PaletteStrip
                        colors={PRESET_THEMES[name]}
                        class="border-border h-[22px] w-20 shrink-0 border"
                    />
                    <span class="min-w-0 flex-1 truncate">{name}</span>
                </button>
            </li>
        {/each}
    </ul>
</section>
