<script lang="ts">
    import Icon from '$lib/components/shared/Icon.svelte';
    import {
        getActiveVariant,
        getVariants,
        pinVariant,
        removeVariant,
        selectVariant,
    } from '$lib/stores/editor.svelte';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';

    const DOTS = ['darker_background', 'background', 'accent', 'foreground'];

    let variants = $derived(getVariants());
    let active = $derived(getActiveVariant());
</script>

<div class="flex min-w-0 items-center gap-1.5 overflow-x-auto pb-0.5" role="toolbar" aria-label="Variants">
    {#each variants as v (v.name)}
        {@const isActive = v.name === active}
        <div class="group relative shrink-0">
            <button
                type="button"
                class="flex h-7 items-center gap-1.5 border pl-1.5 pr-2.5 text-[11.5px] font-medium transition-colors {isActive
                    ? 'border-accent text-fg-primary bg-accent-muted'
                    : 'border-border text-fg-secondary hover:text-fg-primary hover:border-border-focus'}"
                aria-pressed={isActive}
                title={v.description || v.name}
                data-variant={v.name}
                onclick={() => selectVariant(v.name)}
            >
                <span class="flex" aria-hidden="true">
                    {#each DOTS as key (key)}
                        <span class="h-3.5 w-2.5" style:background-color={v.colors[key]}></span>
                    {/each}
                </span>
                {v.name}
            </button>
            {#if v.name !== 'Original'}
                <button
                    type="button"
                    class="bg-bg-secondary border-border text-fg-dimmed hover:text-destructive absolute -right-1.5 -top-1.5 hidden h-3.5 w-3.5 items-center justify-center border group-hover:flex"
                    aria-label="Remove {v.name}"
                    onclick={() => removeVariant(v.name)}
                >
                    <CloseIcon size="h-2 w-2" />
                </button>
            {/if}
        </div>
    {/each}
    <button
        type="button"
        class="border-border text-fg-dimmed hover:text-fg-primary hover:border-border-focus flex h-7 shrink-0 items-center gap-1 border border-dashed px-2 text-[11.5px]"
        onclick={() => pinVariant()}
        title="Pin current palette"
    >
        <Icon name="pin" size="h-3 w-3" />Pin
    </button>
</div>
