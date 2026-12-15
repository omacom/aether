<script lang="ts">
    import {untrack} from 'svelte';
    import {getWallpaperPath} from '$lib/stores/theme.svelte';
    import {
        requestPreview,
        cancelPreview,
        getPreview,
    } from '$lib/stores/previews.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    type Dominant = {hex: string; weight: number};

    let wallpaper = $derived(getWallpaperPath());
    let key = $derived(wallpaper ? `dominant:${wallpaper}` : '');
    let colors = $derived(key ? getPreview<Dominant[]>(key) : undefined);

    // The Extract tab mounts this block, so the request starts when the tab
    // shows. The queue caches the result, so a return to the tab calls no
    // method again.
    $effect(() => {
        const path = wallpaper;
        const k = key;
        if (!path) return;
        // `requestPreview` reads the result record. An untracked call keeps
        // the effect from running again after each preview result.
        untrack(() =>
            requestPreview(
                k,
                async () => {
                    const {GetDominantColors} = await import(
                        '../../../../wailsjs/go/main/App'
                    );
                    return GetDominantColors(path);
                },
                {priority: 'high'}
            )
        );
        return () => cancelPreview(k);
    });
</script>

{#if wallpaper}
    <section class="flex flex-col gap-2.5" aria-label={t('Found in wallpaper')}>
        <h3
            class="text-fg-secondary text-[11px] font-semibold uppercase tracking-[0.08em]"
        >
            {t('Found in wallpaper')}
        </h3>
        <div
            class="bg-bg-surface flex h-[22px] w-full"
            data-found-bar
            role="img"
            aria-label={colors
                ? t('Dominant colors: {colors}', {
                      colors: colors.map(c => c.hex).join(', '),
                  })
                : t('Dominant colors')}
        >
            {#each colors ?? [] as c (c.hex)}
                <span
                    class="min-w-0"
                    title={c.hex}
                    style:flex={c.weight}
                    style:background-color={c.hex}
                    data-found-segment
                ></span>
            {/each}
        </div>
        <div
            class="text-fg-secondary flex justify-between font-mono text-[10.5px]"
        >
            <span>{t('dominant')}</span>
            <span>{t('accents')}</span>
        </div>
    </section>
{/if}
