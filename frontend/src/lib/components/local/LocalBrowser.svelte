<script lang="ts">
    import {onMount} from 'svelte';
    import {setWallpaperPath} from '$lib/stores/theme.svelte';
    import {
        getIsNarrowViewport,
        setActiveTab,
        setScreen,
        showToast,
    } from '$lib/stores/ui.svelte';
    import {getLabels, getAssignments} from '$lib/stores/tags.svelte';
    import {
        loadFullImage,
        getCachedFullImage,
    } from '$lib/stores/imagecache.svelte';
    import {
        getLocalWallpapers,
        getLocalIsLoading,
        getLocalError,
        getLocalQuery,
        setLocalQuery,
        loadLocalWallpapers,
    } from '$lib/stores/local.svelte';
    import {
        getSelectedKey,
        selectItem,
        setPreviewHandler,
        setVisibleItems,
    } from '$lib/stores/wallpapers.svelte';
    import WallpaperCard from '$lib/components/wallpapers/WallpaperCard.svelte';
    import FilterChip from '$lib/components/wallpapers/FilterChip.svelte';
    import HueFilter from '$lib/components/wallpapers/HueFilter.svelte';
    import {
        getHue,
        matchesActiveHue,
        setHue,
        startHueScan,
    } from '$lib/stores/huefilter.svelte';
    import ImagePreview from '$lib/components/shared/ImagePreview.svelte';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import LoadingState from '$lib/components/shared/LoadingState.svelte';
    import ViewHeader from '$lib/components/shared/ViewHeader.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import {
        getCardSize,
        WALLPAPER_CARD_MIN_WIDTH,
    } from '$lib/stores/cardsize.svelte';
    import {getSettings} from '$lib/stores/settings.svelte';
    import {fromLocal} from '$lib/utils/wallpaper-items';
    import {computeGridWindow} from '$lib/utils/grid-window';

    let wallpapers = $derived(getLocalWallpapers());
    let isLoading = $derived(getLocalIsLoading());
    let loadError = $derived(getLocalError());
    let query = $derived(getLocalQuery());
    let sortBy = $state<'name' | 'date' | 'size'>('date');
    let sourceFilter = $state<'all' | 'camera' | 'pictures' | 'wallpapers'>(
        'all'
    );
    let filterTag = $state<string>('');
    let previewIndex = $state(-1);
    let previewSrc = $state<string>('');
    let wallpaperFolder = $derived(
        getSettings().wallpaperFolder || '~/Wallpapers'
    );

    // Viewport windowing: at 10k+ wallpapers, mounting every card freezes the
    // renderer. We measure the scroll container, compute how many rows fit,
    // and only mount the visible slice (plus a small buffer). Spacer divs at
    // top/bottom preserve scrollbar position so scrolling feels native.
    const CARD_GAP = 14; // matches gap-[14px]
    const GRID_PADDING_MOBILE = 12; // matches p-3 below 640px
    const GRID_PADDING_DESKTOP = 20; // matches sm:p-5 at 640px+
    const CARD_BORDER = 1; // 1px card border on each side
    const META_ROW_HEIGHT = 64; // the palette strip, the name line and the detail line
    const BUFFER_ROWS = 3; // rows rendered above + below the viewport

    const SORT_OPTIONS = [
        {value: 'date', label: 'Date', title: 'Newest first'},
        {value: 'name', label: 'Name', title: 'A to Z'},
        {value: 'size', label: 'Size', title: 'Largest first'},
    ] as const;

    let scrollContainer = $state<HTMLDivElement | null>(null);
    let scrollTop = $state(0);
    let containerHeight = $state(600);
    let containerWidth = $state(800);
    let measuredPadding = $state<number | null>(null);
    let gridPadding = $derived(
        measuredPadding ??
            (getIsNarrowViewport() ? GRID_PADDING_MOBILE : GRID_PADDING_DESKTOP)
    );

    onMount(() => {
        void loadLocalWallpapers();
    });

    $effect(() => {
        if (!scrollContainer) return;
        const measure = () => {
            if (!scrollContainer) return;
            containerHeight = scrollContainer.clientHeight;
            containerWidth = scrollContainer.clientWidth;
            const pl = parseFloat(getComputedStyle(scrollContainer).paddingLeft);
            measuredPadding = Number.isFinite(pl) && pl > 0 ? pl : null;
        };
        measure();
        const ro = new ResizeObserver(measure);
        ro.observe(scrollContainer);
        return () => ro.disconnect();
    });

    function handleScroll(e: Event) {
        scrollTop = (e.currentTarget as HTMLDivElement).scrollTop;
    }

    async function rescan() {
        await loadLocalWallpapers();
        showToast(
            getLocalError() ? 'Failed to rescan' : 'Wallpapers rescanned'
        );
    }

    let allLabels = $derived(getLabels());
    let allAssignments = $derived(getAssignments());

    function sourceOf(wp: {name: string}): 'camera' | 'pictures' | 'wallpapers' {
        const normalized = wp.name.replace(/\\/g, '/');
        if (normalized.startsWith('Camera/')) return 'camera';
        if (normalized.startsWith('Pictures/')) return 'pictures';
        return 'wallpapers';
    }

    let sourceCounts = $derived.by(() => {
        let camera = 0;
        let pictures = 0;
        let wallpapersCount = 0;
        for (const wp of wallpapers) {
            const src = sourceOf(wp);
            if (src === 'camera') camera++;
            else if (src === 'pictures') pictures++;
            else wallpapersCount++;
        }
        return {camera, pictures, wallpapers: wallpapersCount};
    });

    let hasMultipleSources = $derived(
        [
            sourceCounts.camera > 0,
            sourceCounts.pictures > 0,
            sourceCounts.wallpapers > 0,
        ].filter(Boolean).length > 1
    );

    // The files before the hue filter. The hue scan reads these.
    let beforeHue = $derived(
        (() => {
            let wps = [...wallpapers];

            if (sourceFilter !== 'all') {
                wps = wps.filter(wp => sourceOf(wp) === sourceFilter);
            }

            if (filterTag) {
                wps = wps.filter(wp => allAssignments[wp.path] === filterTag);
            }

            const q = query.trim().toLowerCase();
            if (q) {
                wps = wps.filter(wp => wp.name.toLowerCase().includes(q));
            }

            wps.sort((a, b) => {
                if (sortBy === 'name') return a.name.localeCompare(b.name);
                if (sortBy === 'size') return b.size - a.size;
                return b.modTime - a.modTime;
            });

            return wps;
        })()
    );
    let selectedKey = $derived(getSelectedKey());
    let hue = $derived(getHue());
    let filtered = $derived(
        hue ? beforeHue.filter(wp => matchesActiveHue(wp.path)) : beforeHue
    );

    // While a hue is on, each file with no result gets its dominant colors.
    let scanItems = $derived(hue ? beforeHue.map(fromLocal) : []);
    $effect(() => {
        if (!hue) return;
        return startHueScan(scanItems);
    });

    // The selection and the details panel read the whole filtered list, not
    // only the cards that the window mounts.
    let items = $derived(filtered.map(fromLocal));
    $effect(() => {
        setVisibleItems(items);
        return () => setVisibleItems([]);
    });

    let minCardWidth = $derived(WALLPAPER_CARD_MIN_WIDTH[getCardSize()]);
    let gridWindow = $derived(
        computeGridWindow({
            containerWidth,
            containerHeight,
            scrollTop,
            itemCount: items.length,
            minCardWidth,
            gap: CARD_GAP,
            padding: gridPadding,
            metaRowHeight: META_ROW_HEIGHT,
            cardBorder: CARD_BORDER,
            bufferRows: BUFFER_ROWS,
        })
    );
    let visibleSlice = $derived(
        items.slice(gridWindow.visibleStart, gridWindow.visibleEnd)
    );
    let topSpacer = $derived(gridWindow.topSpacer);
    let bottomSpacer = $derived(gridWindow.bottomSpacer);

    function selectWallpaper(path: string) {
        setWallpaperPath(path);
        setScreen('editor');
        showToast('Wallpaper selected — click Re-extract from wallpaper');
    }

    async function handleBrowse() {
        try {
            const {OpenFileDialog} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const path = await OpenFileDialog();
            if (path) selectWallpaper(path);
        } catch (err) {
            console.error('OpenFileDialog failed', err);
        }
    }

    async function showPreview(index: number) {
        const wp = filtered[index];
        if (!wp) return;
        const cached = getCachedFullImage(wp.path);
        previewSrc = cached || (await loadFullImage(wp.path));
        previewIndex = index;
    }

    // `Preview full-size` of the details panel opens the preview here.
    onMount(() =>
        setPreviewHandler(item => {
            const index = filtered.findIndex(wp => wp.path === item.key);
            if (index >= 0) void showPreview(index);
        })
    );
