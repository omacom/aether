<script lang="ts">
    import {onDestroy} from 'svelte';
    import {
        getCategories,
        toggleCategory,
        getPurity,
        togglePurity,
        getSorting,
        setSorting,
        getOrder,
        setOrder,
        getResolutionSelection,
        getDetectedResolution,
        setResolution,
        getColorFilter,
        setColorFilter,
        getApiKey,
        setApiKey,
        search,
    } from '$lib/stores/wallhaven.svelte';
    import FilterChip from '$lib/components/wallpapers/FilterChip.svelte';
    import ViewHeader from '$lib/components/shared/ViewHeader.svelte';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import {buildResolutionOptions} from '$lib/utils/wallhaven-resolutions';
    import {debounce} from '$lib/utils/debounce';

    const resolutionOptions = $derived(
        buildResolutionOptions(
            getDetectedResolution(),
            getResolutionSelection()
        )
    );

    // The filter bar has no Search button. A change of a filter starts the
    // search. The delay joins quick changes, such as 2 category toggles.
    const scheduleSearch = debounce(() => void search(), 350);
    onDestroy(() => scheduleSearch.cancel());

    const categoryLabels = ['General', 'Anime', 'People'];
    const purityLabels = ['SFW', 'Sketchy', 'NSFW'];
    // Active purity buttons take the color of their content rating.
    const purityActive = [
        'text-success border-success bg-success/14',
        'text-warning border-warning bg-warning/14',
        'text-destructive border-destructive bg-destructive/14',
    ];
    const OPTION = 'h-6 border px-[9px] text-[11.5px] transition-colors';
    const OPTION_OFF =
        'text-fg-secondary border-border hover:text-fg-primary hover:border-border-focus';
    const SORT_LABELS: Record<string, string> = {
        date_added: 'Latest',
        relevance: 'Relevance',
        random: 'Random',
        views: 'Views',
        favorites: 'Favorites',
        toplist: 'Top List',
    };
    const colorPresets = [
        {hex: '660000', label: 'Red'},
        {hex: 'cc6633', label: 'Orange'},
        {hex: 'ffcc00', label: 'Yellow'},
        {hex: '006600', label: 'Green'},
        {hex: '336699', label: 'Blue'},
        {hex: '660066', label: 'Purple'},
        {hex: '000000', label: 'Black'},
        {hex: 'cccccc', label: 'Gray'},
        {hex: 'ffffff', label: 'White'},
    ];

    function resolutionText(selection: string): string {
        if (!selection) return 'Any';
        const exact = selection.startsWith('exact:');
        const size = (exact ? selection.slice('exact:'.length) : selection)
            .split('x')
            .join(' × ');
        return `${exact ? '=' : '≥'} ${size}`;
    }

    let resolutionLabel = $derived(
        `Resolution${getResolutionSelection() ? ' ' : ': '}${resolutionText(getResolutionSelection())}`
    );
    let sortLabel = $derived(
        `Sort: ${SORT_LABELS[getSorting()] ?? getSorting()}`
    );
    let purityText = $derived(
        purityLabels.filter((_, i) => getPurity()[i] === '1').join(' + ')
    );
    let categoryText = $derived(
        getCategories() === '111'
            ? 'All'
            : categoryLabels
                  .filter((_, i) => getCategories()[i] === '1')
                  .join(' + ')
    );

    function pickColor(hex: string) {
        setColorFilter(getColorFilter() === hex ? '' : hex);
        scheduleSearch();
    }
</script>

