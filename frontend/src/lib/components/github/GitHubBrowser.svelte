<script lang="ts">
    import {onDestroy, onMount} from 'svelte';
    import WallpaperCard from '$lib/components/wallpapers/WallpaperCard.svelte';
    import FilterChip from '$lib/components/wallpapers/FilterChip.svelte';
    import HueFilter from '$lib/components/wallpapers/HueFilter.svelte';
    import {
        getHue,
        matchesActiveHue,
        setHue,
        startHueScan,
        withLoadedThumbnails,
    } from '$lib/stores/huefilter.svelte';
    import {
        getCardSize,
        WALLPAPER_CARD_MIN_WIDTH,
    } from '$lib/stores/cardsize.svelte';
    import {
        getSelectedKey,
        selectItem,
        setPreviewHandler,
        setVisibleItems,
    } from '$lib/stores/wallpapers.svelte';
    import {fromGitHub} from '$lib/utils/wallpaper-items';
    import CardSizeToggle from '$lib/components/shared/CardSizeToggle.svelte';
    import EmptyState from '$lib/components/shared/EmptyState.svelte';
    import LoadingState from '$lib/components/shared/LoadingState.svelte';
    import ViewHeader from '$lib/components/shared/ViewHeader.svelte';
    import ImagePreview from '$lib/components/shared/ImagePreview.svelte';
    import type * as githubsource from '../../../../bindings/aether/internal/githubsource/models';
    import {showToast} from '$lib/stores/ui.svelte';
    import {loadFullImage} from '$lib/stores/imagecache.svelte';
    import {
        getURL,
        getResults,
        getIsLoading,
        getError,
        getCanGoUp,
        getCurrentFolder,
        getNameFilter,
        setNameFilter,
        setURL,
        fetchImages,
        navigateToDir as storeNavigateToDir,
        goUp as storeGoUp,
    } from '$lib/stores/github.svelte';
    import {t, tn} from '$lib/i18n/i18n.svelte';

    type ImageInfo = githubsource.ImageInfo;

    const SAVED_REPOS_KEY = 'aether-saved-repos';

    type SavedRepo = {name: string; url: string};

    function loadSavedRepos(): SavedRepo[] {
        try {
            const saved = JSON.parse(
                localStorage.getItem(SAVED_REPOS_KEY) || '[]'
            );
            return Array.isArray(saved)
                ? saved
                      .filter(
                          repo =>
                              typeof repo?.name === 'string' &&
                              typeof repo?.url === 'string'
                      )
                      .slice(0, 32)
                : [];
        } catch {
            return [];
        }
    }

    function saveRepos(repos: SavedRepo[]) {
        try {
            localStorage.setItem(
                SAVED_REPOS_KEY,
                JSON.stringify(repos.slice(0, 32))
            );
        } catch {
            showToast(t('Could not save repository preferences'));
        }
    }

    let urlInput = $state(getURL());
    let previewIndex = $state(-1);
    let previewSrc = $state('');
    let previewSequence = 0;
    onDestroy(() => previewSequence++);
    let savedRepos = $state<SavedRepo[]>(loadSavedRepos());
    let savedReposOpen = $state(false);

    let nameFilter = $derived(getNameFilter());
    let scrollEl = $state<HTMLDivElement | null>(null);

    // Start every folder at the top, with no filter from the previous one.
    // A fast response can replace the list before the browser shrinks the
    // scroll area, so the old offset stays unless it is reset here.
    $effect(() => {
        getURL();
        setNameFilter('');
        if (scrollEl) scrollEl.scrollTop = 0;
    });

    let results = $derived(getResults());
    let isLoading = $derived(getIsLoading());
    let error = $derived(getError());
    let namedResults = $derived(
        nameFilter
            ? results.filter(i =>
                  i.name.toLowerCase().includes(nameFilter.toLowerCase())
              )
            : results
    );
    // A hue shows files only. A folder has no colors.
    let hue = $derived(getHue());
    let filteredResults = $derived(
        hue
            ? namedResults.filter(
                  i => i.type === 'file' && matchesActiveHue(i.url)
              )
            : namedResults
    );
    // The scan reads only the images whose thumbnail already loaded. An image
    // that no card showed yet does not show while a hue is on.
    let scanItems = $derived(
        hue
            ? withLoadedThumbnails(
                  namedResults.filter(i => i.type === 'file').map(fromGitHub)
              )
            : []
    );
    $effect(() => {
        if (!hue) return;
        return startHueScan(scanItems);
    });
    let fileResults = $derived(filteredResults.filter(i => i.type === 'file'));
    let dirResults = $derived(filteredResults.filter(i => i.type === 'dir'));
    let countText = $derived(
        dirResults.length > 0
            ? tn(
                  '{shown} / {total}, {count} dir',
                  '{shown} / {total}, {count} dirs',
                  dirResults.length,
                  {shown: fileResults.length, total: results.length}
              )
            : t('{shown} / {total}', {
                  shown: fileResults.length,
                  total: results.length,
              })
    );

    let selectedKey = $derived(getSelectedKey());
    let canGoUp = $derived(getCanGoUp());

    let currentFolder = $derived(getCurrentFolder());

    // The selection and the details panel read the files that the grid shows.
    let fileItems = $derived(fileResults.map(fromGitHub));
    $effect(() => {
        setVisibleItems(fileItems);
        return () => setVisibleItems([]);
    });
    onMount(() =>
        setPreviewHandler(item => {
            const index = fileResults.findIndex(f => f.url === item.key);
            if (index >= 0) void showPreview(index);
        })
    );

    let currentIsSaved = $derived(savedRepos.some(r => r.url === getURL()));

    function handleSubmit() {
        closePreview();
        setURL(urlInput);
        fetchImages();
    }

    function handleKeydown(e: KeyboardEvent) {
        if (e.key === 'Enter') handleSubmit();
    }

    function handleNavigate(dir: ImageInfo) {
        closePreview();
        storeNavigateToDir(dir.name, dir.htmlURL);
        urlInput = getURL();
    }

    function handleGoUp() {
        closePreview();
        storeGoUp();
        urlInput = getURL();
    }

    function closePreview() {
        previewSequence++;
        previewIndex = -1;
        previewSrc = '';
    }

    async function showPreview(index: number) {
        const image = fileResults[index];
        if (!image) return;
        const sequence = ++previewSequence;
        previewIndex = index;
        previewSrc = '';
        try {
            const {DownloadWallpaper} = await import(
                '../../../../bindings/aether/app'
            );
            const path = await DownloadWallpaper(image.url);
            const source = await loadFullImage(path);
            if (
                sequence === previewSequence &&
                fileResults[index]?.url === image.url
            )
                previewSrc = source;
        } catch {
            if (sequence === previewSequence) {
                closePreview();
                showToast(t('Could not load the wallpaper preview'));
            }
        }
    }

    function toggleSaveRepo() {
        const current = getURL();
        if (!current.trim()) return;
        let repos = loadSavedRepos();
        const idx = repos.findIndex(r => r.url === current);
        if (idx >= 0) {
            repos.splice(idx, 1);
            showToast(t('Removed from saved repos'));
        } else {
            let name = current.replace(/\/+$/, '');
            try {
                const parsed = new URL(current);
                const segs = parsed.pathname
                    .replace(/\/+$/, '')
                    .split('/')
                    .filter(Boolean);
                if (segs.length >= 2) {
                    name = `${segs[0]}/${segs[1]}`;
                } else {
                    name = segs[segs.length - 1] || current;
                }
            } catch {}
            repos.push({name, url: current});
            showToast(t('Repo saved'));
        }
        saveRepos(repos);
        savedRepos = repos;
    }

    function loadSavedRepo(url: string) {
        closePreview();
        setURL(url);
        urlInput = url;
        savedReposOpen = false;
        fetchImages();
    }

    function removeSavedRepo(event: MouseEvent, url: string) {
        event.stopPropagation();
        let repos = loadSavedRepos();
        repos = repos.filter(r => r.url !== url);
        saveRepos(repos);
        savedRepos = repos;
    }
