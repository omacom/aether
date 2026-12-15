<script lang="ts">
    import type {Snippet} from 'svelte';

    // A filter chip. The label shows the current value. The chip opens a
    // popover under it. The popover is not modal. Esc closes it and returns
    // the focus to the chip.
    let {
        label,
        active = false,
        ariaLabel,
        width = 260,
        open = $bindable(false),
        children,
    }: {
        label: string;
        // True when the chip holds a value other than the default.
        active?: boolean;
        ariaLabel?: string;
        width?: number;
        open?: boolean;
        children: Snippet;
    } = $props();

    let root = $state<HTMLDivElement | null>(null);
    let chip = $state<HTMLButtonElement | null>(null);

    $effect(() => {
        if (!open || !root) return;
        function onPointerDown(e: PointerEvent) {
            if (root && !root.contains(e.target as Node)) open = false;
        }
        window.addEventListener('pointerdown', onPointerDown);
        return () => window.removeEventListener('pointerdown', onPointerDown);
    });

    function onKeydown(e: KeyboardEvent) {
        if (e.key !== 'Escape' || !open) return;
        e.stopPropagation();
        open = false;
        chip?.focus();
    }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="relative" bind:this={root} onkeydown={onKeydown}>
    <button
        bind:this={chip}
        type="button"
        class="text-fg-secondary hover:bg-bg-hover flex h-[30px] items-center gap-1.5 border px-2.5 text-[12px] transition-colors
            {active ? 'border-accent bg-accent-muted' : 'border-border'}
            {open ? 'bg-bg-elevated' : ''}"
        aria-label={ariaLabel}
        aria-expanded={open}
        aria-haspopup="dialog"
        onclick={() => (open = !open)}
    >
        <span class="whitespace-nowrap">{label}</span>
        <svg
            class="h-2.5 w-2.5 shrink-0"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2.4"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
        >
    </button>
    {#if open}
        <div
            role="dialog"
            aria-label={ariaLabel ?? label}
            class="bg-bg-secondary border-border shadow-(--shadow-panel) absolute start-0 top-full z-50 mt-1 max-w-[300px] border p-3"
            style:width="{width}px"
        >
            {@render children()}
        </div>
    {/if}
</div>
