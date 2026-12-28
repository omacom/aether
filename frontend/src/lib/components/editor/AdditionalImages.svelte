<script lang="ts">
    import {
        getAdditionalImages,
        addAdditionalImage,
        removeAdditionalImage,
        swapMainWithAdditional,
    } from '$lib/stores/theme.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';
    import {t} from '$lib/i18n/i18n.svelte';
    import {
        getShownMode,
        getWallpaperScope,
    } from '$lib/stores/themeDocument.svelte';
    import {scopeLabel} from './wallpaper-scope';

    let thumbnails = $state<Record<string, string>>({});

    $effect(() => {
        const images = getAdditionalImages();
        for (const img of images) {
            if (!thumbnails[img]) loadThumb(img);
        }
    });

    async function loadThumb(path: string) {
        try {
            const {GetThumbnail, ReadImageAsDataURL} = await import(
                '../../../../bindings/aether/app'
            );
            const thumbPath = await GetThumbnail(path);
            const dataUrl = await ReadImageAsDataURL(thumbPath);
            thumbnails = {...thumbnails, [path]: dataUrl};
        } catch {
            try {
                const {ReadImageAsDataURL} = await import(
                    '../../../../bindings/aether/app'
                );
                const dataUrl = await ReadImageAsDataURL(path);
                thumbnails = {...thumbnails, [path]: dataUrl};
            } catch {}
        }
    }

    async function handleAdd() {
        try {
            const {OpenFileDialog} = await import(
                '../../../../bindings/aether/app'
            );
            const path = await OpenFileDialog();
            if (path) {
                showToast(
                    addAdditionalImage(path)
                        ? t('Image added')
                        : t(
                              'Skipped: the theme already has a wallpaper with that filename'
                          )
                );
            }
        } catch {
            showToast(t('Could not open the image. Choose another file.'));
        }
    }

    function handleRemove(path: string) {
        removeAdditionalImage(path);
        const copy = {...thumbnails};
        delete copy[path];
        thumbnails = copy;
    }

    function handleSetAsMain(path: string) {
        swapMainWithAdditional(path);
        showToast(t('Set as main wallpaper'));
    }
</script>

<section class="bg-bg-secondary border-border border">
    <div class="border-border flex items-center gap-2 border-b px-3.5 py-3">
        <h3 class="text-fg-primary text-[13px] font-semibold">
            {t('Additional images')}
        </h3>
        <span class="text-fg-secondary truncate text-[11.5px]"
            >{t('Blend colors with Extract all')}</span
        >
    </div>

    <div
        class="grid gap-2 px-3.5 pb-3.5 pt-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,160px),1fr))]"
    >
        <!-- Unkeyed on purpose. A keyed each throws on a repeated path,
             and that error stopped every later effect (issue #130). -->
        {#each getAdditionalImages() as img}
            {@const scope = getWallpaperScope(img)}
            {@const remove = !scope
                ? t('Remove image')
                : getShownMode() === 'light'
                  ? t('Remove from the light palette')
                  : t('Remove from the dark palette')}
            <div
                class="border-border group relative aspect-video overflow-hidden border bg-black"
            >
                {#if thumbnails[img]}
                    <img
                        src={thumbnails[img]}
                        alt=""
                        class="block h-full w-full object-cover"
                    />
                {:else}
                    <div class="flex h-full w-full items-center justify-center">
                        <span class="text-[11px] text-white/60"
                            >{t('Loading…')}</span
                        >
                    </div>
                {/if}
                <button
                    class="absolute start-1 top-1 flex h-[22px] items-center bg-black/55 px-1.5 text-[10.5px] font-medium text-white opacity-0 transition-opacity hover:bg-black/80 focus-visible:opacity-100 group-hover:opacity-100"
                    onclick={() => handleSetAsMain(img)}
                    aria-label={t('Set as main wallpaper')}
                    title={t('Set as main wallpaper')}>{t('Set main')}</button
                >
                <button
                    class="absolute end-1 top-1 flex h-[22px] w-[22px] items-center justify-center bg-black/55 text-white transition-colors hover:bg-black/80"
                    onclick={() => handleRemove(img)}
                    aria-label={remove}
                    title={remove}
                >
                    <CloseIcon size="h-[11px] w-[11px]" />
                </button>
                {#if scope}
                    <span
                        class="bg-overlay text-overlay-fg pointer-events-none absolute bottom-1 start-1 max-w-[calc(100%-8px)] px-1.5 py-0.5 text-[11px] font-semibold"
                        data-scope={scope}>{t(scopeLabel(scope))}</span
                    >
                {/if}
            </div>
        {/each}
        <button
            class="border-border-focus text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex min-h-10 items-center justify-center gap-1.5 border border-dashed text-[12px] transition-colors"
            onclick={handleAdd}
            title={t('Add an image to blend into Extract all')}
        >
            <svg
                class="h-4 w-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                aria-hidden="true"><path d="M12 5v14M5 12h14"></path></svg
            >
            {t('Add image')}
        </button>
    </div>
</section>
