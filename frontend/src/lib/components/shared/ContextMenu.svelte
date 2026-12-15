<script lang="ts">
    type MenuItem =
        | {
              kind: 'item';
              label: string;
              onSelect: () => void;
              danger?: boolean;
              disabled?: boolean;
              kbd?: string;
          }
        | {kind: 'divider'};

    let {
        open,
        x,
        y,
        items,
        onclose,
    }: {
        open: boolean;
        x: number;
        y: number;
        items: MenuItem[];
        onclose: () => void;
    } = $props();

    let menuEl = $state<HTMLDivElement | null>(null);
    let pos = $state({left: 0, top: 0});

    // Position the menu, then nudge inward if it would overflow the viewport.
    $effect(() => {
        if (!open || !menuEl) return;
        const rect = menuEl.getBoundingClientRect();
        const vw = window.innerWidth;
        const vh = window.innerHeight;
        const margin = 8;
        let left = x;
        let top = y;
        if (left + rect.width > vw - margin) left = vw - rect.width - margin;
        if (top + rect.height > vh - margin) top = vh - rect.height - margin;
        if (left < margin) left = margin;
        if (top < margin) top = margin;
        pos = {left, top};
    });

    $effect(() => {
        if (!open) return;
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                e.preventDefault();
                onclose();
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    });
</script>

{#if open}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div
        class="fixed inset-0 z-40"
        onclick={onclose}
        oncontextmenu={e => {
            e.preventDefault();
            onclose();
        }}
    ></div>
    <div
        bind:this={menuEl}
        class="bg-bg-secondary border-border shadow-(--shadow-panel) fixed z-50 min-w-[200px] border py-1"
        style:left="{pos.left}px"
        style:top="{pos.top}px"
        role="menu"
    >
        {#each items as item}
            {#if item.kind === 'divider'}
                <div class="bg-border my-1 h-px"></div>
            {:else}
                <button
                    type="button"
                    role="menuitem"
                    disabled={item.disabled}
                    class="flex h-[30px] w-full items-center justify-between gap-3 px-3 text-start text-[12px] transition-colors disabled:cursor-default disabled:opacity-45 disabled:hover:bg-transparent {item.danger
                        ? 'text-destructive/80 hover:text-destructive hover:bg-destructive/10'
                        : 'text-fg-secondary hover:text-fg-primary hover:bg-bg-hover'}"
                    onclick={() => {
                        item.onSelect();
                        onclose();
                    }}
                >
                    <span>{item.label}</span>
                    {#if item.kbd}
                        <span
                            class="text-fg-dimmed font-mono text-[10.5px]"
                            dir="ltr">{item.kbd}</span
                        >
                    {/if}
                </button>
            {/if}
        {/each}
    </div>
{/if}
