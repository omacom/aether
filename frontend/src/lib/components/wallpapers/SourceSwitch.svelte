<script lang="ts">
    import {
        getWallpaperSource,
        setWallpaperSource,
        type WallpaperSource,
    } from '$lib/stores/ui.svelte';
    import {getAllItems} from '$lib/stores/wallpapers.svelte';
    import {getResults as getWallhavenResults} from '$lib/stores/wallhaven.svelte';
    import {getResults as getGitHubResults} from '$lib/stores/github.svelte';
    import {getLocalLoaded, getLocalWallpapers} from '$lib/stores/local.svelte';
    import {
        getFavorites,
        getFavoritesLoaded,
    } from '$lib/stores/favorites.svelte';
    import {formatNumber, N_, t} from '$lib/i18n/i18n.svelte';

    const SOURCES: {id: WallpaperSource; label: string}[] = [
        {id: 'all', label: N_('All')},
        {id: 'wallhaven', label: 'Wallhaven'},
        {id: 'github', label: 'GitHub'},
        {id: 'local', label: N_('Local')},
        {id: 'favorites', label: N_('Favorites')},
    ];

    let source = $derived(getWallpaperSource());

    // The loaded count of each source. A source with no count has not loaded.
    function countOf(id: WallpaperSource): number | null {
        let count = 0;
        let loaded = true;
        if (id === 'all') count = getAllItems().length;
        else if (id === 'wallhaven') count = getWallhavenResults().length;
        else if (id === 'github') count = getGitHubResults().length;
        else if (id === 'local') {
            count = getLocalWallpapers().length;
            loaded = getLocalLoaded();
        } else {
            count = getFavorites().length;
            loaded = getFavoritesLoaded();
        }
        return loaded && count > 0 ? count : null;
    }

    function onKeydown(e: KeyboardEvent) {
        const step =
            e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
        if (!step) return;
        e.preventDefault();
        const index = SOURCES.findIndex(opt => opt.id === source);
        const next = SOURCES[(index + step + SOURCES.length) % SOURCES.length];
        setWallpaperSource(next.id);
        queueMicrotask(() =>
            document
                .querySelector<HTMLElement>(
                    '[data-source-switch] [aria-selected="true"]'
                )
                ?.focus()
        );
    }
</script>

<div
    class="border-border flex shrink-0 gap-[2px] border p-[2px]"
    role="tablist"
    aria-label={t('Source')}
    data-source-switch
    tabindex="-1"
    onkeydown={onKeydown}
>
    {#each SOURCES as opt}
        {@const count = countOf(opt.id)}
        <button
            type="button"
            role="tab"
            class="flex h-[28px] items-center justify-center gap-1.5 px-3 text-[12px] font-medium transition-colors duration-100
                {source === opt.id
                ? 'bg-bg-elevated text-fg-primary'
                : 'text-fg-secondary hover:text-fg-primary'}"
            aria-selected={source === opt.id}
            tabindex={source === opt.id ? 0 : -1}
            onclick={() => setWallpaperSource(opt.id)}
        >
            {t(opt.label)}
            {#if count !== null}
                <span class="text-fg-secondary font-mono text-[11px]"
                    >{formatNumber(count)}</span
                >
            {/if}
        </button>
    {/each}
</div>
