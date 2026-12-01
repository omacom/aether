<script lang="ts">
    import {setPalette} from '$lib/stores/theme.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {PRESET_THEMES} from '$lib/constants/colors';

    const presetNames = Object.keys(PRESET_THEMES);

    function applyPreset(name: string) {
        setPalette(PRESET_THEMES[name]);
        showToast(`Applied ${name} preset`);
    }
</script>

<section class="border-border border-b px-2 py-3" aria-label="Presets">
    <ul class="flex flex-col">
        {#each presetNames as name (name)}
            <li>
                <button
                    type="button"
                    class="text-fg-primary hover:bg-bg-hover flex w-full items-center gap-3 px-2 py-[7px] text-left text-[12.5px] transition-colors duration-100"
                    onclick={() => applyPreset(name)}
                    title="Apply the {name} preset"
                    data-preset={name}
                >
                    <span
                        class="border-border flex h-[18px] w-16 shrink-0 border"
                        aria-hidden="true"
                    >
                        {#each PRESET_THEMES[name].slice(0, 8) as color}
                            <span class="flex-1" style:background-color={color}
                            ></span>
                        {/each}
                    </span>
                    <span class="min-w-0 flex-1 truncate">{name}</span>
                </button>
            </li>
        {/each}
    </ul>
</section>
