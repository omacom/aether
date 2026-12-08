<script lang="ts">
    import {ListThemes} from '../../../../wailsjs/go/main/App';
    import type {omarchy} from '../../../../wailsjs/go/models';
    import {
        errorText,
        getColors,
        getColorsPath,
        getDirty,
        getThemeName,
        openTheme,
        openThemeFolder,
    } from '$lib/stores/editor.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import ConfirmDialog from '$lib/components/shared/ConfirmDialog.svelte';

    let open = $state(false);
    let themes = $state<omarchy.ThemeSummary[]>([]);
    let query = $state('');
    let loading = $state(false);
    let pending = $state<(() => Promise<unknown>) | null>(null);
    let root = $state<HTMLDivElement | null>(null);
    let search = $state<HTMLInputElement | null>(null);

    let name = $derived(getThemeName() || 'Untitled');
    let dirty = $derived(getDirty());
    let colors = $derived(getColors());
    let currentPath = $derived(getColorsPath());
    let filtered = $derived(
        themes.filter(t => t.name.toLowerCase().includes(query.trim().toLowerCase()))
    );

    async function toggle() {
        open = !open;
        if (!open) return;
        query = '';
        loading = true;
        try {
            themes = (await ListThemes()) ?? [];
        } catch (e) {
            showToast(errorText(e));
        } finally {
            loading = false;
        }
        search?.focus();
    }

    function guard(run: () => Promise<unknown>) {
        open = false;
        if (getDirty()) pending = run;
        else void run();
    }

    function isOpen(t: omarchy.ThemeSummary) {
        return !!currentPath && (currentPath.startsWith(`${t.path}/`) || currentPath.startsWith(`${t.realPath}/`));
    }

    $effect(() => {
        if (!open) return;
        const onDown = (e: PointerEvent) => {
            if (root && !root.contains(e.target as Node)) open = false;
        };
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'Escape') open = false;
        };
        window.addEventListener('pointerdown', onDown);
        window.addEventListener('keydown', onKey);
        return () => {
            window.removeEventListener('pointerdown', onDown);
            window.removeEventListener('keydown', onKey);
        };
    });
</script>

<div class="relative" bind:this={root}>
    <button
        type="button"
        class="hover:bg-bg-hover flex h-7 max-w-[260px] items-center gap-2 px-2 transition-colors {open ? 'bg-bg-hover' : ''}"
        onclick={toggle}
        aria-haspopup="listbox"
        aria-expanded={open}
        data-part="theme-picker"
    >
        <span class="flex shrink-0" aria-hidden="true">
            {#each ['background', 'foreground', 'accent', 'red'] as k (k)}
                <span class="h-3 w-1.5" style:background-color={colors[k]}></span>
            {/each}
        </span>
        <span class="text-fg-primary truncate text-[12.5px] font-semibold">{name}</span>
        {#if dirty}
            <span class="bg-accent h-1.5 w-1.5 shrink-0" title="Unsaved" data-part="dirty-dot"></span>
        {/if}
        <svg class="text-fg-dimmed h-3 w-3 shrink-0" viewBox="0 0 12 12" fill="currentColor" aria-hidden="true"><path d="M3 4.5l3 3 3-3z" /></svg>
    </button>

    {#if open}
        <div class="bg-bg-secondary border-border shadow-(--shadow-panel) absolute left-0 top-8 z-50 flex w-[320px] flex-col border">
            <input
                bind:this={search}
                class="bg-bg-primary border-border text-fg-primary h-8 border-b px-2.5 text-[12px] outline-none"
                placeholder="Filter"
                bind:value={query}
                aria-label="Filter themes"
                onkeydown={e => {
                    if (e.key === 'Enter' && filtered[0]) guard(() => openTheme(filtered[0].path));
                }}
            />
            <div class="max-h-[360px] overflow-y-auto py-1" role="listbox" aria-label="Themes">
                {#if loading && !themes.length}
                    <div class="text-fg-dimmed px-3 py-2 text-[11px]">…</div>
                {/if}
                {#each filtered as t (t.path)}
                    {@const current = isOpen(t)}
                    <button
                        type="button"
                        role="option"
                        aria-selected={current}
                        class="hover:bg-bg-hover flex h-8 w-full items-center gap-2 px-2.5 text-left {current ? 'bg-bg-elevated' : ''}"
                        onclick={() => guard(() => openTheme(t.path))}
                        title={t.path}
                    >
                        <span class="flex shrink-0" aria-hidden="true">
                            {#each [t.background, t.foreground, t.accent] as c, i (i)}
                                <span class="h-3.5 w-2" style:background-color={c}></span>
                            {/each}
                            <span class="h-3.5 w-2" style:background-color={t.background} style:box-shadow="inset 0 0 0 2px {t.accent}"></span>
                        </span>
                        <span class="text-fg-primary min-w-0 flex-1 truncate text-[12px]">{t.name}</span>
                        {#if !t.isWritable}
                            <span class="text-fg-dimmed text-[9.5px] uppercase tracking-wider" title="Read-only">ro</span>
                        {/if}
                        <span class="border-border text-fg-dimmed border px-1 font-mono text-[9.5px] uppercase">{t.mode === 'light' ? 'L' : 'D'}</span>
                        <span class="h-1.5 w-1.5 shrink-0 {t.isCurrent ? 'bg-success' : ''}" title={t.isCurrent ? 'Active in Omarchy' : undefined}></span>
                    </button>
                {/each}
            </div>
            <button
                type="button"
                class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover h-8 border-t px-2.5 text-left text-[12px]"
                onclick={() => guard(() => openThemeFolder())}>Open folder…</button
            >
        </div>
    {/if}
</div>

<ConfirmDialog
    open={pending !== null}
    title="Discard unsaved changes?"
    confirmLabel="Discard"
    danger
    onconfirm={() => {
        const run = pending;
        pending = null;
        void run?.();
    }}
    oncancel={() => (pending = null)}
/>
