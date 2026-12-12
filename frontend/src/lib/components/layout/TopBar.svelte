<script lang="ts">
    import type {Snippet} from 'svelte';

    // Top bar of a screen: the h1 with an optional badge at its right, an
    // optional mono subtitle line, a middle area for tabs or a source
    // switch, and the actions at the right. The bar wraps at narrow widths, and the title block shrinks to 160 px first.
    let {
        title,
        badge,
        subtitle,
        children,
        actions,
    }: {
        title: string;
        badge?: Snippet;
        subtitle?: Snippet;
        children?: Snippet;
        actions?: Snippet;
    } = $props();
</script>

<header
    class="bg-bg-secondary border-border flex min-h-[56px] shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b py-2 pl-5 pr-4"
    style="--wails-draggable:drag"
>
    <div
        class="min-w-[min(160px,100%)] max-w-full {children
            ? 'shrink'
            : 'flex-[1_1_160px]'}"
    >
        <div class="flex min-w-0 items-center gap-2">
            <h1
                class="text-fg-primary min-w-0 truncate text-[14px] font-semibold leading-[1.3]"
                {title}
            >
                {title}
            </h1>
            {#if badge}
                {@render badge()}
            {/if}
        </div>
        {#if subtitle}
            <p
                class="text-fg-secondary truncate font-mono text-[11px] font-semibold leading-[1.3]"
            >
                {@render subtitle()}
            </p>
        {/if}
    </div>
    {#if children}
        <div
            class="flex min-w-0 items-center gap-3"
            style="--wails-draggable:no-drag"
        >
            {@render children()}
        </div>
    {/if}
    {#if actions}
        <div
            class="ml-auto flex max-w-full flex-wrap items-center gap-2"
            style="--wails-draggable:no-drag"
        >
            {@render actions()}
        </div>
    {/if}
</header>
