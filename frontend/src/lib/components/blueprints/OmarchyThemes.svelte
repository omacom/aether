<script lang="ts">
    import {onMount} from 'svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {
        getCachedThumbnail,
        loadThumbnail,
    } from '$lib/stores/imagecache.svelte';
    import type * as omarchy from '../../../../bindings/aether/internal/omarchy/models';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import ThemeCard from './ThemeCard.svelte';
    import ThemeCardSkeleton from './ThemeCardSkeleton.svelte';
    import {
        LIBRARY_CARD_MIN_WIDTH,
        getLibraryCardSize,
    } from '$lib/stores/cardsize.svelte';
    import {
        getOmarchyCapabilities,
        refreshOmarchyCapabilities,
    } from '$lib/stores/omarchy.svelte';
    import {
        filterByQuery,
        getLibraryQuery,
        setLibraryQuery,
        getSystemThemes,
        getSystemThemesLoading,
        loadSystemThemes,
    } from '$lib/stores/library.svelte';
    import {clearActive} from '$lib/stores/activeTheme.svelte';
    import {loadSystemThemeIntoEditor} from '$lib/actions/importActions';
    import {t} from '$lib/i18n/i18n.svelte';
    import {showWriteRefusal} from '$lib/actions/themeActions';
    import type {ThemeFileError} from '$lib/types/themeToml';

    // The theme.toml fields of a scanned theme.
    type Theme = omarchy.Theme & {
        modes?: string[];
        problem?: ThemeFileError | null;
        applyBlockedReason?: string;
    };

    let allThemes = $derived(getSystemThemes() as Theme[]);
    let themes = $derived(filterByQuery(allThemes, theme => theme.name));
    let query = $derived(getLibraryQuery());
    let isLoading = $derived(getSystemThemesLoading());
    let applyingName = $state('');
    let capabilities = $derived(getOmarchyCapabilities());

    onMount(() => {
        loadSystemThemes();
    });

    $effect(() => {
        for (const theme of themes) {
            const preview = theme.preview || theme.wallpapers?.[0];
            if (preview) loadThumbnail(preview);
        }
    });

    function slugOf(name: string): string {
        return (
            name
                .toLowerCase()
                .replace(/[^a-z0-9]+/g, '-')
                .replace(/^-+|-+$/g, '') || 'theme'
        );
    }

    async function handleApply(theme: Theme) {
        if (applyingName || !theme.canApply) return;
        applyingName = theme.name;
        try {
            const {ApplyOmarchyThemeByName} = await import(
                '../../../../bindings/aether/app'
            );
            await ApplyOmarchyThemeByName(theme.name);
            clearActive();
            await refreshOmarchyCapabilities();
            await loadSystemThemes();
            showToast(t('Applied theme: {name}', {name: theme.name}));
        } catch (error: unknown) {
            if (!showWriteRefusal(error, theme.name))
                showToast(
                    typeof error === 'string'
                        ? error
                        : error instanceof Error
                          ? error.message
                          : t('Failed to apply theme')
                );
        } finally {
            applyingName = '';
        }
    }
</script>

{#snippet tag(label: string)}
    <span
        class="border-border text-fg-secondary whitespace-nowrap border px-1.5 py-0.5 text-[10.5px]"
        >{label}</span
    >
{/snippet}

{#if isLoading}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getLibraryCardSize()
        ]}px, 1fr))"
    >
        {#each Array(8) as _, i (i)}
            <ThemeCardSkeleton />
        {/each}
    </div>
{:else if allThemes.length > 0 && themes.length === 0}
    <EmptyState
        title={t('No themes match "{query}"', {query: query.trim()})}
        actionLabel={t('Clear')}
        onaction={() => setLibraryQuery('')}
    >
        {#snippet icon()}
            <SearchIcon size="h-[26px] w-[26px]" strokeWidth={1.5} />
        {/snippet}
    </EmptyState>
{:else if themes.length === 0}
    <EmptyState
        title={t('No system themes found')}
        body={capabilities.themesDir || t('Install a theme with Omarchy.')}
    >
        {#snippet icon()}
            <svg
                class="h-6 w-6"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
            >
                <path d="M18.37 2.63a2.12 2.12 0 0 1 3 3L14 13l-4 1 1-4z"
                ></path>
                <path
                    d="M9 14.5A3.5 3.5 0 0 0 5.5 18c-1.2 0-2.5.7-2.5 2 2 0 4.5-1 5.5-3.5"
                ></path>
            </svg>
        {/snippet}
    </EmptyState>
{:else}
    <div
        class="grid gap-4"
        style:grid-template-columns="repeat(auto-fill, minmax({LIBRARY_CARD_MIN_WIDTH[
            getLibraryCardSize()
        ]}px, 1fr))"
    >
        {#each themes as theme, i (theme.name + '_' + i)}
            {@const damaged = theme.problem ?? undefined}
            {@const needsNewer =
                theme.applyBlockedReason === 'needs-newer-omarchy'}
            {@const preview = damaged
                ? undefined
                : theme.preview || theme.wallpapers?.[0]}
            {@const blocked = damaged
                ? t('Fix theme.toml to use this theme')
                : needsNewer
                  ? t('Needs a newer Omarchy to apply')
                  : ''}
            <ThemeCard
                name={theme.name}
                colors={theme.colors || []}
                thumbnail={preview ? getCachedThumbnail(preview) || '' : ''}
                slug={slugOf(theme.name)}
                meta={blocked || t('Omarchy · installed')}
                {damaged}
                editDisabledTitle={damaged ? blocked : ''}
                active={!!theme.isCurrentTheme}
                editTitle={t('Open its colors in the editor')}
                onedit={() => loadSystemThemeIntoEditor(theme)}
                applyLabel={applyingName === theme.name
                    ? t('Applying...')
                    : t('Apply')}
                applyDisabled={!!applyingName || !!blocked || !theme.canApply}
                applyTitle={blocked ||
                    (theme.canApply
                        ? t('Apply with Omarchy')
                        : t('This theme is available for editing only'))}
                onapply={() => handleApply(theme)}
            >
                {#snippet tags()}
                    {#if theme.modes?.length === 2}
                        {@render tag(t('Light and dark'))}
                    {/if}
                    {#if theme.isOverlay}
                        {@render tag(t('Overlay'))}
                    {/if}
                    {#if theme.isAetherGenerated}
                        {@render tag('Aether')}
                    {/if}
                {/snippet}
            </ThemeCard>
        {/each}
    </div>
{/if}
