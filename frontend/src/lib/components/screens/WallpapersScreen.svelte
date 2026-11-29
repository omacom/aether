<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import SourceSwitch from '$lib/components/wallpapers/SourceSwitch.svelte';
    import DetailsPanel from '$lib/components/wallpapers/DetailsPanel.svelte';
    import WallhavenBrowser from '$lib/components/wallhaven/WallhavenBrowser.svelte';
    import GitHubBrowser from '$lib/components/github/GitHubBrowser.svelte';
    import LocalBrowser from '$lib/components/local/LocalBrowser.svelte';
    import FavoritesView from '$lib/components/favorites/FavoritesView.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {getWallpaperSource} from '$lib/stores/ui.svelte';
    import {clearSelection} from '$lib/stores/wallpapers.svelte';
    import {getQuery, setQuery, search} from '$lib/stores/wallhaven.svelte';
    import {getNameFilter, setNameFilter} from '$lib/stores/github.svelte';
    import {getLocalQuery, setLocalQuery} from '$lib/stores/local.svelte';

    let source = $derived(getWallpaperSource());

    // A source change selects the first card of the new list.
    $effect(() => {
        source;
        clearSelection();
    });

    // The search field binds the store of the source. Favorites has no field.
    const FIELDS = {
        wallhaven: {
            placeholder: 'Search Wallhaven: mountains, dusk…',
            label: 'Search wallpapers',
        },
        local: {
            placeholder: 'Search name or folder…',
            label: 'Search local wallpapers',
        },
        github: {
            placeholder: 'Filter by name…',
            label: 'Filter repository files',
        },
    } as const;

    let field = $derived(
        source === 'wallhaven' || source === 'local' || source === 'github'
            ? FIELDS[source]
            : null
    );
    let text = $derived(
        source === 'wallhaven'
            ? getQuery()
            : source === 'local'
              ? getLocalQuery()
              : getNameFilter()
    );

    function onInput(value: string) {
        if (source === 'wallhaven') setQuery(value);
        else if (source === 'local') setLocalQuery(value);
        else if (source === 'github') setNameFilter(value);
    }

    // Enter starts the Wallhaven search. The other 2 sources filter as you type.
    function onSubmit(e: Event) {
        e.preventDefault();
        if (source === 'wallhaven') void search();
    }
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar title="Wallpapers">
        <SourceSwitch />
        {#snippet actions()}
            {#if field}
                <form onsubmit={onSubmit} role="search">
                    <label
                        class="bg-bg-primary border-border focus-within:border-accent text-fg-secondary flex h-[34px] w-[240px] items-center gap-2 border px-2.5 transition-colors"
                    >
                        <SearchIcon size="h-3.5 w-3.5" />
                        <input
                            type="search"
                            class="text-fg-primary min-w-0 flex-1 bg-transparent text-[13px] outline-none"
                            placeholder={field.placeholder}
                            aria-label={field.label}
                            value={text}
                            oninput={e => onInput(e.currentTarget.value)}
                        />
                    </label>
                </form>
            {/if}
        {/snippet}
    </TopBar>
    <div class="flex min-h-0 flex-1">
        <div class="min-w-0 flex-1">
            {#key source}
                {#if source === 'github'}
                    <GitHubBrowser />
                {:else if source === 'local'}
                    <LocalBrowser />
                {:else if source === 'favorites'}
                    <FavoritesView />
                {:else}
                    <WallhavenBrowser />
                {/if}
            {/key}
        </div>
        <DetailsPanel />
    </div>
</div>
