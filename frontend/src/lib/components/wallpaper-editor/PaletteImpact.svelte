<script lang="ts">
    import {untrack} from 'svelte';
    import {getExtractionMode, getLightMode} from '$lib/stores/theme.svelte';
    import {
        cancelPreview,
        getPreview,
        requestPreview,
    } from '$lib/stores/previews.svelte';
    import {renderToCanvas, type Filters} from '$lib/utils/canvas-filters';
    import {impactLabel, meanChannelDelta} from '$lib/utils/palette-impact';
    import {N_, t} from '$lib/i18n/i18n.svelte';

    let {
        path,
        img,
        filters,
        hasChanges,
    }: {
        path: string;
        img: HTMLImageElement | null;
        filters: Filters;
        hasChanges: boolean;
    } = $props();

    // The edit renders at this size or smaller before it goes to the Go side.
    const EDIT_RENDER_PX = 800;
    const DEBOUNCE_MS = 300;
    const SEGMENTS = 16;

    let light = $derived(getLightMode());
    let mode = $derived(getExtractionMode());
    // A failed preview stays failed for the session. A new key runs it again.
    let attempt = $state(0);
    let settledKey = $state('');
    let lastAfter = $state<string[] | null>(null);

    let tag = $derived(`${light ? 'L' : 'D'}:${mode}:${attempt}`);
    let beforeKey = $derived(`impact-before:${path}:${tag}`);

    // Before: the palette of the original file.
    $effect(() => {
        const key = beforeKey;
        const file = path;
        const isLight = light;
        const extractionMode = mode;
        if (!file) return;
        // An untracked call keeps the effect from running again after each
        // preview result. The cleanup drops the job when the page closes.
        untrack(() =>
            requestPreview(
                key,
                async () => {
                    const {PreviewExtractColors} = await import(
                        '../../../../wailsjs/go/main/App'
                    );
                    return [
                        ...(await PreviewExtractColors(
                            file,
                            isLight,
                            extractionMode
                        )),
                    ];
                },
                {priority: 'high'}
            )
        );
        return () => cancelPreview(key);
    });

    function hash(text: string): string {
        let h = 2166136261;
        for (let i = 0; i < text.length; i++) {
            h ^= text.charCodeAt(i);
            h = Math.imul(h, 16777619);
        }
        return (h >>> 0).toString(36);
    }

    async function extractEdit(
        source: HTMLImageElement,
        snapshot: Filters,
        isLight: boolean,
        extractionMode: string
    ): Promise<string[]> {
        const canvas = document.createElement('canvas');
        renderToCanvas(source, snapshot, canvas, EDIT_RENDER_PX);
        const dataURL = canvas.toDataURL('image/png');
        const {PreviewExtractColorsFromData} = await import(
            '../../../../wailsjs/go/main/App'
        );
        return [
            ...(await PreviewExtractColorsFromData(
                dataURL,
                isLight,
                extractionMode
            )),
        ];
    }

    // After: the palette of the edit, 300 ms after the last change. With no
    // change no extraction of an edit runs.
    $effect(() => {
        const json = JSON.stringify(filters);
        const source = img;
        const changed = hasChanges;
        const key = `impact:${path}:${hash(json)}:${tag}`;
        const isLight = light;
        const extractionMode = mode;
        if (!changed || !source) {
            settledKey = '';
            return;
        }
        const timer = setTimeout(() => {
            const previous = settledKey;
            if (previous && previous !== key) cancelPreview(previous);
            settledKey = key;
            const snapshot = JSON.parse(json) as Filters;
            requestPreview(
                key,
                () => extractEdit(source, snapshot, isLight, extractionMode),
                {priority: 'high'}
            );
        }, DEBOUNCE_MS);
        return () => clearTimeout(timer);
    });

    let before = $derived(getPreview<string[]>(beforeKey));
    let afterResult = $derived(
        settledKey ? getPreview<string[]>(settledKey) : undefined
    );

    // The old After strip stays until the new one completes.
    $effect(() => {
        if (Array.isArray(afterResult)) lastAfter = afterResult;
    });

    let beforeColors = $derived(Array.isArray(before) ? before : null);
    let afterColors = $derived(hasChanges ? lastAfter : beforeColors);
    let failed = $derived(
        before === null || (hasChanges && afterResult === null)
    );
    let busy = $derived(
        !failed &&
            (before === undefined || (hasChanges && afterResult === undefined))
    );
    let impact = $derived(
        beforeColors && afterColors && !failed
            ? impactLabel(meanChannelDelta(beforeColors, afterColors))
            : null
    );
</script>

<section
    class="bg-bg-secondary border-border flex shrink-0 flex-col gap-2 border px-4 py-3.5"
    aria-labelledby="palette-impact-heading"
    aria-busy={busy}
>
    <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
        <div class="flex flex-wrap items-baseline gap-x-2.5">
            <h2
                id="palette-impact-heading"
                class="text-fg-primary text-[13px] font-semibold"
            >
                {t('Palette impact')}
            </h2>
            <span class="text-fg-secondary text-[12px]"
                >{t('What extraction will find after these edits')}</span
            >
        </div>
        {#if failed}
            <span class="flex items-baseline gap-2 text-[12px]">
                <span class="text-fg-secondary"
                    >{t('Could not preview the palette.')}</span
                >
                <button
                    type="button"
                    class="text-fg-primary border-border hover:bg-bg-hover hover:border-border-focus h-6 border px-2 text-[12px] transition-colors"
                    onclick={() => attempt++}>{t('Try again')}</button
                >
            </span>
        {:else if impact}
            <span
                class="text-[12px] {impact.strong
                    ? 'bg-warning text-warning-fg px-2 py-0.5 font-semibold'
                    : 'text-fg-secondary'}"
                data-impact={impact.strong ? 'strong' : 'normal'}
                >{impact.text}</span
            >
        {/if}
    </div>
    <div
        class="grid grid-cols-[56px_minmax(0,1fr)] items-center gap-x-3 gap-y-1.5"
    >
        {#each [{id: 'before', label: N_('Before'), name: N_('Before palette'), colors: beforeColors}, {id: 'after', label: N_('After'), name: N_('After palette'), colors: afterColors}] as strip (strip.id)}
            <span
                class="text-[11.5px] {strip.id === 'after'
                    ? 'text-fg-primary'
                    : 'text-fg-secondary'}">{t(strip.label)}</span
            >
            <div
                class="flex h-[22px] transition-opacity {busy &&
                strip.id === 'after' &&
                strip.colors
                    ? 'opacity-60'
                    : ''}"
                data-strip={strip.id}
                dir="ltr"
                role="img"
                aria-label={t(strip.name)}
            >
                {#if strip.colors}
                    {#each strip.colors.slice(0, SEGMENTS) as color, i (i)}
                        <span class="flex-1" style:background={color}></span>
                    {/each}
                {:else if !failed}
                    {#each Array(SEGMENTS) as _, i (i)}
                        <span
                            class="bg-bg-elevated flex-1 motion-safe:animate-pulse"
                        ></span>
                    {/each}
                {:else}
                    <span class="bg-bg-elevated flex-1"></span>
                {/if}
            </div>
        {/each}
    </div>
</section>
