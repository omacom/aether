<script lang="ts">
    import {tick} from 'svelte';
    import {t, formatNumber} from '$lib/i18n/i18n.svelte';
    import type {ThemeNotesView} from './themeNotes.svelte';

    // The notes about the open theme. The button shows only when there is one,
    // and the popover never opens by itself.
    let {notes}: {notes: ThemeNotesView} = $props();

    let open = $state(false);
    let button = $state<HTMLButtonElement | null>(null);
    let popover = $state<HTMLDivElement | null>(null);
    let place = $state({top: 0, left: 0, width: 320});

    const EDGE = 8;

    function position() {
        if (!button) return;
        const box = button.getBoundingClientRect();
        const view = document.documentElement.clientWidth;
        const width = Math.min(320, view - EDGE * 2);
        const end =
            getComputedStyle(button).direction === 'rtl'
                ? box.left
                : box.right - width;
        place = {
            top: box.bottom + 4,
            left: Math.max(EDGE, Math.min(end, view - width - EDGE)),
            width,
        };
    }

    async function toggle() {
        if (open) return close();
        position();
        open = true;
        await tick();
        popover?.focus();
    }

    function close(restore = true) {
        open = false;
        if (restore) button?.focus();
    }

    $effect(() => {
        if (!notes.list.length) open = false;
    });

    $effect(() => {
        if (!open) return;
        const onKey = (e: KeyboardEvent) => {
            if (e.key !== 'Escape') return;
            e.preventDefault();
            e.stopPropagation();
            close();
        };
        const onPointer = (e: PointerEvent) => {
            const target = e.target as Node;
            if (!popover?.contains(target) && !button?.contains(target))
                close();
        };
        window.addEventListener('keydown', onKey, true);
        window.addEventListener('pointerdown', onPointer, true);
        window.addEventListener('resize', position);
        return () => {
            window.removeEventListener('keydown', onKey, true);
            window.removeEventListener('pointerdown', onPointer, true);
            window.removeEventListener('resize', position);
        };
    });
</script>

{#if notes.list.length}
    <button
        bind:this={button}
        type="button"
        class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary relative flex h-[34px] w-[34px] shrink-0 items-center justify-center transition-colors motion-reduce:transition-none {open
            ? 'bg-bg-elevated text-fg-primary'
            : ''}"
        aria-label={t('About this theme ({count})', {
            count: formatNumber(notes.list.length),
        })}
        title={t('About this theme')}
        aria-haspopup="dialog"
        aria-expanded={open}
        onclick={toggle}
    >
        <svg
            class="h-[15px] w-[15px]"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            aria-hidden="true"
        >
            <circle cx="12" cy="12" r="9" />
            <path d="M12 11v5M12 8h.01" />
        </svg>
        {#if notes.warns}
            <span
                class="bg-warning absolute end-1.5 top-1.5 h-1.5 w-1.5"
                data-notes-warning
                aria-hidden="true"
            ></span>
        {/if}
    </button>
    {#if open}
        <div
            bind:this={popover}
            class="notes-in bg-bg-secondary border-border-focus shadow-(--shadow-panel) fixed z-40 max-h-[60vh] overflow-y-auto border text-start focus:outline-none"
            style:top="{place.top}px"
            style:left="{place.left}px"
            style:width="{place.width}px"
            role="dialog"
            aria-label={t('About this theme')}
            tabindex="-1"
            onfocusout={e => {
                if (
                    e.relatedTarget &&
                    !popover?.contains(e.relatedTarget as Node)
                )
                    close(false);
            }}
        >
            <ul
                class="text-fg-primary flex flex-col gap-2.5 px-3.5 py-3 text-[12px] leading-relaxed [overflow-wrap:anywhere]"
            >
                {#each notes.list as note}
                    <li>{note}</li>
                {/each}
            </ul>
        </div>
    {/if}
{/if}

<style>
    .notes-in {
        animation: notes-in 120ms cubic-bezier(0.2, 0.8, 0.2, 1);
    }
    @keyframes notes-in {
        from {
            opacity: 0;
            transform: translateY(-4px);
        }
    }
    @media (prefers-reduced-motion: reduce) {
        .notes-in {
            animation: none;
        }
    }
</style>
