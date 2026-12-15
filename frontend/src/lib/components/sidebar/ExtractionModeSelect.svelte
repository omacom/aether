<script lang="ts">
    import {
        getExtractionMode,
        getPendingExtractionMode,
        getWallpaperPath,
        getLightMode,
    } from '$lib/stores/theme.svelte';
    import {extractColors} from '$lib/actions/themeActions';
    import {
        EXTRACTION_MODES,
        EXTRACTION_MODE_GROUPS,
        EXTRACTION_MODE_CARDS,
        type ExtractionMode,
        type ExtractionModeGroup,
    } from '$lib/constants/colors';
    import ExpandableSection from '$lib/components/shared/ExpandableSection.svelte';
    import PaletteStrip from '$lib/components/shared/PaletteStrip.svelte';
    import {t, tn, formatNumber} from '$lib/i18n/i18n.svelte';

    // `list` is the grouped list. `cards` shows 8 mode cards and an `All`
    // button that opens the grouped list below them.
    let {variant = 'list'}: {variant?: 'list' | 'cards'} = $props();

    let showAll = $state(false);
    let expanded = $state(true);
    let selectedMode = $derived(
        getPendingExtractionMode() ?? getExtractionMode()
    );

    const openGroups: Record<ExtractionModeGroup, boolean> = $state(
        Object.fromEntries(
            EXTRACTION_MODE_GROUPS.map(g => [g.id, g.defaultOpen])
        ) as Record<ExtractionModeGroup, boolean>
    );

    const grouped = $derived.by(() => {
        const out: Record<string, ExtractionMode[]> = {};
        for (const g of EXTRACTION_MODE_GROUPS) out[g.id] = [];
        for (const m of EXTRACTION_MODES) out[m.group].push(m);
        return out;
    });

    let selectedLabel = $derived(
        t(EXTRACTION_MODES.find(m => m.value === selectedMode)?.label ?? '')
    );

    function activeInGroup(groupId: ExtractionModeGroup) {
        return grouped[groupId]?.find(m => m.value === selectedMode);
    }

    // Per-mode palette previews keyed by `${path}:${lightMode}:${mode}`.
    // Populated lazily by a serial prefetch keyed to the current wallpaper.
    let stripCache = $state<Record<string, string[]>>({});
    let prefetchToken = 0;

    function stripKey(path: string, lm: boolean, mode: string): string {
        return `${path}:${lm ? 'L' : 'D'}:${mode}`;
    }

    let cardModes = $derived(
        EXTRACTION_MODE_CARDS.map(v =>
            EXTRACTION_MODES.find(m => m.value === v)
        ).filter((m): m is ExtractionMode => !!m)
    );

    // The cards variant loads the strips of the 8 cards first.
    function prefetchOrder(): ExtractionMode[] {
        if (variant !== 'cards') return EXTRACTION_MODES;
        return [
            ...cardModes,
            ...EXTRACTION_MODES.filter(m => !cardModes.includes(m)),
        ];
    }

    async function prefetchStrips(path: string, lm: boolean) {
        if (!path) return;
        const myToken = ++prefetchToken;
        try {
            const {PreviewExtractColors} = await import(
                '../../../../wailsjs/go/main/App'
            );
            for (const mode of prefetchOrder()) {
                if (myToken !== prefetchToken) return;
                const key = stripKey(path, lm, mode.value);
                if (stripCache[key]) continue;
                try {
                    const colors = await PreviewExtractColors(
                        path,
                        lm,
                        mode.value
                    );
                    if (myToken !== prefetchToken) return;
                    if (Array.isArray(colors) && colors.length >= 8) {
                        stripCache = {...stripCache, [key]: colors};
                    }
                } catch {
                    // Leave the strip empty for this mode.
                }
            }
        } catch {}
    }

    $effect(() => {
        const path = getWallpaperPath();
        const lm = getLightMode();
        prefetchStrips(path, lm);
        return () => {
            prefetchToken++;
        };
    });

    function getStrip(mode: string): string[] | null {
        const key = stripKey(getWallpaperPath(), getLightMode(), mode);
        return stripCache[key] || null;
    }

    // `All` opens every group, so the full list of modes shows.
    function toggleAll() {
        showAll = !showAll;
        if (showAll) {
            for (const g of EXTRACTION_MODE_GROUPS) openGroups[g.id] = true;
        }
    }

    function handleModeChange(mode: string) {
        showAll = false;
        if (mode === selectedMode) return;
        void extractColors({mode});
    }
</script>

