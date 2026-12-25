<script lang="ts">
    import {tick} from 'svelte';
    import AdjustPanel from './AdjustPanel.svelte';
    import CropPanel from './CropPanel.svelte';
    import CropRatioRow from './CropRatioRow.svelte';
    import CropOverlay from './CropOverlay.svelte';
    import LooksPanel from './LooksPanel.svelte';
    import PaletteImpact from './PaletteImpact.svelte';
    import ZoomControl from './ZoomControl.svelte';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import KbdInverse from '$lib/components/shared/KbdInverse.svelte';
    import {getWallpaperPath, setWallpaperPath} from '$lib/stores/theme.svelte';
    import {setScreen, showToast} from '$lib/stores/ui.svelte';
    import {
        getCachedFullImage,
        loadFullImage,
        setCachedImage,
    } from '$lib/stores/imagecache.svelte';
    import {getDetectedResolution} from '$lib/stores/wallhaven.svelte';
    import {N_, splitAt, t, tn} from '$lib/i18n/i18n.svelte';
    import {
        BUILT_IN_LOOKS,
        applyLook,
        countAdjustments,
        isOriginalLook,
        reloadCustomLooks,
        type Look,
    } from '$lib/stores/looks.svelte';
    import {extractColors} from '$lib/actions/themeActions';
    import {
        applyFilters,
        renderToCanvas,
        hasActiveFilters,
        computeHistogram,
        DEFAULT_FILTERS,
        type Filters,
        type CurveChannel,
    } from '$lib/utils/canvas-filters';
    import {
        ZOOM_MAX,
        outputSize,
        zoomInTarget,
        zoomOutTarget,
    } from '$lib/utils/zoom-steps';

    let {open = false, onclose}: {open: boolean; onclose: () => void} =
        $props();

    type View = 'edited' | 'split' | 'original';
    type Tab = 'adjust' | 'crop';

    let filters = $state<Filters>({...DEFAULT_FILTERS});
    let isProcessing = $state(false);
    let isSavingCopy = $state(false);
    let view = $state<View>('edited');
    let viewBeforeOriginal: View = 'edited';
    // True while the user holds the \ key or the mouse button on the image.
    let keyHeld = $state(false);
    let mouseHeld = $state(false);
    let imgReady = $state(false);
    let imgEl = $state<HTMLImageElement | null>(null);
    let tab = $state<Tab>('adjust');
    // The curve channel. Each open of the page starts on RGB.
    let curveChannel = $state<CurveChannel>('rgb');
    let cropMode = $state(false);
    let cropAspectRatio = $state(0);
    let displayImgEl = $state<HTMLImageElement | null>(null);
    let stageEl = $state<HTMLElement | null>(null);
    let previewCanvasEl = $state<HTMLCanvasElement | null>(null);
    let histogram = $state<number[]>([]);
    let modalEl = $state<HTMLElement | null>(null);
    let thumbSource = $state<HTMLImageElement | null>(null);
    // A built-in look name translates where it shows. A custom name does not.
    let appliedLook = $state<{
        name: string;
        key: string;
        builtIn: boolean;
    } | null>(null);
    // The zoom in percent. Null is the fit size.
    let zoom = $state<number | null>(null);
    let wellWidth = $state(0);
    let wellHeight = $state(0);
    let moreMenu = $state<{x: number; y: number} | null>(null);

    // Filter undo/redo — separate from the palette history. Tracks snapshots
    // of the Filters object across edits within a single editor session.
    const MAX_HISTORY = 50;
    let undoStack = $state<Filters[]>([]);
    let redoStack = $state<Filters[]>([]);
    let baseline = $state<Filters>({...DEFAULT_FILTERS});
    let historyInitialized = false;
    let commitTimer: ReturnType<typeof setTimeout> | null = null;
    let suppressCommit = false; // set during undo/redo to avoid self-committing

    let wallpaperPath = $derived(getWallpaperPath());
    let originalUrl = $derived(getCachedFullImage(wallpaperPath) || '');
    let hasChanges = $derived(hasActiveFilters(filters));
    let naturalWidth = $derived(imgEl?.naturalWidth ?? 0);
    let naturalHeight = $derived(imgEl?.naturalHeight ?? 0);
    let canUndo = $derived(undoStack.length > 0);
    let canRedo = $derived(redoStack.length > 0);

    let viewsLocked = $derived(!imgReady || !hasChanges || tab === 'crop');
    let shownView = $derived<View>(
        !cropMode && (keyHeld || mouseHeld) ? 'original' : view
    );
    // The canvas shows the edit. In crop mode the original shows, because
    // the crop coordinates are in source space.
    let showCanvas = $derived(
        !cropMode && hasChanges && shownView !== 'original'
    );
    let showSplit = $derived(showCanvas && shownView === 'split');

    // The image as it shows, in pixels at 100 percent.
    let fullSize = $derived.by(() => {
        if (!naturalWidth || !naturalHeight) return {width: 0, height: 0};
        if (!showCanvas) return {width: naturalWidth, height: naturalHeight};
        return outputSize(filters, naturalWidth, naturalHeight);
    });

    const WELL_PADDING_PX = 24;
    const FIT_CAP = 1;
    let fit = $derived.by(() => {
        if (!fullSize.width || !wellWidth || !wellHeight) return FIT_CAP;
        const byWidth = (wellWidth - 2 * WELL_PADDING_PX) / fullSize.width;
        const byHeight = (wellHeight - 2 * WELL_PADDING_PX) / fullSize.height;
        return Math.max(0.01, Math.min(FIT_CAP, byWidth, byHeight));
    });
    let scale = $derived(zoom === null ? fit : Math.max(fit, zoom / 100));
    let atFit = $derived(scale <= fit + 0.0001);
    let stageWidth = $derived(Math.floor(fullSize.width * scale));
    let stageHeight = $derived(Math.floor(fullSize.height * scale));
    let zoomPercent = $derived(Math.round(scale * 100));
    let canZoomIn = $derived(scale * 100 < ZOOM_MAX - 0.01);

    function zoomIn() {
        const target = zoomInTarget(scale * 100);
        if (target !== null) zoom = target;
    }

    function zoomOut() {
        const target = zoomOutTarget(scale * 100, fit * 100);
        if (target === null) return;
        zoom = Math.abs(target - fit * 100) < 0.01 ? null : target;
    }

    const FIT_RENDER_SIZE_PX = 1000;
    const ZOOM_RENDER_CAP_PX = 4096;
    // Above the fit size the preview renders at the displayed size.
    let renderSize = $derived(
        atFit
            ? FIT_RENDER_SIZE_PX
            : Math.min(
                  ZOOM_RENDER_CAP_PX,
                  Math.max(
                      FIT_RENDER_SIZE_PX,
                      Math.max(stageWidth, stageHeight)
                  )
              )
    );

    let monitor = $derived.by(() => {
        const match = /^(\d+)x(\d+)$/.exec(getDetectedResolution());
        if (!match) return null;
        const width = Number(match[1]);
        const height = Number(match[2]);
        return width > 0 && height > 0 ? {width, height} : null;
    });

    let fileName = $derived(wallpaperPath.split(/[\\/]/).pop() || '');
    let adjustments = $derived(countAdjustments(filters));
    let lookName = $derived(
        appliedLook && appliedLook.key === JSON.stringify(filters)
            ? appliedLook.builtIn
                ? t(appliedLook.name)
                : appliedLook.name
            : ''
    );
    let subtitle = $derived.by(() => {
        if (!naturalWidth) return fileName;
        const count =
            adjustments === 0
                ? t('no changes')
                : tn('{count} adjustment', '{count} adjustments', adjustments);
        return [fileName, `${naturalWidth} × ${naturalHeight}`, count, lookName]
            .filter(Boolean)
            .join(' · ');
    });

    // Load the image and start a fresh session each time the page opens.
    $effect(() => {
        if (open) {
            filters = {...DEFAULT_FILTERS};
            baseline = {...DEFAULT_FILTERS};
            undoStack = [];
            redoStack = [];
            historyInitialized = false;
            view = 'edited';
            viewBeforeOriginal = 'edited';
            keyHeld = false;
            mouseHeld = false;
            imgReady = false;
            imgEl = null;
            thumbSource = null;
            tab = 'adjust';
            curveChannel = 'rgb';
            cropMode = false;
            cropAspectRatio = 0;
            zoom = null;
            appliedLook = null;
            moreMenu = null;
            lastRenderedKey = '';
            reloadCustomLooks();
            const path = getWallpaperPath();
            if (path && !getCachedFullImage(path)) {
                loadFullImage(path);
            }
        }
    });

    // Re-render preview whenever filters change. Writes directly into the
    // bound <canvas> — no JPEG encoding, no dataURL allocation, no <img>
    // decode. This is the perf-critical path: previously each slider tick
    // round-tripped through toDataURL + <img src=> decode which leaked
    // bitmap cache and got laggier over time.
    // Slight delay so chained filter changes coalesce into one repaint.
    const PREVIEW_RENDER_DELAY_MS = 80;
    // Window after the last filter change before we commit it as a
    // history step. Tunes how undo "chunks" rapid edits.
    const HISTORY_COMMIT_DELAY_MS = 400;

    let previewTimer: ReturnType<typeof setTimeout> | null = null;

    function renderPreview() {
        if (!imgEl || !imgReady || !previewCanvasEl) return;
        if (cropMode) return; // canvas hidden; don't waste work
        if (!hasActiveFilters(filters)) return; // <img> shown instead
        renderToCanvas(imgEl, filters, previewCanvasEl, renderSize);
    }

    // Track last-rendered fingerprint so we don't re-render on effects that
    // didn't actually change what the canvas shows.
    let lastRenderedKey = '';

    $effect(() => {
        const key = JSON.stringify(filters) + ':' + cropMode + ':' + renderSize;
        if (!open || !imgReady) return;
        if (key === lastRenderedKey) return;
        lastRenderedKey = key;
        if (previewTimer) clearTimeout(previewTimer);
        previewTimer = setTimeout(renderPreview, PREVIEW_RENDER_DELAY_MS);
    });

    // Debounced history commit. Fires once after user action settles. Compares
    // current filters to the last-committed baseline; if they differ, pushes
    // baseline to undoStack and rolls baseline forward. Skips the first run
    // after open (which would push the default as a useless first undo step).
    $effect(() => {
        const _ = JSON.stringify(filters);
        if (!open) return;
        if (!historyInitialized) {
            historyInitialized = true;
            return;
        }
        if (suppressCommit) return;
        if (commitTimer) clearTimeout(commitTimer);
        commitTimer = setTimeout(() => {
            if (JSON.stringify(filters) === JSON.stringify(baseline)) return;
            undoStack = [...undoStack, baseline];
            if (undoStack.length > MAX_HISTORY)
                undoStack = undoStack.slice(-MAX_HISTORY);
            baseline = {...filters};
            redoStack = [];
        }, HISTORY_COMMIT_DELAY_MS);
    });

    // Split and Original need an edit to compare with. Without one, go back
    // to Edited.
    $effect(() => {
        if (!hasChanges && view !== 'edited') view = 'edited';
    });

    function handleUndo() {
        const prev = undoStack[undoStack.length - 1];
        if (!prev) return;
        suppressCommit = true;
        redoStack = [...redoStack, {...baseline}];
        filters = {...prev};
        baseline = {...prev};
        undoStack = undoStack.slice(0, -1);
        queueMicrotask(() => (suppressCommit = false));
    }

    function handleRedo() {
        const next = redoStack[redoStack.length - 1];
        if (!next) return;
        suppressCommit = true;
        undoStack = [...undoStack, {...baseline}];
        filters = {...next};
        baseline = {...next};
        redoStack = redoStack.slice(0, -1);
        queueMicrotask(() => (suppressCommit = false));
    }

    // The crop tab and crop mode go together.
    function setCropMode(on: boolean) {
        cropMode = on;
        tab = on ? 'crop' : 'adjust';
        if (on) view = 'edited';
    }

    function resetFilters() {
        filters = {...DEFAULT_FILTERS};
        setCropMode(false);
        cropAspectRatio = 0;
    }

    function handleCropChange(x: number, y: number, w: number, h: number) {
        filters = {...filters, cropX: x, cropY: y, cropW: w, cropH: h};
    }

    function resetCrop() {
        filters = {...filters, cropX: 0, cropY: 0, cropW: 1, cropH: 1};
        cropAspectRatio = 0;
    }

    function applyCropRatio(ratio: number) {
        cropAspectRatio = ratio;
        setCropMode(true); // choosing a ratio is a crop action
        if (ratio === 0) return;
        if (naturalWidth === 0 || naturalHeight === 0) return;

        const natAspect = naturalWidth / naturalHeight;
        const normRatio = ratio / natAspect;

        const cx = filters.cropX + filters.cropW / 2;
        const cy = filters.cropY + filters.cropH / 2;

        let w = filters.cropW;
        let h = w / normRatio;

        if (h > 1) {
            h = 1;
            w = h * normRatio;
        }
        if (w > 1) {
            w = 1;
            h = w / normRatio;
        }

        let x = cx - w / 2;
        let y = cy - h / 2;
        x = Math.max(0, Math.min(1 - w, x));
        y = Math.max(0, Math.min(1 - h, y));

        filters = {...filters, cropX: x, cropY: y, cropW: w, cropH: h};
    }

    function applyLookToImage(look: Look) {
        if (isOriginalLook(look)) {
            // Same result as `Reset all`, with no look name in the subtitle.
            resetFilters();
            appliedLook = null;
            return;
        }
        const next = applyLook(filters, look);
        filters = next;
        appliedLook = {
            name: look.name,
            key: JSON.stringify(next),
            builtIn: BUILT_IN_LOOKS.includes(look),
        };
    }

    function toggleOriginal() {
        if (viewsLocked) return;
        if (view === 'original') {
            view = viewBeforeOriginal;
        } else {
            viewBeforeOriginal = view;
            view = 'original';
        }
    }

    function selectView(next: View) {
        if (viewsLocked || next === view) return;
        if (next === 'original') viewBeforeOriginal = view;
        view = next;
    }

    // One copy of the image, 240 px wide or less, for the look thumbnails.
    const THUMB_SOURCE_WIDTH_PX = 240;

    function buildThumbSource(img: HTMLImageElement) {
        const w = Math.min(THUMB_SOURCE_WIDTH_PX, img.naturalWidth);
        const h = Math.max(
            1,
            Math.round(img.naturalHeight * (w / img.naturalWidth))
        );
        const canvas = document.createElement('canvas');
        canvas.width = w;
        canvas.height = h;
        const ctx = canvas.getContext('2d');
        if (!ctx) return;
        ctx.drawImage(img, 0, 0, w, h);
        const copy = new Image();
        copy.onload = () => {
            if (imgEl === img) thumbSource = copy;
        };
        copy.src = canvas.toDataURL('image/jpeg', 0.85);
    }

    function handleImageLoad(e: Event) {
        const img = e.target as HTMLImageElement;
        imgEl = img;
        imgReady = true;
        histogram = computeHistogram(img);
        buildThumbSource(img);
    }

    // Write the edit at full size to a path that the user picks in a native
    // dialog. The wallpaper and the page do not change.
    async function handleSaveCopy() {
        if (!imgEl || !imgReady || !hasChanges) return;
        if (isProcessing || isSavingCopy) return;
        isSavingCopy = true;
        try {
            const fullResDataUrl = applyFilters(imgEl, filters);
            const {SaveImageCopy} = await import(
                '../../../../bindings/aether/app'
            );
            const savedPath = await SaveImageCopy(
                fullResDataUrl,
                getWallpaperPath()
            );
            // An empty path is a cancel. It shows nothing.
            if (savedPath)
                showToast(t('Saved a copy to {path}', {path: savedPath}));
        } catch (e: any) {
            console.error('Save as copy failed:', e);
            const cause = typeof e === 'string' ? e : e?.message || '';
            showToast(t('Failed to save the copy: {error}', {error: cause}));
        } finally {
            isSavingCopy = false;
        }
    }

    async function handleApply() {
        if (!imgEl || !imgReady || !hasChanges) {
            onclose();
            return;
        }
        if (isProcessing || isSavingCopy) return;
        isProcessing = true;
        let saved = false;
        try {
            // Full-res export from canvas (no maxSize limit)
            const fullResDataUrl = applyFilters(imgEl, filters);

            const {SaveDataURLToFile} = await import(
                '../../../../bindings/aether/app'
            );
            const savedPath = await SaveDataURLToFile(
                fullResDataUrl,
                getWallpaperPath()
            );

            setWallpaperPath(savedPath);
            setCachedImage(savedPath, fullResDataUrl);
            saved = true;
        } catch (e: any) {
            console.error('Apply failed:', e);
            showToast(t('Failed to apply: {error}', {error: e?.message || ''}));
        } finally {
            isProcessing = false;
        }
        if (!saved) return;
        onclose();
        setScreen('editor');
        await extractColors();
    }

    // Stop the event from reaching the document-level shortcut handler
    // (App.svelte's registerShortcut). Otherwise Ctrl+Z in the editor would
    // also trigger palette undo, Ctrl+Enter would apply the theme, etc.
    function consume(e: KeyboardEvent) {
        e.preventDefault();
        e.stopPropagation();
    }

    function handleKeydown(e: KeyboardEvent) {
        const target = e.target as HTMLElement;
        const inInput =
            target &&
            (target.tagName === 'INPUT' ||
                target.tagName === 'TEXTAREA' ||
                target.isContentEditable);

        if (e.key === 'Escape') {
            // An open menu closes first. The menu handles the key itself.
            if (modalEl?.querySelector('[role="menu"]')) return;
            // Inside an input, Esc just blurs the input — closing the whole
            // editor while typing would be destructive.
            if (inInput) {
                target.blur();
                consume(e);
                return;
            }
            if (cropMode) {
                setCropMode(false);
                consume(e);
                return;
            }
            onclose();
            consume(e);
            return;
        }

        if (inInput) return;

        // Undo / Redo — works with or without Shift (Ctrl+Z / Ctrl+Shift+Z / Ctrl+Y)
        if ((e.ctrlKey || e.metaKey) && !e.altKey) {
            const key = e.key.toLowerCase();
            if (key === 'z' && !e.shiftKey) {
                if (canUndo) handleUndo();
                consume(e);
                return;
            }
            if ((key === 'z' && e.shiftKey) || key === 'y') {
                if (canRedo) handleRedo();
                consume(e);
                return;
            }
            if (key === 'enter') {
                handleApply();
                consume(e);
                return;
            }
        }

        if (e.ctrlKey || e.metaKey || e.altKey) return;

        switch (e.key.toLowerCase()) {
            case 'c':
                setCropMode(!cropMode);
                consume(e);
                break;
            case 'r':
                resetFilters();
                consume(e);
                break;
            case 'b':
            case ' ':
                toggleOriginal();
                consume(e);
                break;
            case '\\':
                keyHeld = true;
                consume(e);
                break;
            case '[':
                filters = {
                    ...filters,
                    rotate: (((filters.rotate - 90) % 360) + 360) % 360,
                };
                consume(e);
                break;
            case ']':
                filters = {
                    ...filters,
                    rotate: (((filters.rotate + 90) % 360) + 360) % 360,
                };
                consume(e);
                break;
            case 'f':
                filters = {...filters, flipH: !filters.flipH};
                consume(e);
                break;
            case 'v':
                filters = {...filters, flipV: !filters.flipV};
                consume(e);
                break;
        }
    }

    function handleKeyup(e: KeyboardEvent) {
        if (e.key === '\\') {
            keyHeld = false;
            consume(e);
        }
    }

    // A click on a control that then leaves the page (a disabled button or a
    // closed tab) drops the focus on the body. Take it back, so that the keys
    // of the page keep working.
    function keepFocus() {
        queueMicrotask(() => {
            if (open && modalEl && document.activeElement === document.body)
                modalEl.focus();
        });
    }

    // Focus the page when it opens. Give the focus back when it closes.
    $effect(() => {
        if (!open || !modalEl) return;
        const previous = document.activeElement as HTMLElement | null;
        modalEl.focus();
        return () => {
            tick().then(() => {
                if (previous?.isConnected) previous.focus();
            });
        };
    });

    function openMoreMenu(e: MouseEvent) {
        const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
        moreMenu = {x: Math.max(8, rect.right - 200), y: rect.bottom + 4};
    }

    const VIEWS: {value: View; label: string}[] = [
        {value: 'edited', label: N_('Edited')},
        {value: 'split', label: N_('Split')},
        {value: 'original', label: N_('Original')},
    ];

    const TABS: {id: Tab; label: string}[] = [
        {id: 'adjust', label: N_('Adjust')},
        {id: 'crop', label: N_('Crop')},
    ];

    let holdHint = $derived(
        splitAt(t('Hold {key} to see the original'), '{key}')
    );

    const iconButton =
        'text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-[34px] w-[34px] items-center justify-center transition-colors disabled:cursor-default disabled:opacity-45 disabled:hover:bg-transparent';
    const textButton =
        'border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus h-[34px] border px-3 text-[12px] font-medium transition-colors disabled:cursor-default disabled:opacity-45 disabled:hover:bg-transparent';
