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
        setPalette,
        getSelectedExtColors,
    } from '$lib/stores/theme.svelte';
    import {
        openColorPicker,
        showToast,
        getColorPickerIndex,
        getColorPickerExtKey,
        getColorPickerOverrideApp,
        getIsNarrowViewport,
    } from '$lib/stores/ui.svelte';
    import {
        ANSI_COLOR_NAMES,
        SWATCH_SHORT_CODES,
        SWATCH_NAMES,
        PALETTE_COLUMN_NAMES,
    } from '$lib/constants/colors';
    import {hslToHex, copyColor} from '$lib/utils/color';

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
    let focusedIndex = $state(0);

    // Visual row tables matching the rendered CSS grid:
    // - 8 cols (sm:grid-cols-8): 2 visual rows (normal 0..7, bright 8..15).
    // - 4 cols (grid-cols-4): two stacked 4-col bands because each grid cell
    //   holds a vertical [normal, bright] column pair.
    const VISUAL_ROWS_8 = [
        [0, 1, 2, 3, 4, 5, 6, 7],
        [8, 9, 10, 11, 12, 13, 14, 15],
    ];
    const VISUAL_ROWS_4 = [
        [0, 1, 2, 3],
        [8, 9, 10, 11],
        [4, 5, 6, 7],
        [12, 13, 14, 15],
    ];

    function visualRows(): number[][] {
        if (gridEl && typeof getComputedStyle === 'function') {
            const cols = getComputedStyle(gridEl)
                .gridTemplateColumns.trim()
                .split(/\s+/)
                .filter(Boolean).length;
            if (cols === 4) return VISUAL_ROWS_4;
            if (cols === 8) return VISUAL_ROWS_8;
        }
        return getIsNarrowViewport() ? VISUAL_ROWS_4 : VISUAL_ROWS_8;
    }

    function nextIndex(idx: number, key: string): number | null {
        const rows = visualRows();
        let r = -1;
        let c = -1;
        for (let row = 0; row < rows.length; row++) {
            const col = rows[row].indexOf(idx);
            if (col !== -1) {
                r = row;
                c = col;
                break;
            }
        }
        if (r === -1) return null;
        const rowLen = rows[r].length;
        if (key === 'ArrowRight') return rows[r][(c + 1) % rowLen];
        if (key === 'ArrowLeft') return rows[r][(c - 1 + rowLen) % rowLen];
        if (key === 'ArrowDown') return rows[(r + 1) % rows.length][c];
        if (key === 'ArrowUp')
            return rows[(r - 1 + rows.length) % rows.length][c];
        if (key === 'Home') return rows[r][0];
        if (key === 'End') return rows[r][rowLen - 1];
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

        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            openColorPicker(idx);
        } else if (
            (e.key === 'l' || e.key === 'L') &&
            !e.ctrlKey &&
            !e.metaKey
        ) {
            e.preventDefault();
            setLockedColor(idx, !locked[idx]);
        } else if (
            (e.key === 'c' || e.key === 'C') &&
            !e.ctrlKey &&
            !e.metaKey
        ) {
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
                '../../../../wailsjs/go/main/App'
            );
            const result = await GeneratePaletteFromColor(seed);
            setPalette(result);
            showToast(`Random palette from ${seed}`);
        } catch {
            showToast('Couldn’t generate a random palette');
        }
    }
</script>

<section class="flex flex-col gap-2.5" aria-labelledby="palette-heading">
    <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5">
            <h2
                id="palette-heading"
                class="text-fg-primary shrink-0 text-[14px] font-semibold"
            >
                Palette
            </h2>
            <span class="text-fg-secondary text-[12px]">
                {hasSelect
                    ? `${selectedCount} selected`
                    : '16 colors · click to edit · drag onto an app to override'}
            </span>
        </div>
        <div class="flex shrink-0 items-center gap-1">
            {#if hasSelect}
                <button
                    class="text-accent hover:text-accent-hover h-7 px-2.5 text-[12px] transition-colors"
                    onclick={clearColorSelection}>Clear selection</button
                >
            {/if}
            <button
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-7 px-2.5 text-[12px] transition-colors"
                onclick={shufflePalette}
                title="Shuffle ANSI color roles (experimental)">Shuffle</button
            >
            <button
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-7 px-2.5 text-[12px] transition-colors"
                onclick={randomPalette}
                title="Generate palette from a random shade (experimental)"
                >Randomize</button
            >
        </div>
    </div>

    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <!-- 8 columns. Each column has a label, the normal color, and the bright color. -->
    <div
        bind:this={gridEl}
        class="grid grid-cols-4 gap-1.5 sm:grid-cols-8"
        role="grid"
        tabindex={-1}
        aria-label="Palette colours"
        onkeydown={handleGridKey}
    >
        {#each PALETTE_COLUMN_NAMES as column, i}
            <div class="flex min-w-0 flex-col gap-1.5">
                <span
                    class="text-fg-secondary select-none whitespace-nowrap text-[10px] min-[1100px]:text-[11.5px]"
                    title={column}>{column}</span
                >
                {#each [i, i + 8] as idx}
                    <ColorSwatch
                        color={palette[idx]}
                        index={idx}
                        label={ANSI_COLOR_NAMES[idx]}
                        name={SWATCH_NAMES[idx]}
                        role={SWATCH_SHORT_CODES[idx]}
                        contrastAgainst={palette[0]}
                        locked={locked[idx] || false}
                        selected={selected[idx] || false}
                        active={activeIndex === idx}
                        focused={focusedIndex === idx}
                        onclick={() => openColorPicker(idx)}
                    />
                {/each}
            </div>
        {/each}
    </div>
</section>