{#snippet modeList(items: ExtractionMode[])}
    <ul class="flex flex-col gap-px">
        {#each items as mode}
            {@const isActive = selectedMode === mode.value}
            {@const strip = getStrip(mode.value)}
            <li>
                <button
                    type="button"
                    onclick={() => handleModeChange(mode.value)}
                    title={t(mode.description)}
                    aria-pressed={isActive}
                    class="flex h-[30px] w-full items-center gap-2.5 pe-2 ps-2.5 text-start text-[12px] transition-colors duration-100 {isActive
                        ? 'bg-bg-elevated text-fg-primary shadow-[inset_2px_0_0_var(--color-accent)] rtl:shadow-[inset_-2px_0_0_var(--color-accent)]'
                        : 'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'}"
                >
                    <span class="min-w-0 flex-1 truncate">{t(mode.label)}</span>
                    {#if getWallpaperPath()}
                        <PaletteStrip
                            colors={strip}
                            class="outline-border h-3 w-16 shrink-0 outline outline-1"
                        />
                    {/if}
                </button>
            </li>
        {/each}
    </ul>
{/snippet}

{#snippet groupedList()}
    <div class="flex flex-col gap-px">
        {#if grouped.auto?.length}
            {@render modeList(grouped.auto)}
        {/if}

        {#each EXTRACTION_MODE_GROUPS as group}
            {#if group.id !== 'auto'}
                {@const items = grouped[group.id]}
                {#if items?.length}
                    {@const isOpen = openGroups[group.id]}
                    {@const active = activeInGroup(group.id)}
                    <ExpandableSection
                        variant="group"
                        title={t(group.label)}
                        suffix={!isOpen && active
                            ? t(active.label)
                            : formatNumber(items.length)}
                        suffixAccent={!isOpen && !!active}
                        bind:expanded={openGroups[group.id]}
                    >
                        {@render modeList(items)}
                    </ExpandableSection>
                {/if}
            {/if}
        {/each}
    </div>
{/snippet}

{#if variant === 'cards'}
    <section class="flex flex-col gap-2" aria-label={t('Extraction mode')}>
        <div class="flex items-baseline justify-between">
            <h3
                class="text-fg-secondary text-[11px] font-semibold uppercase tracking-[0.08em]"
            >
                {t('Extraction mode')}
            </h3>
            <button
                type="button"
                class="text-fg-secondary hover:text-fg-primary px-1 py-0.5 text-[11.5px] transition-colors"
                aria-expanded={showAll}
                onclick={toggleAll}
                title={showAll
                    ? t('Show popular modes')
                    : tn(
                          'Show all {count} extraction mode',
                          'Show all {count} extraction modes',
                          EXTRACTION_MODES.length
                      )}
            >
                {showAll
                    ? t('Show fewer')
                    : tn('All {count}', 'All {count}', EXTRACTION_MODES.length)}
            </button>
        </div>
        {#if showAll}
            {@render groupedList()}
        {:else}
            <div class="grid grid-cols-2 gap-1.5">
                {#each cardModes as mode (mode.value)}
                    {@const isActive = selectedMode === mode.value}
                    {@const strip = getStrip(mode.value)}
                    <button
                        type="button"
                        onclick={() => handleModeChange(mode.value)}
                        title={t(mode.description)}
                        aria-pressed={isActive}
                        class="flex min-w-0 flex-col gap-[7px] border px-2 pb-[9px] pt-2 text-start text-[12px] font-medium transition-colors duration-100 {isActive
                            ? 'border-accent bg-bg-elevated text-fg-primary'
                            : 'border-border bg-bg-surface text-fg-secondary hover:border-border-focus hover:text-fg-primary'}"
                    >
                        {#if getWallpaperPath()}
                            <PaletteStrip colors={strip} class="h-3.5 w-full" />
                        {/if}
                        <span>{t(mode.label)}</span>
                    </button>
                {/each}
            </div>
            {#if !cardModes.some(mode => mode.value === selectedMode)}
                <button
                    class="border-accent bg-accent-muted text-fg-primary border px-2 py-2 text-start text-[12px]"
                    onclick={toggleAll}
                    >{t('Selected: {mode}', {mode: selectedLabel})}</button
                >
            {/if}
        {/if}
    </section>
{:else}
    <ExpandableSection
        title={t('Extraction mode')}
        suffix={selectedLabel}
        contentClass="px-2.5 pb-3"
        bind:expanded
    >
        {@render groupedList()}
    </ExpandableSection>
{/if}
