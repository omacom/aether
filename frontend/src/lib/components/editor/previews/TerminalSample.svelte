<script lang="ts">
    import {
        getExtendedColors,
        getLightMode,
        getPalette,
        getWallpaperPath,
        getBlurredWallpaperPath,
    } from '$lib/stores/theme.svelte';
    import {getCachedFullImage} from '$lib/stores/imagecache.svelte';
    import {drawnLook, seeThrough} from '$lib/constants/theme-settings';
    import {
        blurredBackground,
        blurredCopy,
        sampleSize,
    } from '$lib/utils/preview-blur.svelte';
    import type {LookValues} from '$lib/types/themeToml';
    import {previewRoles} from '$lib/utils/preview-roles';
    import {TERMINAL_ROWS} from '$lib/constants/preview-samples';
    import TermRows from './TermRows.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let {
        look,
        terminalBlur = false,
    }: {look?: LookValues; terminalBlur?: boolean} = $props();

    let drawn = $derived(look && drawnLook(look, terminalBlur));
    // Only a see-through terminal shows the wallpaper.
    let opacity = $derived(drawn?.opacity ?? 1);
    let wallpaper = $derived(getBlurredWallpaperPath() || getWallpaperPath());
    let image = $derived(wallpaper ? getCachedFullImage(wallpaper) : undefined);
    let size = $state.raw({width: 0, height: 0});
    let copy = $derived(
        opacity < 1 && drawn?.blur && image && size.width
            ? blurredCopy(image, drawn.blur, size.width)
            : undefined
    );

    let palette = $derived(getPalette());
    let r = $derived(
        previewRoles(palette, getExtendedColors(), getLightMode())
    );
    let windowBg = $derived(seeThrough(r.bg, opacity));
    let glass = $derived(copy && blurredBackground(copy, windowBg, size, 0, 0));
</script>

<!-- A static sample. The text is fixed and every color comes from previewRoles. -->
<div
    class="border-border @container box-border h-[330px] overflow-hidden border bg-cover bg-center"
    style:background-color={opacity < 1 ? '#000000' : undefined}
    style:background-image={opacity < 1 && image
        ? `url("${image}")`
        : undefined}
    {@attach sampleSize(next => (size = next))}
    role="img"
    aria-label={t('Terminal sample')}
    dir="ltr"
    data-preview-sample="terminal"
    data-part="sample"
>
    <div
        class="box-border h-full overflow-hidden border-2 p-2 font-mono leading-4"
        style:background-color={glass ? undefined : windowBg}
        style:background-image={glass?.image}
        style:background-size={glass?.size}
        style:background-position={glass?.position}
        style:background-origin={glass && 'border-box'}
        style:color={r.fg}
        style:border-color={r.accent}
        style:font-size="min(12px, calc((100cqw - 20px) / 41.6))"
        style:font-variant-ligatures="none"
        style:font-feature-settings="'liga' 0, 'calt' 0"
        data-part="window"
        data-sample-window
        aria-hidden="true"
    >
        <TermRows rows={TERMINAL_ROWS} {r} {palette} rowHeight={16} />
    </div>
</div>
