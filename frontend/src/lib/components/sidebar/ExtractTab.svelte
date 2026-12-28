<script lang="ts">
    import Segmented from '$lib/components/shared/Segmented.svelte';
    import ExtractionModeSelect from './ExtractionModeSelect.svelte';
    import FoundInWallpaper from './FoundInWallpaper.svelte';
    import {
        getLightMode,
        changePaletteMode,
        isWallpaperSource,
        getWallpaperPath,
        getIsExtracting,
    } from '$lib/stores/theme.svelte';
    import {extractColors} from '$lib/actions/themeActions';
    import {hasTwoPalettes} from '$lib/stores/themeDocument.svelte';
    import {getOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let lightMode = $derived(getLightMode());
    let hasWallpaper = $derived(!!getWallpaperPath());
    let extracting = $derived(getIsExtracting());

    let paletteModes = $derived([
        {value: 'dark', label: t('Dark'), title: t('Use a dark background')},
        {value: 'light', label: t('Light'), title: t('Use a light background')},
    ] as const);
</script>

<div class="flex flex-col gap-5 px-4 py-[18px]">
    <!-- A theme with two palettes picks its mode in the theme bar. -->
    {#if !hasTwoPalettes()}
        <section class="flex flex-col gap-2" aria-label={t('Base')}>
            <h3
                class="text-fg-secondary text-[11px] font-semibold uppercase tracking-[0.08em]"
            >
                {getOmarchyCapabilities().themeToml
                    ? t('Palette mode')
                    : t('Theme mode')}
            </h3>
            <Segmented
                options={paletteModes}
                value={lightMode ? 'light' : 'dark'}
                onchange={mode => changePaletteMode(mode === 'light')}
                label={t('Palette mode')}
                fill
            />
        </section>
    {/if}

    {#if !hasWallpaper}
        <p class="text-fg-secondary text-[12px]">
            {t(
                'Add a wallpaper to preview extraction modes. Use Presets to start with a palette instead.'
            )}
        </p>
    {/if}

    <ExtractionModeSelect variant="cards" />

    <FoundInWallpaper />

    <button
        type="button"
        class="border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus flex h-9 items-center justify-center gap-2 border text-[12.5px] font-medium transition-colors disabled:cursor-default disabled:opacity-50 disabled:hover:bg-transparent"
        onclick={() => void extractColors()}
        disabled={extracting || !hasWallpaper}
        aria-busy={extracting || undefined}
        title={!hasWallpaper
            ? t('Choose a wallpaper first')
            : t('Extract a 16-color palette from this wallpaper')}
    >
        <svg
            class="h-3.5 w-3.5 {extracting ? 'animate-spin' : ''}"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
            <path d="M21 12a9 9 0 1 1-3-6.7L21 8"></path>
            <path d="M21 3v5h-5"></path>
        </svg>
        {extracting
            ? t('Extracting…')
            : isWallpaperSource()
              ? t('Re-extract from wallpaper')
              : t('Extract from wallpaper')}
    </button>
</div>
