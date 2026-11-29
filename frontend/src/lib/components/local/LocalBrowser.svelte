<script lang="ts">
    import {onMount} from 'svelte';
    import {setWallpaperPath} from '$lib/stores/theme.svelte';
    import {setActiveTab, setScreen, showToast} from '$lib/stores/ui.svelte';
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

    let wallpapers = $derived(getLocalWallpapers());
    let isLoading = $derived(getLocalIsLoading());
    let loadError = $derived(getLocalError());
    let query = $derived(getLocalQuery());
    let sortBy = $state<'name' | 'date' | 'size'>('date');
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
    const GRID_PADDING = 20; // matches p-5 on the scroll container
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

    onMount(() => {
        void loadLocalWallpapers();
    });

    $effect(() => {
        if (!scrollContainer) return;
        const measure = () => {
            if (!scrollContainer) return;
            containerHeight = scrollContainer.clientHeight;
            containerWidth = scrollContainer.clientWidth;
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

    // The files before the hue filter. The hue scan reads these.
    let beforeHue = $derived(
        (() => {
            let wps = [...wallpapers];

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

    // Available width is the container minus the horizontal padding.
    let innerWidth = $derived(Math.max(0, containerWidth - GRID_PADDING * 2));
    let minCardWidth = $derived(WALLPAPER_CARD_MIN_WIDTH[getCardSize()]);
    let columns = $derived(
        Math.max(
            1,
            Math.floor((innerWidth + CARD_GAP) / (minCardWidth + CARD_GAP))
        )
    );
    let cardWidth = $derived(
        columns > 0
            ? (innerWidth - (columns - 1) * CARD_GAP) / columns
            : minCardWidth
    );
    // One row's pitch: the 16:10 image inside the border, the 2 text lines,
    // the top and bottom border, and the gap below.
    let rowHeight = $derived(
        Math.round(((cardWidth - CARD_BORDER * 2) * 10) / 16) +
            META_ROW_HEIGHT +
            CARD_BORDER * 2 +
            CARD_GAP
    );
    let totalRows = $derived(Math.ceil(items.length / columns));
    let firstVisibleRow = $derived(
        Math.max(0, Math.floor(scrollTop / rowHeight) - BUFFER_ROWS)
    );
    let lastVisibleRow = $derived(
        Math.min(
            totalRows,
            Math.ceil((scrollTop + containerHeight) / rowHeight) + BUFFER_ROWS
        )
    );
    let visibleStart = $derived(firstVisibleRow * columns);
    let visibleEnd = $derived(Math.min(items.length, lastVisibleRow * columns));
    let visibleSlice = $derived(items.slice(visibleStart, visibleEnd));
    let topSpacer = $derived(firstVisibleRow * rowHeight);
    let bottomSpacer = $derived(
        Math.max(0, (totalRows - lastVisibleRow) * rowHeight)
    );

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
            >{wallpaperFolder} · {filterTag || query || hue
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
            <span class="text-fg-secondary text-[12px]"
                >Palette preview on every card</span
            >
            <CardSizeToggle />
        </div>
    </ViewHeader>

    <div
        class="flex-1 overflow-y-auto p-5"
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
            {#if query || filterTag || hue}
                <EmptyState
                    title={query
                        ? `No matches for "${query}"`
                        : filterTag
                          ? 'No wallpapers with this label'
                          : 'No wallpapers with this color'}
                    body="Adjust your search or filters to see more wallpapers."
                    actionLabel="Clear filters"
                    onaction={() => {
                        setLocalQuery('');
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
                        selected={getSelectedKey() === item.key}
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
