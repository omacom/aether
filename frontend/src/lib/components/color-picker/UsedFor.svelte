<script lang="ts">
    import {onMount} from 'svelte';
    import {PALETTE_TEMPLATE_VARIABLES} from '$lib/constants/colors';
    import {
        getTemplateColors,
        loadTemplateColors,
    } from '$lib/stores/templateColors.svelte';

    // `index` is a palette slot. `extKey` is an extended color, and it wins
    // when it is set. The inspector does not show this block for an app
    // override.
    let {index, extKey = ''}: {index: number; extKey?: string} = $props();

    onMount(() => {
        void loadTemplateColors();
    });

    // The sorted app keys whose templates use a variable of the color.
    let apps = $derived.by(() => {
        const vars = extKey
            ? [extKey]
            : (PALETTE_TEMPLATE_VARIABLES[index] ?? []);
        return Object.entries(getTemplateColors())
            .filter(([, used]) => vars.some(v => used.includes(v)))
            .map(([app]) => app)
            .sort();
    });
</script>

{#if apps.length > 0}
    <section class="flex flex-col gap-2" data-inspector-used-for>
        <span
            class="text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]"
            >Used for</span
        >
        <div class="flex flex-wrap gap-1">
            {#each apps as app (app)}
                <span
                    class="bg-bg-elevated text-fg-secondary px-[7px] py-[3px] text-[11.5px]"
                    data-used-for-tag>{app}</span
                >
            {/each}
        </div>
    </section>
{/if}
