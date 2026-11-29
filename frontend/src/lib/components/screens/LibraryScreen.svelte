<script lang="ts">
    import {onMount} from 'svelte';
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import BlueprintsView from '$lib/components/blueprints/BlueprintsView.svelte';
    import OmarchyThemes from '$lib/components/blueprints/OmarchyThemes.svelte';
    import Base16Presets from '$lib/components/blueprints/Base16Presets.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import SaveDialog from '$lib/components/blueprints/SaveDialog.svelte';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import {
        getLibraryTab,
        setLibraryTab,
        type LibraryTab,
    } from '$lib/stores/ui.svelte';
    import {importThemeFile} from '$lib/actions/importActions';
    import {getOmarchyAvailable} from '$lib/stores/omarchy.svelte';
    import {
        getBase16Loading,
        getBase16Presets,
        getBlueprints,
        getBlueprintsLoading,
        getLibraryQuery,
        getSystemThemes,
        getSystemThemesLoading,
        loadBase16Presets,
        loadBlueprints,
        loadSystemThemes,
        setFocusAfterSave,
        setLibraryQuery,
    } from '$lib/stores/library.svelte';

    const TABS: {id: LibraryTab; label: string; omarchyOnly: boolean}[] = [
        {id: 'blueprints', label: 'My blueprints', omarchyOnly: false},
        {id: 'system', label: 'System themes', omarchyOnly: true},
        {id: 'base16', label: 'Base16 presets', omarchyOnly: false},
    ];

    const DESCRIPTIONS: Partial<Record<LibraryTab, string>> = {
        blueprints:
            'Blueprints save the full theme: wallpaper, 16 colors, adjustments, per-app overrides and icon theme.',
        system: 'Themes installed by Omarchy. Apply one directly, or open it in the editor to remix.',
        base16: 'Classic Base16 schemes. Import one into the editor as a starting point.',
    };

    const importOptions = [
        {type: 'base16', label: 'Base16', ext: '.yaml'},
        {type: 'toml', label: 'Colors', ext: '.toml'},
        {type: 'blueprint', label: 'Blueprint', ext: '.json'},
    ] as const;
    let showImportMenu = $state(false);
    let showSaveDialog = $state(false);

    let tab = $derived(getLibraryTab());
    let omarchyAvailable = $derived(getOmarchyAvailable());
    let visibleTabs = $derived(
        TABS.filter(t => !t.omarchyOnly || omarchyAvailable)
    );
    let shownTab = $derived<LibraryTab>(
        tab === 'base16'
            ? 'base16'
            : tab === 'system' && omarchyAvailable
              ? 'system'
              : 'blueprints'
    );
    let query = $derived(getLibraryQuery());

    // A count shows after its list loads.
    let counts = $derived<Record<LibraryTab, number | null>>({
        blueprints: getBlueprintsLoading() ? null : getBlueprints().length,
        system: getSystemThemesLoading() ? null : getSystemThemes().length,
        base16: getBase16Loading() ? null : getBase16Presets().length,
    });

    onMount(() => {
        loadBlueprints();
        loadBase16Presets();
    });

    function onTabKeydown(e: KeyboardEvent) {
        const step =
            e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
        if (!step) return;
        const index = visibleTabs.findIndex(t => t.id === shownTab);
        const next =
            visibleTabs[
                (index + step + visibleTabs.length) % visibleTabs.length
            ];
        e.preventDefault();
        setLibraryTab(next.id);
        queueMicrotask(() =>
            document
                .querySelector<HTMLElement>(`#library-tab-${next.id}`)
                ?.focus()
        );
    }

    $effect(() => {
        if (omarchyAvailable) loadSystemThemes();
    });

    function handleSaved(name: string) {
        showSaveDialog = false;
        if (shownTab === 'blueprints') setFocusAfterSave(name);
        loadBlueprints();
    }
</script>

<svelte:window
    onkeydown={e => {
        if (e.key === 'Escape' && showImportMenu) showImportMenu = false;
    }}