</script>

{#snippet chip(
    active: boolean,
    label: string,
    color: string,
    onclick: () => void
)}
    <button
        class="flex h-[30px] items-center gap-1.5 border px-2.5 text-[12px] transition-colors {active
            ? ''
            : 'text-fg-secondary border-border hover:text-fg-primary'}"
        style={active && color
            ? `background: ${color}24; border-color: ${color}; color: ${color};`
            : ''}
        class:text-accent={active && !color}
        class:border-accent={active && !color}
        class:bg-accent-muted={active && !color}
        aria-pressed={active}
        {onclick}
    >
        {#if color}
            <span class="h-2 w-2 shrink-0" style:background-color={color}
            ></span>
        {/if}
        {label}
    </button>
{/snippet}

<div class="flex h-full flex-col">
    <ViewHeader>
        <HueFilter items={scanItems} />
        <span class="bg-border h-4 w-px"></span>
        <span
            class="text-fg-secondary mr-2 min-w-0 max-w-[280px] truncate text-[12px]"
            title={wallpaperFolder}
            >{wallpaperFolder} · {sourceFilter !== 'all' ||
            filterTag ||
            query ||
            hue
                ? `${filtered.length.toLocaleString()} of ${wallpapers.length.toLocaleString()}`
                : wallpapers.length.toLocaleString()} images</span
        >

        <FilterChip
            label="Sort: {SORT_OPTIONS.find(o => o.value === sortBy)?.label}"
            active={sortBy !== 'date'}
            width={200}
        >
            <div
                class="-mx-3 -my-3 py-1"
                role="group"
                aria-label="Sort wallpapers"
            >
                {#each SORT_OPTIONS as opt}
                    <button
                        type="button"
                        class="hover:bg-bg-hover flex h-[30px] w-full items-center justify-between px-3 text-left text-[12px] transition-colors
                            {sortBy === opt.value
                            ? 'text-fg-primary'
                            : 'text-fg-secondary'}"
                        aria-pressed={sortBy === opt.value}
                        title={opt.title}
                        onclick={() => (sortBy = opt.value)}
                    >
                        {opt.label}
                        {#if sortBy === opt.value}
                            <svg
                                class="text-accent h-3.5 w-3.5"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="2.5"
                                aria-hidden="true"
                                ><polyline points="20 6 9 17 4 12"
                                ></polyline></svg
                            >
                        {/if}
                    </button>
                {/each}
            </div>
        </FilterChip>

        {#if hasMultipleSources}
            <span class="bg-border h-4 w-px"></span>
            <div
                class="flex flex-wrap items-center gap-1"
                role="group"
                aria-label="Filter by folder"
            >
                {@render chip(sourceFilter === 'all', 'All', '', () => (sourceFilter = 'all'))}
                {#if sourceCounts.camera > 0}
                    {@render chip(
                        sourceFilter === 'camera',
                        `Camera (${sourceCounts.camera})`,
                        '',
                        () => (sourceFilter = 'camera')
                    )}
                {/if}
                {#if sourceCounts.pictures > 0}
                    {@render chip(
                        sourceFilter === 'pictures',
                        `Pictures (${sourceCounts.pictures})`,
                        '',
                        () => (sourceFilter = 'pictures')
                    )}
                {/if}
                {#if sourceCounts.wallpapers > 0}
                    {@render chip(
                        sourceFilter === 'wallpapers',
                        `Wallpapers (${sourceCounts.wallpapers})`,
                        '',
                        () => (sourceFilter = 'wallpapers')
                    )}
                {/if}
            </div>
        {/if}

        {#if allLabels.length > 0}
            <span class="bg-border h-4 w-px"></span>
            <div class="flex flex-wrap items-center gap-1">
                {@render chip(!filterTag, 'All', '', () => (filterTag = ''))}
                {#each allLabels as label}
                    {@render chip(
                        filterTag === label.id,
                        label.name,
                        label.color,
                        () =>
                            (filterTag = filterTag === label.id ? '' : label.id)
                    )}
                {/each}
            </div>
        {/if}

        <div class="ml-auto flex shrink-0 items-center gap-2">
            <button
                class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] items-center gap-1.5 border px-3 text-[12px] font-medium transition-colors disabled:opacity-60"
                onclick={rescan}
                disabled={isLoading}
                title="Scan the wallpaper folder again"
            >
                Rescan
            </button>
            <button
                class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] items-center gap-1.5 border px-3 text-[12px] font-medium transition-colors"
                onclick={handleBrowse}
                title="Browse local files"
            >
                Browse files
            </button>
            <span class="text-fg-secondary hidden text-[12px] sm:inline"
                >Palette preview on every card</span
            >
            <CardSizeToggle />
        </div>
    </ViewHeader>

    <div
        class="flex-1 overflow-y-auto p-3 sm:p-5"
        bind:this={scrollContainer}
        onscroll={handleScroll}
    >
        {#if isLoading}
            <LoadingState message={`Scanning ${wallpaperFolder}...`} />
        {:else if loadError}
            <EmptyState
                title="Wallpaper folder unavailable"
                body={`${wallpaperFolder} could not be read. Choose another folder in Settings.`}
                actionLabel="Open settings"
                onaction={() => setActiveTab('settings')}
            >
                {#snippet icon()}
                    <svg
                        class="h-[26px] w-[26px]"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.5"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                    >
                        <path
                            d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"
                        ></path>
                        <path d="M9 12h6M12 9v6"></path>
                    </svg>
                {/snippet}
            </EmptyState>
        {:else if filtered.length === 0}
            {#if query || filterTag || hue || sourceFilter !== 'all'}
                <EmptyState
                    title={query
                        ? `No matches for "${query}"`
                        : filterTag
                          ? 'No wallpapers with this label'
                          : hue
                            ? 'No wallpapers with this color'
                            : 'No images in this folder'}
                    body="Adjust your search or filters to see more wallpapers."
                    actionLabel="Clear filters"
                    onaction={() => {
                        setLocalQuery('');
                        sourceFilter = 'all';
                        filterTag = '';
                        setHue('');
                    }}
                >
                    {#snippet icon()}
                        <SearchIcon
                            size="h-[26px] w-[26px]"
                            strokeWidth={1.5}
                        />
                    {/snippet}
                </EmptyState>
            {:else}
                <EmptyState
                    title="No wallpapers found"
                    body={`Add images to ${wallpaperFolder} (or any subfolder), or browse to pick a single file.`}
                    actionLabel="Browse for a file…"
                    onaction={handleBrowse}
                >
                    {#snippet icon()}
                        <svg
                            class="h-[26px] w-[26px]"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.5"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                        >
                            <path
                                d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"
                            ></path>
                        </svg>
                    {/snippet}
                </EmptyState>
            {/if}
        {:else}
            {#if topSpacer > 0}
                <div aria-hidden="true" style="height: {topSpacer}px"></div>
            {/if}
            <div
                class="grid gap-[14px]"
                style:grid-template-columns="repeat(auto-fill, minmax({minCardWidth}px,
                1fr))"
            >
                {#each visibleSlice as item (item.key)}
                    <WallpaperCard
                        {item}
                        selected={selectedKey === item.key}
                        onselect={() => selectItem(item.key)}
                    />
                {/each}
            </div>
            {#if bottomSpacer > 0}
                <div aria-hidden="true" style="height: {bottomSpacer}px"></div>
            {/if}
        {/if}
    </div>
</div>

<ImagePreview
    src={previewSrc}
    alt={previewIndex >= 0 ? filtered[previewIndex]?.name : ''}
    open={previewIndex >= 0}
    onclose={() => {
        previewIndex = -1;
        previewSrc = '';
    }}
    hasPrev={previewIndex > 0}
    hasNext={previewIndex < filtered.length - 1}
    onprev={() => showPreview(previewIndex - 1)}
    onnext={() => showPreview(previewIndex + 1)}
/>
