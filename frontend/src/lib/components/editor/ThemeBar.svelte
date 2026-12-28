<script lang="ts">
    import PaletteModeSwitch from './PaletteModeSwitch.svelte';
    import ThemeNotes from './ThemeNotes.svelte';
    import type {ThemeNotesView} from './themeNotes.svelte';
    import {setEditorView, type EditorView} from '$lib/stores/ui.svelte';
    import {t, N_} from '$lib/i18n/i18n.svelte';
    import {rovingIndex} from './settings/roving';

    let {
        view,
        windows,
        notes = {list: [], warns: false},
    }: {view: EditorView; windows: boolean; notes?: ThemeNotesView} = $props();

    const VIEWS: {id: EditorView; label: string}[] = [
        {id: 'colors', label: N_('Colors')},
        {id: 'windows', label: N_('Windows')},
    ];

    let views = $derived(windows ? VIEWS : VIEWS.slice(0, 1));
    let tabs = $state<HTMLButtonElement[]>([]);

    function keydown(e: KeyboardEvent) {
        if (e.ctrlKey || e.altKey || e.metaKey) return;
        const current = views.findIndex(v => v.id === view);
        const next = rovingIndex(e, current, views.length);
        if (next < 0) return;
        e.preventDefault();
        setEditorView(views[next].id);
        tabs[next]?.focus();
    }
</script>

<div
    class="border-border flex min-h-[45px] shrink-0 flex-wrap items-center justify-between gap-x-4 border-b px-4"
    data-theme-bar
>
    <div
        class="flex"
        role="tablist"
        tabindex="-1"
        aria-label={t('Editor view')}
        onkeydown={keydown}
    >
        {#each views as item, i (item.id)}
            {@const selected = view === item.id}
            <button
                bind:this={tabs[i]}
                type="button"
                role="tab"
                id="editor-tab-{item.id}"
                aria-selected={selected}
                aria-controls="editor-view-{item.id}"
                tabindex={selected ? 0 : -1}
                class="relative min-h-11 px-3.5 text-[12.5px] font-medium focus-visible:outline-offset-[-2px] {selected
                    ? 'text-fg-primary'
                    : 'text-fg-secondary hover:text-fg-primary'}"
                onclick={() => setEditorView(item.id)}
            >
                {t(item.label)}
                {#if selected}
                    <span
                        class="bg-accent absolute inset-x-0 bottom-[-1px] h-0.5"
                        aria-hidden="true"
                    ></span>
                {/if}
            </button>
        {/each}
    </div>
    <div class="ms-auto flex flex-wrap items-center gap-2.5 py-[5px]">
        <PaletteModeSwitch />
        <ThemeNotes {notes} />
    </div>
</div>
