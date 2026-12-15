<script lang="ts">
    import CropRatioRow from './CropRatioRow.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';
    import {
        hasActiveCrop,
        hasTransform,
        type Filters,
    } from '$lib/utils/canvas-filters';
    import {t} from '$lib/i18n/i18n.svelte';

    let {
        filters = $bindable(),
        ratio,
        monitor = null,
        naturalWidth = 0,
        naturalHeight = 0,
        onselectratio,
        onresetcrop,
    }: {
        filters: Filters;
        ratio: number;
        monitor?: {width: number; height: number} | null;
        naturalWidth?: number;
        naturalHeight?: number;
        onselectratio: (ratio: number) => void;
        onresetcrop: () => void;
    } = $props();

    let resizeLocked = $state(true);

    function rotateBy(delta: number) {
        filters = {
            ...filters,
            rotate: (((filters.rotate + delta) % 360) + 360) % 360,
        };
    }

    function resetTransform() {
        filters = {...filters, rotate: 0, flipH: false, flipV: false};
    }

    function getCropAspect() {
        const w = filters.cropW * (naturalWidth || 1);
        const h = filters.cropH * (naturalHeight || 1);
        return h > 0 ? w / h : 1;
    }

    function handleResizeWidth(e: Event) {
        const w = parseInt((e.target as HTMLInputElement).value) || 0;
        const next = {...filters, resizeW: w};
        if (resizeLocked && w > 0)
            next.resizeH = Math.round(w / getCropAspect());
        filters = next;
    }

    function handleResizeHeight(e: Event) {
        const h = parseInt((e.target as HTMLInputElement).value) || 0;
        const next = {...filters, resizeH: h};
        if (resizeLocked && h > 0)
            next.resizeW = Math.round(h * getCropAspect());
        filters = next;
    }

    function resetResize() {
        filters = {...filters, resizeW: 0, resizeH: 0};
    }

    const heading =
        'text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]';
    const action =
        'text-fg-secondary hover:text-fg-primary text-[11px] transition-colors';
    const tool = (active: boolean) =>
        `h-8 border text-[11.5px] font-medium transition-colors ${
            active
                ? 'border-accent text-accent bg-accent-muted'
                : 'border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'
        }`;
    const field =
        'text-fg-primary placeholder:text-fg-secondary border-border-input bg-bg-surface h-8 w-full border px-2 text-[12px]';
</script>

<div class="space-y-5 px-4 py-4">
    <div class="space-y-2">
        <div class="flex items-center justify-between">
            <span class={heading}>{t('Aspect')}</span>
            {#if hasActiveCrop(filters)}
                <button type="button" class={action} onclick={onresetcrop}
                    >{t('Reset Crop')}</button
                >
            {/if}
        </div>
        <CropRatioRow {ratio} {monitor} onselect={onselectratio} />
    </div>

    <div class="space-y-2">
        <div class="flex items-center justify-between">
            <span class={heading}>{t('Rotate')}</span>
            {#if hasTransform(filters)}
                <button type="button" class={action} onclick={resetTransform}
                    >{t('Reset')}</button
                >
            {/if}
        </div>
        <div class="grid grid-cols-2 gap-1.5">
            <button
                type="button"
                class={tool(false)}
                onclick={() => rotateBy(-90)}
                title={t('Rotate 90° counter-clockwise ( {shortcut} )', {
                    shortcut: '[',
                })}>−90°</button
            >
            <button
                type="button"
                class={tool(false)}
                onclick={() => rotateBy(90)}
                title={t('Rotate 90° clockwise ( {shortcut} )', {
                    shortcut: ']',
                })}>+90°</button
            >
        </div>
        {#if filters.rotate !== 0}
            <span class="text-fg-secondary text-[11px]"
                >{t('Rotated {degrees}°', {degrees: filters.rotate})}</span
            >
        {/if}
    </div>

    <div class="space-y-2">
        <span class={heading}>{t('Flip')}</span>
        <div class="grid grid-cols-2 gap-1.5">
            <button
                type="button"
                class={tool(filters.flipH)}
                aria-pressed={filters.flipH}
                onclick={() => (filters = {...filters, flipH: !filters.flipH})}
                title={t('Flip horizontal ( {shortcut} )', {shortcut: 'F'})}
                >{t('Horizontal')}</button
            >
            <button
                type="button"
                class={tool(filters.flipV)}
                aria-pressed={filters.flipV}
                onclick={() => (filters = {...filters, flipV: !filters.flipV})}
                title={t('Flip vertical ( {shortcut} )', {shortcut: 'V'})}
                >{t('Vertical')}</button
            >
        </div>
    </div>

    <div class="space-y-2">
        <div class="flex items-center justify-between">
            <span class={heading}>{t('Resize')}</span>
            {#if filters.resizeW !== 0 || filters.resizeH !== 0}
                <button type="button" class={action} onclick={resetResize}
                    >{t('Reset Size')}</button
                >
            {/if}
        </div>
        <div class="grid grid-cols-2 gap-2">
            <label class="space-y-1">
                <span class="text-fg-secondary text-[11px]">{t('Width')}</span>
                <input
                    type="number"
                    class={field}
                    placeholder={String(
                        Math.round(filters.cropW * naturalWidth) || naturalWidth
                    )}
                    value={filters.resizeW || ''}
                    oninput={handleResizeWidth}
                />
            </label>
            <label class="space-y-1">
                <span class="text-fg-secondary text-[11px]">{t('Height')}</span>
                <input
                    type="number"
                    class={field}
                    placeholder={String(
                        Math.round(filters.cropH * naturalHeight) ||
                            naturalHeight
                    )}
                    value={filters.resizeH || ''}
                    oninput={handleResizeHeight}
                />
            </label>
        </div>
        <Switch
            checked={resizeLocked}
            onchange={v => (resizeLocked = v)}
            label={t('Lock ratio')}
            size="sm"
            class="h-[34px]"
        >
            <span class="text-fg-secondary text-[12px]">{t('Lock ratio')}</span>
        </Switch>
        <span class="text-fg-secondary block text-[11px]">
            {t('Original: {width} x {height}', {
                width: String(naturalWidth),
                height: String(naturalHeight),
            })}
        </span>
    </div>
</div>
