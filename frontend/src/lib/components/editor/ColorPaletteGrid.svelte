<script lang="ts">
    import ColorSwatch from './ColorSwatch.svelte';
    import {
        getPalette,
        getLockedColors,
        setLockedColor,
        getSelectedColors,
        hasAnySelection,
        clearColorSelection,
        shufflePalette,
        setGeneratedPalette,
        getSelectedExtColors,
    } from '$lib/stores/theme.svelte';
    import {
        openColorPicker,
        showToast,
        getColorPickerIndex,
        getColorPickerExtKey,
        getColorPickerOverrideApp,
    } from '$lib/stores/ui.svelte';
    import {
        ANSI_COLOR_NAMES,
        SWATCH_SHORT_CODES,
        SWATCH_NAMES,
        PALETTE_COLUMN_NAMES,
    } from '$lib/constants/colors';
    import {hslToHex, copyColor} from '$lib/utils/color';
    import {t, tn} from '$lib/i18n/i18n.svelte';

    let palette = $derived(getPalette());
    let locked = $derived(getLockedColors());
    let selected = $derived(getSelectedColors());
    let selectedCount = $derived(
        Object.values(selected).filter(Boolean).length +
            Object.values(getSelectedExtColors()).filter(Boolean).length
    );
    let hasSelect = $derived(hasAnySelection());
    // The palette slot that the inspector edits, or -1.
    let activeIndex = $derived(
        !getColorPickerExtKey() && !getColorPickerOverrideApp()
            ? getColorPickerIndex()
            : -1
    );

    let gridEl = $state<HTMLDivElement | null>(null);
    let focusedIndex = $state(4);

    // A narrow editor wraps the final four normal and bright pairs below the first four.
    function nextIndex(idx: number, key: string): number | null {
        const wrapped =
            gridEl &&
            getComputedStyle(gridEl).gridTemplateColumns.split(' ').length ===
                4;
        const rows = wrapped ? [0, 8, 4, 12] : [0, 8];
        const columns = 16 / rows.length;
        const col = idx % columns;
        const start = idx - col;
        const row = rows.indexOf(start);
        if (key === 'ArrowRight') return start + ((col + 1) % columns);
        if (key === 'ArrowLeft') return start + ((col + columns - 1) % columns);
        if (key === 'ArrowDown') return rows[(row + 1) % rows.length] + col;
        if (key === 'ArrowUp')
            return rows[(row + rows.length - 1) % rows.length] + col;
        if (key === 'Home') return start;
        if (key === 'End') return start + columns - 1;
        return null;
    }

    function focusSwatch(idx: number) {
        focusedIndex = idx;
        queueMicrotask(() => {
            gridEl
                ?.querySelector<HTMLElement>(`[data-swatch-idx="${idx}"]`)
                ?.focus();
        });
    }

    function handleGridKey(e: KeyboardEvent) {
        const tgt = e.target as HTMLElement;
        const idxAttr = tgt.dataset?.swatchIdx;
        if (idxAttr === undefined) return;
        const idx = Number(idxAttr);

        const next = nextIndex(idx, e.key);
        if (next !== null) {
            e.preventDefault();
            focusSwatch(next);
            return;
        }

        if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return;
        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            openColorPicker(idx);
        } else if (e.key.toLowerCase() === 'l') {
            e.preventDefault();
            setLockedColor(idx, !locked[idx]);
        } else if (e.key.toLowerCase() === 'c') {
            e.preventDefault();
            copyColor(palette[idx]);
        }
    }

    async function randomPalette() {
        const hue = Math.random() * 360;
        const sat = 40 + Math.random() * 40;
        const lit = 45 + Math.random() * 20;
        const seed = hslToHex(hue, sat, lit);
        try {
            const {GeneratePaletteFromColor} = await import(
                '../../../../bindings/aether/app'
            );
            const result = await GeneratePaletteFromColor(seed);
            setGeneratedPalette(result);
            showToast(t('Random palette from {hex}', {hex: seed}));
        } catch {
            showToast(t('Couldn’t generate a random palette'));
        }
    }
</script>

<section
    class="@container flex flex-col gap-2"
    aria-labelledby="palette-heading"
>
    <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5">
            <h2
                id="palette-heading"
                class="text-fg-primary shrink-0 text-[14px] font-semibold"
            >
                {t('Palette')}
            </h2>
            <span class="text-fg-secondary text-[12px]">
                {hasSelect
                    ? tn('{count} selected', '{count} selected', selectedCount)
                    : t('16 colors · Click to edit')}
            </span>
        </div>
        <div class="flex shrink-0 items-center gap-1">
            {#if hasSelect}
                <button
                    class="text-accent hover:text-accent-hover h-7 px-2.5 text-[12px] transition-colors"
                    onclick={clearColorSelection}>{t('Clear selection')}</button
                >
            {/if}
            <button
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-7 px-2.5 text-[12px] transition-colors"
                onclick={shufflePalette}
                title={t('Reorder unlocked color pairs')}>{t('Shuffle')}</button
            >
            <button
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-7 px-2.5 text-[12px] transition-colors"
                onclick={randomPalette}
                title={t('Generate a new palette and keep locked colors')}
                >{t('Randomize')}</button
            >
        </div>
    </div>

    <!-- Each column has a label, the normal color and its bright counterpart. -->
    <div
        bind:this={gridEl}
        class="@[452px]:grid-cols-8 grid grid-cols-4 gap-1.5"
        role="group"
        aria-label={t('Palette colors')}
        dir="ltr"
    >
        {#each PALETTE_COLUMN_NAMES as column, i}
            <div class="flex min-w-0 flex-col gap-1.5">
                <span
                    class="text-fg-secondary select-none truncate text-[11.5px]"
                    title={t(column)}
                    >{#if i === 0 || i === 7}<span
                            class="@[452px]:inline @[620px]:hidden hidden"
                            >{i === 0 ? 'BG' : 'FG'}</span
                        ><span class="@[452px]:hidden @[620px]:inline"
                            >{t(column)}</span
                        >{:else}{t(column)}{/if}</span
                >
                {#each [i, i + 8] as idx}
                    <ColorSwatch
                        color={palette[idx]}
                        index={idx}
                        label={t(ANSI_COLOR_NAMES[idx])}
                        name={t(SWATCH_NAMES[idx])}
                        role={SWATCH_SHORT_CODES[idx]}
                        contrastAgainst={palette[0]}
                        locked={locked[idx] || false}
                        selected={selected[idx] || false}
                        active={activeIndex === idx}
                        focused={focusedIndex === idx}
                        onkeydown={handleGridKey}
                        onclick={() => {
                            focusedIndex = idx;
                            openColorPicker(idx);
                        }}
                    />
                {/each}
            </div>
        {/each}
    </div>
</section>