<ViewHeader>
    <div class="flex items-center gap-1.5">
        <span class="text-fg-secondary mr-1 text-[12px]">Filter by color</span>
        {#each colorPresets as cp}
            <button
                type="button"
                class="h-[22px] w-[22px] border transition-shadow
                    {getColorFilter() === cp.hex
                    ? 'border-fg-primary ring-accent ring-1'
                    : 'border-border hover:border-fg-dimmed'}"
                style:background-color="#{cp.hex}"
                onclick={() => pickColor(cp.hex)}
                title={cp.label}
                aria-label="Filter {cp.label}"
                aria-pressed={getColorFilter() === cp.hex}
            ></button>
        {/each}
        {#if getColorFilter()}
            <button
                type="button"
                class="text-fg-secondary hover:text-fg-primary ml-1 text-[12px] transition-colors"
                onclick={() => {
                    setColorFilter('');
                    scheduleSearch();
                }}>Clear</button
            >
        {/if}
    </div>

    <span class="bg-border h-4 w-px"></span>

    <FilterChip
        label={resolutionLabel}
        active={getResolutionSelection() !== ''}
    >
        <div
            class="text-fg-secondary mb-2 text-[12px]"
            title="Minimum avoids upscaling, exact matches dimensions"
        >
            Resolution
        </div>
        <select
            class="!bg-bg-primary !border-border text-fg-primary focus:!border-accent h-[30px] w-full border px-2 text-[12px] outline-none"
            value={getResolutionSelection()}
            onchange={e => {
                setResolution(e.currentTarget.value);
                scheduleSearch();
            }}
            title="Resolution filter — minimum avoids upscaling, exact matches dimensions"
            aria-label="Resolution filter"
        >
            <option value="">Any resolution</option>
            <optgroup label="Minimum">
                {#each resolutionOptions.minimum as opt (opt.value)}
                    <option value={opt.value}>{opt.label}</option>
                {/each}
            </optgroup>
            <optgroup label="Exact">
                {#each resolutionOptions.exact as opt (opt.value)}
                    <option value={opt.value}>{opt.label}</option>
                {/each}
            </optgroup>
        </select>
    </FilterChip>

    <FilterChip
        label={sortLabel}
        active={getSorting() !== 'date_added' || getOrder() !== 'desc'}
    >
        <div class="flex items-center gap-2">
            <select
                class="!bg-bg-primary !border-border text-fg-primary focus:!border-accent h-[30px] min-w-0 flex-1 border px-2 text-[12px] outline-none"
                value={getSorting()}
                onchange={e => {
                    setSorting(e.currentTarget.value);
                    scheduleSearch();
                }}
                title="Sort order"
                aria-label="Sort order"
            >
                {#each Object.entries(SORT_LABELS) as [value, text]}
                    <option {value}>{text}</option>
                {/each}
            </select>
            <button
                type="button"
                class="border-border bg-bg-primary text-fg-secondary hover:border-border-focus hover:text-fg-primary flex h-[30px] w-[30px] shrink-0 items-center justify-center border text-[14px] transition-colors"
                onclick={() => {
                    setOrder(getOrder() === 'desc' ? 'asc' : 'desc');
                    scheduleSearch();
                }}
                title={getOrder() === 'desc' ? 'Descending' : 'Ascending'}
                aria-label="Toggle sort direction"
            >
                {getOrder() === 'desc' ? '↓' : '↑'}
            </button>
        </div>
    </FilterChip>

    <FilterChip label={`Purity: ${purityText}`} active={getPurity() !== '100'}>
        <div class="flex items-center gap-1" title="Purity">
            {#each purityLabels as label, i}
                {@const locked = i === 2 && !getApiKey()}
                <button
                    type="button"
                    class="{OPTION} {locked
                        ? 'text-fg-secondary border-border cursor-not-allowed opacity-50'
                        : getPurity()[i] === '1'
                          ? purityActive[i]
                          : OPTION_OFF}"
                    onclick={() => {
                        togglePurity(i);
                        scheduleSearch();
                    }}
                    aria-pressed={getPurity()[i] === '1'}
                    title={locked ? 'NSFW requires an API key' : ''}
                    >{label}</button
                >
            {/each}
        </div>
        <label class="mt-3 flex flex-col gap-1.5">
            <span
                class="text-fg-secondary text-[12px]"
                title="Required for NSFW and larger result pages"
            >
                API key
            </span>
            <input
                type="password"
                class="bg-bg-primary border-border text-fg-primary focus:border-accent h-7 min-w-0 border px-2.5 text-[12px] outline-none transition-colors"
                placeholder="wallhaven API key…"
                value={getApiKey()}
                oninput={e => setApiKey(e.currentTarget.value)}
            />
        </label>
    </FilterChip>

    <FilterChip
        label={`Categories: ${categoryText}`}
        active={getCategories() !== '111'}
    >
        <div class="flex items-center gap-1" title="Category">
            {#each categoryLabels as label, i}
                <button
                    type="button"
                    class="{OPTION} {getCategories()[i] === '1'
                        ? 'text-accent border-accent bg-accent-muted'
                        : OPTION_OFF}"
                    onclick={() => {
                        toggleCategory(i);
                        scheduleSearch();
                    }}
                    aria-pressed={getCategories()[i] === '1'}>{label}</button
                >
            {/each}
        </div>
    </FilterChip>

    <div class="ml-auto flex items-center gap-3">
        <span class="text-fg-secondary text-[12px]"
            >Palette preview on every card</span
        >
        <CardSizeToggle />
    </div>
</ViewHeader>