/>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar title="Library">
        <div
            class="flex items-center gap-1"
            role="tablist"
            aria-label="Library"
            tabindex="-1"
            onkeydown={onTabKeydown}
        >
            {#each visibleTabs as t}
                {@const count = counts[t.id]}
                <button
                    type="button"
                    role="tab"
                    id="library-tab-{t.id}"
                    aria-controls="library-panel"
                    class="flex h-[34px] items-center gap-[7px] px-3 text-[12px] font-medium transition-colors
                        {shownTab === t.id
                        ? 'text-fg-primary shadow-[inset_0_-2px_0_var(--color-accent)]'
                        : 'text-fg-secondary hover:text-fg-primary'}"
                    aria-selected={shownTab === t.id}
                    tabindex={shownTab === t.id ? 0 : -1}
                    onclick={() => setLibraryTab(t.id)}
                    >{t.label}{#if count !== null}<span
                            class="text-fg-secondary font-mono text-[11px]"
                            data-tab-count>{count.toLocaleString()}</span
                        >{/if}</button
                >
            {/each}
        </div>
        {#snippet actions()}
            <label
                class="bg-bg-primary border-border focus-within:border-accent text-fg-secondary flex h-[34px] w-[240px] items-center gap-2 border px-2.5 transition-colors"
            >
                <SearchIcon size="h-3.5 w-3.5" />
                <input
                    type="search"
                    class="text-fg-primary min-w-0 flex-1 bg-transparent text-[13px] outline-none"
                    placeholder="Search themes"
                    aria-label="Search themes"
                    value={query}
                    oninput={e => setLibraryQuery(e.currentTarget.value)}
                />
            </label>
            <div class="relative">
                <button
                    type="button"
                    class="border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus flex h-[34px] items-center gap-[5px] border px-3.5 text-[12.5px] font-medium transition-colors"
                    onclick={() => (showImportMenu = !showImportMenu)}
                    aria-haspopup="menu"
                    aria-expanded={showImportMenu}
                    >Import<svg
                        class="h-[11px] w-[11px]"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2.2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
                    ></button
                >
                {#if showImportMenu}
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <div
                        class="fixed inset-0 z-30"
                        onclick={() => (showImportMenu = false)}
                        role="presentation"
                    ></div>
                    <div
                        class="bg-bg-secondary border-border shadow-(--shadow-panel) absolute right-0 top-[calc(100%+8px)] z-40 min-w-[200px] border py-1"
                        role="menu"
                    >
                        {#each importOptions as option}
                            <button
                                type="button"
                                class="text-fg-primary hover:bg-bg-hover flex h-[30px] w-full items-center justify-between gap-4 px-3 text-left text-[12px] transition-colors"
                                role="menuitem"
                                onclick={() => {
                                    showImportMenu = false;
                                    importThemeFile(option.type);
                                }}
                            >
                                <span>{option.label}</span>
                                <span
                                    class="text-fg-secondary font-mono text-[10.5px] font-medium"
                                    >{option.ext}</span
                                >
                            </button>
                        {/each}
                    </div>
                {/if}
            </div>
            <button
                type="button"
                class="bg-accent text-accent-fg hover:bg-accent-hover h-[34px] px-4 text-[12.5px] font-semibold transition-colors"
                onclick={() => (showSaveDialog = true)}
                >Save current theme</button
            >
        {/snippet}
    </TopBar>
    <div
        class="flex min-h-0 flex-1 flex-col gap-[18px] overflow-y-auto px-5 pb-8 pt-[22px]"
    >
        <div
            class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2"
        >
            <p class="text-fg-secondary max-w-[640px] text-[12.5px]">
                {DESCRIPTIONS[shownTab]}
            </p>
            <div class="flex items-center gap-3">
                {#if shownTab === 'blueprints'}
                    <span class="text-fg-secondary text-[12px]"
                        >Sorted by last applied</span
                    >
                {/if}
                <CardSizeToggle scope="library" />
            </div>
        </div>
        <div
            class="min-h-0 flex-1"
            role="tabpanel"
            id="library-panel"
            aria-labelledby="library-tab-{shownTab}"
            tabindex="-1"
        >
            {#key shownTab}
                {#if shownTab === 'system'}
                    <OmarchyThemes />
                {:else if shownTab === 'base16'}
                    <Base16Presets />
                {:else}
                    <BlueprintsView onsave={() => (showSaveDialog = true)} />
                {/if}
            {/key}
        </div>
    </div>
    <SaveDialog
        open={showSaveDialog}
        onclose={() => (showSaveDialog = false)}
        onsave={handleSaved}
    />
</div>
