<script lang="ts">
    import {untrack} from 'svelte';
    import LazyImage from '$lib/components/shared/LazyImage.svelte';
    import {
        getCachedThumbnail,
        hasThumbnailFailed,
        loadGitHubThumbnail,
    } from '$lib/stores/imagecache.svelte';
    import {observeIntersection} from '$lib/utils/intersection';
    import type {ThumbRef} from '$lib/utils/wallpaper-items';
    import {t} from '$lib/i18n/i18n.svelte';

    // The image of a card or of the details panel. A card loads its image
    // when it comes into view. The panel passes `eager`.
    let {
        thumb,
        alt = '',
        eager = false,
    }: {thumb: ThumbRef; alt?: string; eager?: boolean} = $props();

    let element = $state<HTMLDivElement | null>(null);
    let inView = $state(false);
    let githubUrl = $derived(thumb.kind === 'github' ? thumb.url : '');
    let githubSrc = $derived(
        githubUrl ? getCachedThumbnail(githubUrl) : undefined
    );
    let githubFailed = $derived(
        githubUrl ? hasThumbnailFailed(githubUrl) : false
    );

    // Gate the remote <img> on the viewport so that cards that scrolled past
    // release their decoded image memory.
    $effect(() => {
        if (!element || thumb.kind === 'local') return;
        return observeIntersection(
            element,
            entry => {
                inView = entry.isIntersecting;
                // The observer can call this while the effect runs. Untrack the
                // load, or a failed load would start the effect again.
                if (entry.isIntersecting && githubUrl && !githubSrc)
                    untrack(() => void loadGitHubThumbnail(githubUrl));
            },
            {rootMargin: '600px 0px'}
        );
    });

    $effect(() => {
        if (eager && githubUrl && !githubSrc && !githubFailed)
            untrack(() => void loadGitHubThumbnail(githubUrl));
    });
</script>

<div bind:this={element} class="bg-bg-primary h-full w-full">
    {#if thumb.kind === 'local'}
        <LazyImage path={thumb.path} {alt} />
    {:else if thumb.kind === 'wallhaven'}
        {#if inView || eager}
            <img
                src={thumb.url}
                {alt}
                class="h-full w-full object-cover"
                loading="lazy"
            />
        {/if}
    {:else if githubSrc}
        <img src={githubSrc} {alt} class="h-full w-full object-cover" />
    {:else}
        <span
            class="text-fg-secondary flex h-full w-full items-center justify-center font-mono text-[10px]"
            >{githubFailed
                ? t('Preview unavailable')
                : t('Loading preview…')}</span
        >
    {/if}
</div>