</script>

<div class="flex h-full flex-col">
    <ViewHeader>
        <HueFilter items={scanItems} />
        <span class="bg-border h-4 w-px"></span>
        <button
            class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] w-[30px] shrink-0 items-center justify-center border transition-colors disabled:opacity-35"
            onclick={handleGoUp}
            disabled={!canGoUp}
            title={t('Go to parent directory')}
            aria-label={t('Go to parent directory')}
            ><svg
                class="h-3.5 w-3.5"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"><path d="m6 12 6-6 6 6M12 6v14" /></svg
            ></button
        >
        <FilterChip
            label={t('Saved repos')}
            ariaLabel={t('Saved repositories')}
            active={currentIsSaved}
            width={280}
            bind:open={savedReposOpen}
        >
            <div class="-mx-3 -my-3 py-1">
                <div class="flex items-center justify-between px-3 pb-1 pt-1.5">
                    <span
                        class="text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]"
                        >{t('Saved repos')}</span
                    >
                    <button
                        class="text-accent hover:text-accent-hover text-[11px] transition-colors"
                        onclick={toggleSaveRepo}
                        title={currentIsSaved
                            ? t('Remove current from saved')
                            : t('Save current repo')}
                    >
                        {currentIsSaved ? t('Remove') : t('+ Save current')}
                    </button>
                </div>
                {#if savedRepos.length === 0}
                    <div class="text-fg-secondary px-3 py-2.5 text-[11.5px]">
                        {t('No saved repos yet')}
                    </div>
                {:else}
                    {#each savedRepos as repo}
                        <div
                            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] w-full cursor-pointer items-center gap-2 px-3 text-start text-[12px] transition-colors"
                            role="button"
                            tabindex="0"
                            onclick={() => loadSavedRepo(repo.url)}
                            onkeydown={e => {
                                if (
                                    e.target === e.currentTarget &&
                                    (e.key === 'Enter' || e.key === ' ')
                                ) {
                                    e.preventDefault();
                                    loadSavedRepo(repo.url);
                                }
                            }}
                        >
                            <span class="min-w-0 flex-1 truncate"
                                >{repo.name}</span
                            >
                            <button
                                class="text-fg-secondary hover:text-destructive flex h-5 w-5 shrink-0 items-center justify-center transition-colors"
                                onclick={e => removeSavedRepo(e, repo.url)}
                                aria-label={t('Remove {name}', {
                                    name: repo.name,
                                })}
                                title={t('Remove')}
                                ><svg
                                    class="h-3 w-3"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    stroke-width="2.4"
                                    stroke-linecap="round"
                                    aria-hidden="true"
                                    ><path d="M18 6L6 18M6 6l12 12"></path></svg
                                ></button
                            >
                        </div>
                    {/each}
                {/if}
            </div>
        </FilterChip>
        <input
            type="url"
            aria-label={t('GitHub repository URL')}
            dir="ltr"
            bind:value={urlInput}
            placeholder="https://github.com/owner/repo"
            class="bg-bg-primary text-fg-primary border-border focus:border-accent h-[30px] min-w-[200px] flex-[2] border px-2.5 text-[12px] outline-none transition-colors"
            onkeydown={handleKeydown}
        />
        <button
            class="bg-accent hover:bg-accent-hover text-accent-fg h-[30px] shrink-0 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
            onclick={handleSubmit}
            disabled={isLoading || !urlInput.trim()}
        >
            {isLoading ? t('Loading…') : t('Fetch')}
        </button>
        {#if currentFolder}
            <span
                class="border-border text-fg-secondary flex h-[30px] max-w-[240px] items-center border px-2.5 font-mono text-[11.5px]"
                title={currentFolder}
                dir="ltr"><span class="truncate">{currentFolder}/</span></span
            >
        {/if}
        <div class="ms-auto flex shrink-0 items-center gap-3">
            {#if results.length > 0}
                <span class="text-fg-secondary text-[12px] tabular-nums"
                    >{countText}</span
                >
            {/if}
            <span class="text-fg-secondary text-[12px]"
                >{t('Palette preview on every card')}</span
            >
            <CardSizeToggle />
        </div>
    </ViewHeader>

    <div bind:this={scrollEl} class="flex-1 overflow-y-auto p-5">
        {#if isLoading}
            <LoadingState message={t('Fetching from GitHub…')} />
        {:else if error}
            <EmptyState
                title={t('Failed to load')}
                body={error}
                actionLabel={t('Retry')}
                onaction={handleSubmit}
            />
        {:else if filteredResults.length === 0 && results.length === 0}
            <EmptyState
                title={t('Nothing to show')}
                body={t(
                    'Enter a GitHub repository URL above and click Fetch to browse wallpapers and directories.'
                )}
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
                        <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path>
                        <path
                            d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"
                        ></path>
                    </svg>
                {/snippet}
            </EmptyState>
        {:else if filteredResults.length === 0 && results.length > 0}
            <EmptyState
                title={t('No images match filter')}
                body={t('Try a different name or clear the filter.')}
                actionLabel={t('Clear filter')}
                onaction={() => {
                    setNameFilter('');
                    setHue('');
                }}
            />
        {:else}
            <div
                class="grid gap-[14px]"
                style:grid-template-columns="repeat(auto-fill, minmax({WALLPAPER_CARD_MIN_WIDTH[
                    getCardSize()
                ]}px, 1fr))"
            >
                {#each filteredResults as item (item.path)}
                    {#if item.type === 'dir'}
                        <button
                            class="bg-bg-secondary border-border hover:border-border-focus group flex cursor-pointer flex-col border text-start transition-colors duration-100"
                            onclick={() => handleNavigate(item)}
                            type="button"
                            aria-label={t('Open directory {name}', {
                                name: item.name,
                            })}
                        >
                            <div
                                class="bg-bg-primary text-fg-secondary group-hover:text-fg-primary flex aspect-[16/10] w-full items-center justify-center transition-colors"
                            >
                                <svg
                                    class="h-9 w-9"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    stroke-width="1.5"
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                >
                                    <path
                                        d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"
                                    />
                                </svg>
                            </div>
                            <div
                                class="flex h-[56px] w-full flex-col justify-center gap-0.5 px-3"
                            >
                                <span
                                    class="text-fg-primary truncate text-[13px] font-semibold"
                                    title={item.name}
                                    ><bdi dir="ltr">{item.name}/</bdi></span
                                >
                                <span
                                    class="text-fg-secondary font-mono text-[11px]"
                                    >{t('Folder')}</span
                                >
                            </div>
                        </button>
                    {:else}
                        {@const wallpaperItem = fromGitHub(item)}
                        <WallpaperCard
                            item={wallpaperItem}
                            selected={selectedKey === wallpaperItem.key}
                            onselect={() => selectItem(wallpaperItem.key)}
                        />
                    {/if}
                {/each}
            </div>
        {/if}
    </div>
</div>

<ImagePreview
    src={previewSrc}
    alt={previewIndex >= 0 ? fileResults[previewIndex]?.name : ''}
    open={previewIndex >= 0}
    onclose={closePreview}
    hasPrev={previewIndex > 0}
    hasNext={previewIndex < fileResults.length - 1}
    onprev={() => showPreview(previewIndex - 1)}
    onnext={() => showPreview(previewIndex + 1)}
/>