</script>

<svelte:window
    onblur={() => {
        keyHeld = false;
        mouseHeld = false;
    }}
/>

{#if open}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
        class="bg-bg-primary fixed inset-0 z-50 flex flex-col outline-none"
        bind:this={modalEl}
        tabindex="0"
        onkeydown={handleKeydown}
        onkeyup={handleKeyup}
        onfocusout={keepFocus}
    >
        <header
            class="bg-bg-secondary border-border flex min-h-[56px] shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b pb-2 pe-4 ps-4 pt-2"
            style="--wails-draggable:drag"
        >
            <div
                class="flex min-w-0 items-center gap-3"
                style="--wails-draggable:no-drag"
            >
                <button
                    type="button"
                    class="text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-[34px] items-center gap-1.5 pe-2.5 ps-1.5 text-[12px] transition-colors"
                    onclick={onclose}
                    title={t('Back to the editor ({shortcut})', {
                        shortcut: 'Esc',
                    })}
                >
                    <svg
                        viewBox="0 0 24 24"
                        class="h-4 w-4 rtl:-scale-x-100"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"><path d="M15 6l-6 6 6 6" /></svg
                    >
                    {t('Editor')}
                </button>
                <span
                    class="bg-border h-[18px] w-px shrink-0"
                    aria-hidden="true"
                ></span>
                <div class="min-w-0">
                    <h1
                        class="text-fg-primary truncate text-[14px] font-semibold leading-[1.3]"
                    >
                        {t('Edit image')}
                    </h1>
                    <p
                        class="text-fg-secondary truncate font-mono text-[11px] font-semibold leading-[1.3]"
                    >
                        {subtitle}
                    </p>
                </div>
            </div>

            <div
                class="ms-auto flex flex-wrap items-center justify-end gap-2 max-[1099px]:order-last max-[1099px]:w-full"
                style="--wails-draggable:no-drag"
            >
                <button
                    type="button"
                    class={iconButton}
                    onclick={handleUndo}
                    disabled={!canUndo}
                    title={t('Undo filter change ( {shortcut} )', {
                        shortcut: 'Ctrl+Z',
                    })}
                    aria-label={t('Undo')}
                >
                    <svg
                        viewBox="0 0 24 24"
                        class="h-[15px] w-[15px]"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                        ><path
                            d="M9 14 4 9l5-5 M4 9h10.5a5.5 5.5 0 0 1 0 11H11"
                        /></svg
                    >
                </button>
                <button
                    type="button"
                    class={iconButton}
                    onclick={handleRedo}
                    disabled={!canRedo}
                    title={t('Redo filter change ( {shortcut} )', {
                        shortcut: 'Ctrl+Shift+Z',
                    })}
                    aria-label={t('Redo')}
                >
                    <svg
                        viewBox="0 0 24 24"
                        class="h-[15px] w-[15px]"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                        ><path
                            d="m15 14 5-5-5-5 M20 9H9.5a5.5 5.5 0 0 0 0 11H13"
                        /></svg
                    >
                </button>

                <div
                    class="border-border flex gap-[2px] border p-[2px]"
                    role="group"
                    aria-label={t('View')}
                >
                    {#each VIEWS as item}
                        {@const locked = item.value !== 'edited' && viewsLocked}
                        <button
                            type="button"
                            class="h-[28px] px-3 text-[12px] font-medium transition-colors disabled:cursor-default disabled:opacity-45 {view ===
                            item.value
                                ? 'bg-bg-elevated text-fg-primary'
                                : 'text-fg-secondary hover:text-fg-primary'}"
                            aria-pressed={view === item.value}
                            disabled={locked}
                            title={item.value === 'original'
                                ? t(
                                      'Show original for comparison ( {key} or {otherKey} )',
                                      {key: 'B', otherKey: 'Space'}
                                  )
                                : undefined}
                            onclick={() => selectView(item.value)}
                            >{t(item.label)}</button
                        >
                    {/each}
                </div>

                <button
                    type="button"
                    class="{textButton} max-[1099px]:hidden"
                    onclick={resetFilters}
                    disabled={!hasChanges}
                    title={t('Reset all adjustments ({shortcut})', {
                        shortcut: 'R',
                    })}>{t('Reset all')}</button
                >
                <button
                    type="button"
                    class="{textButton} max-[1099px]:hidden"
                    onclick={handleSaveCopy}
                    disabled={!hasChanges || isProcessing || isSavingCopy}
                    title={t(
                        'Save the edited image as a new file. The wallpaper does not change.'
                    )}>{isSavingCopy ? t('Saving…') : t('Save as copy')}</button
                >
                <button
                    type="button"
                    class="{iconButton} min-[1100px]:hidden"
                    onclick={openMoreMenu}
                    aria-label={t('More')}
                    aria-haspopup="menu"
                    title={t('More')}>⋯</button
                >
                <button
                    type="button"
                    class="bg-accent text-accent-fg hover:bg-accent-hover inline-flex h-[34px] items-center gap-2.5 px-3.5 text-[12px] font-semibold transition-colors disabled:opacity-50"
                    onclick={handleApply}
                    disabled={isProcessing || isSavingCopy || !hasChanges}
                    title={t('Apply and re-extract ({shortcut})', {
                        shortcut: 'Ctrl+Enter',
                    })}
                >
                    <span
                        >{isProcessing
                            ? t('Exporting…')
                            : t('Apply and re-extract')}</span
                    >
                    {#if !isProcessing}
                        <KbdInverse>Ctrl ↵</KbdInverse>
                    {/if}
                </button>
            </div>
        </header>

        <div
            class="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_320px] grid-rows-[auto_minmax(0,1fr)] min-[1100px]:grid-cols-[240px_minmax(0,1fr)_320px] min-[1100px]:grid-rows-[minmax(0,1fr)]"
        >
            <div
                class="col-start-1 row-start-1 flex min-h-0 [&>*]:min-w-0 [&>*]:flex-1"
            >
                <LooksPanel
                    {filters}
                    source={thumbSource}
                    onapply={applyLookToImage}
                />
            </div>

            <div
                class="col-start-1 row-start-2 flex min-h-[360px] min-w-0 flex-col min-[1100px]:col-start-2 min-[1100px]:row-start-1 min-[1100px]:min-h-0"
            >
                <div class="relative min-h-0 flex-1">
                    <div
                        class="canvas-well bg-bg-canvas absolute inset-0 flex overflow-auto p-6"
                        dir="ltr"
                        bind:clientWidth={wellWidth}
                        bind:clientHeight={wellHeight}
                    >
                        {#if originalUrl}
                            <!-- Hidden image — decoded source used by filter
                                 canvas. Must be in the DOM so onload fires. -->
                            <img
                                src={originalUrl}
                                alt=""
                                class="hidden"
                                onload={handleImageLoad}
                            />

                            <!-- svelte-ignore a11y_no_static_element_interactions -->
                            <div
                                bind:this={stageEl}
                                class="shadow-(--shadow-panel) relative m-auto shrink-0"
                                style:width="{stageWidth}px"
                                style:height="{stageHeight}px"
                                onmousedown={() => {
                                    if (
                                        !cropMode &&
                                        hasChanges &&
                                        view === 'edited'
                                    )
                                        mouseHeld = true;
                                }}
                                onmouseup={() => (mouseHeld = false)}
                                onmouseleave={() => (mouseHeld = false)}
                            >
                                <!-- Original <img> (before or passthrough).
                                     Always mounted so it keeps a stable layout
                                     size for the crop overlay. -->
                                <img
                                    bind:this={displayImgEl}
                                    src={originalUrl}
                                    alt={t('Preview')}
                                    class="absolute inset-0 h-full w-full select-none object-contain"
                                    class:hidden={showCanvas && !showSplit}
                                    draggable="false"
                                />

                                <!-- Filtered preview canvas — written to
                                     directly by renderToCanvas. -->
                                <canvas
                                    bind:this={previewCanvasEl}
                                    class="absolute inset-0 h-full w-full select-none"
                                    class:hidden={!showCanvas}
                                    style:clip-path={showSplit
                                        ? 'inset(0 0 0 50%)'
                                        : undefined}
                                ></canvas>

                                {#if showSplit}
                                    <div
                                        class="pointer-events-none absolute inset-y-0 left-1/2 w-0.5 -translate-x-1/2 bg-white"
                                    >
                                        <span
                                            class="absolute left-1/2 top-1/2 h-7 w-7 -translate-x-1/2 -translate-y-1/2 border-2 border-white bg-black/50"
                                            aria-hidden="true"
                                        ></span>
                                    </div>
                                    <span
                                        class="bg-overlay text-overlay-fg pointer-events-none absolute left-2 top-2 px-2 py-0.5 text-[11px] font-medium"
                                        >{t('Before')}</span
                                    >
                                    <span
                                        class="bg-overlay text-overlay-fg pointer-events-none absolute right-2 top-2 px-2 py-0.5 text-[11px] font-medium"
                                        >{t('After')}</span
                                    >
                                {/if}

                                <!-- Crop overlay -->
                                {#if cropMode && imgReady && displayImgEl && stageEl}
                                    <CropOverlay
                                        imgEl={displayImgEl}
                                        containerEl={stageEl}
                                        cropX={filters.cropX}
                                        cropY={filters.cropY}
                                        cropW={filters.cropW}
                                        cropH={filters.cropH}
                                        aspectRatio={cropAspectRatio}
                                        {naturalWidth}
                                        {naturalHeight}
                                        oncrop={handleCropChange}
                                    />
                                {/if}
                            </div>

                            {#if !imgReady}
                                <div
                                    class="absolute inset-0 flex items-center justify-center bg-black/40"
                                >
                                    <span class="text-overlay-fg text-[12px]"
                                        >{t('Loading image...')}</span
                                    >
                                </div>
                            {/if}
                        {:else}
                            <span class="text-fg-secondary m-auto text-[12px]"
                                >{t('Loading image...')}</span
                            >
                        {/if}
                    </div>

                    <div class="absolute bottom-3 start-3">
                        <ZoomControl
                            percent={zoomPercent}
                            {atFit}
                            {canZoomIn}
                            onzoomin={zoomIn}
                            onzoomout={zoomOut}
                            onfit={() => (zoom = null)}
                        />
                    </div>
                    <p
                        class="bg-overlay text-overlay-fg pointer-events-none absolute bottom-3 end-3 px-2 py-1 text-[11px]"
                    >
                        {holdHint[0]}<kbd
                            class="mx-0.5 border border-white/30 px-1.5 font-mono text-[10px]"
                            >\</kbd
                        >{holdHint[1]}
                    </p>
                </div>

                {#if tab === 'crop'}
                    <div
                        class="border-border bg-bg-secondary shrink-0 border-t px-4 py-3"
                    >
                        <CropRatioRow
                            ratio={cropAspectRatio}
                            {monitor}
                            onselect={applyCropRatio}
                        />
                    </div>
                {/if}

                <div class="shrink-0 p-3">
                    <PaletteImpact
                        path={wallpaperPath}
                        img={imgReady ? imgEl : null}
                        {filters}
                        {hasChanges}
                    />
                </div>
            </div>

            <aside
                class="border-border bg-bg-secondary col-start-2 row-span-2 row-start-1 flex min-h-0 flex-col border-s min-[1100px]:col-start-3 min-[1100px]:row-span-1"
                aria-label={t('Adjustments')}
            >
                <div
                    class="border-border flex shrink-0 border-b"
                    role="tablist"
                >
                    {#each TABS as item}
                        <button
                            type="button"
                            role="tab"
                            id="edit-image-tab-{item.id}"
                            aria-selected={tab === item.id}
                            aria-controls="edit-image-panel"
                            class="relative h-10 flex-1 text-[12.5px] font-medium transition-colors {tab ===
                            item.id
                                ? 'text-fg-primary'
                                : 'text-fg-secondary hover:text-fg-primary'}"
                            onclick={() => setCropMode(item.id === 'crop')}
                        >
                            {t(item.label)}
                            {#if tab === item.id}
                                <span
                                    class="bg-accent absolute inset-x-0 bottom-0 h-0.5"
                                ></span>
                            {/if}
                        </button>
                    {/each}
                </div>
                <div
                    class="min-h-0 flex-1 overflow-y-auto"
                    role="tabpanel"
                    id="edit-image-panel"
                    aria-labelledby="edit-image-tab-{tab}"
                >
                    {#if tab === 'adjust'}
                        <AdjustPanel
                            bind:filters
                            bind:channel={curveChannel}
                            {histogram}
                            {imgEl}
                        />
                    {:else}
                        <CropPanel
                            bind:filters
                            ratio={cropAspectRatio}
                            {monitor}
                            {naturalWidth}
                            {naturalHeight}
                            onselectratio={applyCropRatio}
                            onresetcrop={resetCrop}
                        />
                    {/if}
                </div>
            </aside>
        </div>

        <ContextMenu
            open={moreMenu !== null}
            x={moreMenu?.x ?? 0}
            y={moreMenu?.y ?? 0}
            items={[
                {
                    kind: 'item',
                    label: t('Reset all'),
                    onSelect: resetFilters,
                    kbd: 'R',
                },
                {
                    kind: 'item',
                    label: t('Save as copy'),
                    onSelect: handleSaveCopy,
                    disabled: !hasChanges || isProcessing || isSavingCopy,
                },
            ]}
            onclose={() => (moreMenu = null)}
        />
    </div>
{/if}

<style>
    .canvas-well {
        background-image: conic-gradient(
            var(--color-canvas-check) 25%,
            transparent 0 50%,
            var(--color-canvas-check) 0 75%,
            transparent 0
        );
        background-size: 48px 48px;
    }
</style>
