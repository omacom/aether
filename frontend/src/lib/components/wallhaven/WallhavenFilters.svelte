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
    import {N_, t} from '$lib/i18n/i18n.svelte';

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

    // The position of a label is its flag in the API value. Only the label
    // is translated.
    const categoryLabels = [N_('General'), N_('Anime'), N_('People')];
    const purityLabels = [N_('SFW'), N_('Sketchy'), N_('NSFW')];
    // Active purity buttons take the color of their content rating.
    const purityActive = [
        'text-success border-success bg-success/14',
        'text-warning border-warning bg-warning/14',
        'text-destructive border-destructive bg-destructive/14',
    ];
    const OPTION = 'h-6 border px-[9px] text-[11.5px] transition-colors';
    const OPTION_OFF =
        'text-fg-secondary border-border hover:text-fg-primary hover:border-border-focus';
    // The keys are the sorting values of the API.
    const SORT_LABELS: Record<string, string> = {
        date_added: N_('Latest'),
        relevance: N_('Relevance'),
        random: N_('Random'),
        views: N_('Views'),
        favorites: N_('Favorites'),
        toplist: N_('Top List'),
    };
    const colorPresets = [
        {hex: '660000', label: N_('Red'), ariaLabel: N_('Filter Red')},
        {hex: 'cc6633', label: N_('Orange'), ariaLabel: N_('Filter Orange')},
        {hex: 'ffcc00', label: N_('Yellow'), ariaLabel: N_('Filter Yellow')},
        {hex: '006600', label: N_('Green'), ariaLabel: N_('Filter Green')},
        {hex: '336699', label: N_('Blue'), ariaLabel: N_('Filter Blue')},
        {hex: '660066', label: N_('Purple'), ariaLabel: N_('Filter Purple')},
        {hex: '000000', label: N_('Black'), ariaLabel: N_('Filter Black')},
        {hex: 'cccccc', label: N_('Gray'), ariaLabel: N_('Filter Gray')},
        {hex: 'ffffff', label: N_('White'), ariaLabel: N_('Filter White')},
    ];

    function resolutionSize(selection: string): string {
        const exact = selection.startsWith('exact:');
        const size = (exact ? selection.slice('exact:'.length) : selection)
            .split('x')
            .join(' × ');
        return `${exact ? '=' : '≥'} ${size}`;
    }

    let resolutionLabel = $derived(
        getResolutionSelection()
            ? t('Resolution {size}', {
                  size: resolutionSize(getResolutionSelection()),
              })
            : t('Resolution: Any')
    );
    let sortLabel = $derived(
        t('Sort: {order}', {
            order: SORT_LABELS[getSorting()]
                ? t(SORT_LABELS[getSorting()])
                : getSorting(),
        })
    );
    let purityText = $derived(
        purityLabels
            .filter((_, i) => getPurity()[i] === '1')
            .map(label => t(label))
            .join(' + ')
    );
    let categoryText = $derived(
        getCategories() === '111'
            ? t('All')
            : categoryLabels
                  .filter((_, i) => getCategories()[i] === '1')
                  .map(label => t(label))
                  .join(' + ')
    );

    function pickColor(hex: string) {
        setColorFilter(getColorFilter() === hex ? '' : hex);
        scheduleSearch();
    }
</script>

<ViewHeader>
    <div class="flex items-center gap-1.5">
        <span class="text-fg-secondary me-1 text-[12px]"
            >{t('Filter by color')}</span
        >
        {#each colorPresets as cp}
            <button
                type="button"
                class="h-[22px] w-[22px] border transition-shadow
                    {getColorFilter() === cp.hex
                    ? 'border-fg-primary ring-accent ring-1'
                    : 'border-border hover:border-fg-dimmed'}"
                style:background-color="#{cp.hex}"
                onclick={() => pickColor(cp.hex)}
                title={t(cp.label)}
                aria-label={t(cp.ariaLabel)}
                aria-pressed={getColorFilter() === cp.hex}
            ></button>
        {/each}
        {#if getColorFilter()}
            <button
                type="button"
                class="text-fg-secondary hover:text-fg-primary ms-1 text-[12px] transition-colors"
                onclick={() => {
                    setColorFilter('');
                    scheduleSearch();
                }}>{t('Clear')}</button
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
            title={t('Minimum avoids upscaling, exact matches dimensions')}
        >
            {t('Resolution')}
        </div>
        <select
            class="!bg-bg-primary !border-border text-fg-primary focus:!border-accent h-[30px] w-full border px-2 text-[12px] outline-none"
            value={getResolutionSelection()}
            onchange={e => {
                setResolution(e.currentTarget.value);
                scheduleSearch();
            }}
            title={t(
                'Resolution filter — minimum avoids upscaling, exact matches dimensions'
            )}
            aria-label={t('Resolution filter')}
        >
            <option value="">{t('Any resolution')}</option>
            <optgroup label={t('Minimum')}>
                {#each resolutionOptions.minimum as opt (opt.value)}
                    <option value={opt.value}>{opt.label}</option>
                {/each}
            </optgroup>
            <optgroup label={t('Exact')}>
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
                title={t('Sort order')}
                aria-label={t('Sort order')}
            >
                {#each Object.entries(SORT_LABELS) as [value, text]}
                    <option {value}>{t(text)}</option>
                {/each}
            </select>
            <button
                type="button"
                class="border-border bg-bg-primary text-fg-secondary hover:border-border-focus hover:text-fg-primary flex h-[30px] w-[30px] shrink-0 items-center justify-center border text-[14px] transition-colors"
                onclick={() => {
                    setOrder(getOrder() === 'desc' ? 'asc' : 'desc');
                    scheduleSearch();
                }}
                title={getOrder() === 'desc' ? t('Descending') : t('Ascending')}
                aria-label={t('Toggle sort direction')}
            >
                {getOrder() === 'desc' ? '↓' : '↑'}
            </button>
        </div>
    </FilterChip>

    <FilterChip
        label={t('Purity: {purity}', {purity: purityText})}
        active={getPurity() !== '100'}
    >
        <div class="flex items-center gap-1" title={t('Purity')}>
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
                    title={locked ? t('NSFW requires an API key') : ''}
                    >{t(label)}</button
                >
            {/each}
        </div>
        <label class="mt-3 flex flex-col gap-1.5">
            <span
                class="text-fg-secondary text-[12px]"
                title={t('Required for NSFW and larger result pages')}
            >
                {t('API key')}
            </span>
            <input
                type="password"
                class="bg-bg-primary border-border text-fg-primary focus:border-accent h-7 min-w-0 border px-2.5 text-[12px] outline-none transition-colors"
                placeholder={t('wallhaven API key…')}
                dir="ltr"
                value={getApiKey()}
                oninput={e => setApiKey(e.currentTarget.value)}
            />
        </label>
    </FilterChip>

    <FilterChip
        label={t('Categories: {categories}', {categories: categoryText})}
        active={getCategories() !== '111'}
    >
        <div class="flex items-center gap-1" title={t('Category')}>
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
                    aria-pressed={getCategories()[i] === '1'}>{t(label)}</button
                >
            {/each}
        </div>
    </FilterChip>

    <div class="ms-auto flex items-center gap-3">
        <span class="text-fg-secondary text-[12px]"
            >{t('Palette preview on every card')}</span
        >
        <CardSizeToggle />
    </div>
</ViewHeader>
