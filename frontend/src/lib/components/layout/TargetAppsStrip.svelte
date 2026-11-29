<script lang="ts">
    import {onMount} from 'svelte';
    import {
        isAppIncluded,
        toggleAppInclusion,
    } from '$lib/stores/settings.svelte';
    import {setTargetsVisible} from '$lib/stores/ui.svelte';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';
    import {appLabel} from '$lib/constants/apps';
    import {targetAppsFrom} from '$lib/utils/targetApps';
    import {
        getTemplateColors,
        loadTemplateColors,
    } from '$lib/stores/templateColors.svelte';

    // The shared template colors give the list. They load 1 time a session.
    let appList = $derived(targetAppsFrom(getTemplateColors()));

    onMount(() => {
        void loadTemplateColors();
    });
</script>

<div
    class="bg-bg-secondary border-border flex shrink-0 items-center gap-3 border-t px-4 py-2"
>
    <span
        class="text-fg-dimmed shrink-0 text-[10px] font-semibold uppercase tracking-[0.14em]"
        title="Aether app templates included as overrides"
    >
        Targets
    </span>
    <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1">
        {#each appList as app}
            {@const on = isAppIncluded(app)}
            <button
                type="button"
                onclick={() => toggleAppInclusion(app)}
                class="h-6 border px-[9px] text-[11.5px] transition-colors duration-100 {on
                    ? 'bg-accent-muted border-accent text-accent'
                    : 'border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus'}"
                title={on
                    ? `${appLabel(app)} will use Aether's template override`
                    : `${appLabel(app)} will use the default generated template unless it has color overrides`}
                aria-pressed={on}
            >
                {appLabel(app)}
            </button>
        {/each}
    </div>
    <button
        type="button"
        class="text-fg-dimmed hover:text-fg-primary hover:bg-bg-hover flex h-6 w-6 shrink-0 items-center justify-center transition-colors"
        onclick={() => setTargetsVisible(false)}
        title="Hide targets"
        aria-label="Hide targets"
    >
        <CloseIcon size="h-3.5 w-3.5" />
    </button>
</div>
