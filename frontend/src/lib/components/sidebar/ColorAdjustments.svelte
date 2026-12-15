<script lang="ts">
    import {onDestroy} from 'svelte';
    import AdjustmentSlider from './AdjustmentSlider.svelte';
    import CurvesEditor from '$lib/components/wallpaper-editor/CurvesEditor.svelte';
    import {
        getAdjustments,
        adjustPalette,
        setAdjustments,
        getPalette,
        getBasePalette,
        setAdjustedPalette,
        getBaseExtendedColors,
        setAdjustedExtendedColors,
        getPaletteCurvePoints,
        setPaletteCurvePoints,
        getHistorySnapshot,
        getThemeRevision,
        hasAnySelection,
    } from '$lib/stores/theme.svelte';
    import {pushState} from '$lib/stores/history.svelte';
    import {ADJUSTMENT_LIMITS} from '$lib/constants/colors';
    import {DEFAULT_ADJUSTMENTS} from '$lib/types/theme';
    import {debounce} from '$lib/utils/debounce';
    import {hexToRgb} from '$lib/utils/color';
    import {t, tn, N_} from '$lib/i18n/i18n.svelte';

    let adj = $derived(getAdjustments());
    let fineTuneOpen = $state(false);
    let curvePoints = $state<[number, number][]>([]);

    // Sync store → local on external changes (undo/redo)
    $effect(() => {
        const stored = getPaletteCurvePoints();
        if (JSON.stringify(stored) !== JSON.stringify(curvePoints)) {
            curvePoints = stored.map(([x, y]) => [x, y]);
        }
    });

    // Build a palette luminance histogram (Gaussian bumps at each color's L)
    let paletteHistogram = $derived.by(() => {
        const pal = getPalette();
        const hist = new Array(256).fill(0);
        const sigma = 8;
        for (const hex of pal) {
            if (!hex || hex.length < 7) continue;
            const {r, g, b} = hexToRgb(hex);
            const lum = Math.round((Math.max(r, g, b) + Math.min(r, g, b)) / 2);
            for (let i = 0; i < 256; i++) {
                const d = i - lum;
                hist[i] += Math.exp((-d * d) / (2 * sigma * sigma));
            }
        }
        return hist;
    });

    function handleCurveChange() {
        beginEdit('curve');
        adjustPalette(getAdjustments(), curvePoints);
        editRevision = getThemeRevision();
        endEdit();
    }

    const mainSliderDefs = [
        {key: 'vibrance', label: N_('Vibrance')},
        {key: 'temperature', label: N_('Temperature')},
        {key: 'hueShift', label: N_('Hue shift')},
        {key: 'contrast', label: N_('Contrast')},
    ] as const;

    const fineSliderDefs = [
        {key: 'saturation', label: N_('Saturation')},
        {key: 'brightness', label: N_('Brightness')},
        {key: 'shadows', label: N_('Shadows')},
        {key: 'highlights', label: N_('Highlights')},
        {key: 'tint', label: N_('Tint')},
        {key: 'blackPoint', label: N_('Black point')},
        {key: 'whitePoint', label: N_('White point')},
        {key: 'gamma', label: N_('Gamma')},
    ] as const;

    // Push before editing, so Undo works even while a debounce/RPC is pending.
    let editKind: 'slider' | 'nudge' | 'curve' | null = null;
    let editRevision = -1;
    const endEdit = debounce(() => {
        editKind = null;
    }, 500);

    function beginEdit(kind: typeof editKind) {
        if (editKind !== kind || editRevision !== getThemeRevision()) {
            pushState(getHistorySnapshot());
        }
        endEdit.cancel();
        editKind = kind;
    }

    function handleSliderInput(key: string, value: number) {
        beginEdit('slider');
        const newAdj = {...getAdjustments(), [key]: value};
        adjustPalette(newAdj);
        editRevision = getThemeRevision();
    }

    function handleSliderCommit() {
        editKind = null;
    }

    function resetAll() {
        endEdit.cancel();
        editKind = null;
        pushState(getHistorySnapshot());
        setAdjustments({...DEFAULT_ADJUSTMENTS});
        curvePoints = [];
        setPaletteCurvePoints([]);
        setAdjustedPalette(getBasePalette());
        setAdjustedExtendedColors(getBaseExtendedColors());
    }

    type AdjustmentKey =
        | (typeof mainSliderDefs)[number]['key']
        | (typeof fineSliderDefs)[number]['key'];

    function nudge(key: AdjustmentKey, delta: number) {
        const current = getAdjustments();
        const limits = ADJUSTMENT_LIMITS[key];
        const next = Math.max(
            limits.min,
            Math.min(limits.max, current[key] + delta)
        );
        if (next === current[key]) return;

        beginEdit('nudge');
        const newAdj = {...current, [key]: next};
        adjustPalette(newAdj);
        editRevision = getThemeRevision();
        endEdit();
    }

    onDestroy(() => {
        endEdit.cancel();
    });

    type Nudge = {
        label: string;
        title: string;
        key: AdjustmentKey;
        delta: number;
    };

    // The main row keeps the `main` nudges `Warm`, `Cool` and `+S`.
    const MAIN_NUDGES: Nudge[] = [
        {
            label: N_('Warmer'),
            title: N_('Warmer (temperature +15)'),
            key: 'temperature',
            delta: 15,
        },
        {
            label: N_('Cooler'),
            title: N_('Cooler (temperature −15)'),
            key: 'temperature',
            delta: -15,
        },
        {
            label: N_('More vivid'),
            title: N_('Saturate 15%'),
            key: 'saturation',
            delta: 15,
        },
    ];

    const FINE_NUDGES: Nudge[] = [
        {
            label: N_('−H'),
            title: N_('Shift hue −15°'),
            key: 'hueShift',
            delta: -15,
        },
        {
            label: N_('+H'),
            title: N_('Shift hue +15°'),
            key: 'hueShift',
            delta: 15,
        },
        {
            label: N_('−S'),
            title: N_('Desaturate 15%'),
            key: 'saturation',
            delta: -15,
        },
    ];

    function isChanged(key: AdjustmentKey): boolean {
        return adj[key] !== ADJUSTMENT_LIMITS[key].default;
    }
    let fineChangedCount = $derived(
        fineSliderDefs.filter(def => isChanged(def.key)).length +
            (curvePoints.length > 0 ? 1 : 0)
    );
</script>

{#snippet slider(def: {key: AdjustmentKey; label: string})}
    <AdjustmentSlider
        label={t(def.label)}
        value={adj[def.key]}
        min={ADJUSTMENT_LIMITS[def.key].min}
        max={ADJUSTMENT_LIMITS[def.key].max}
        step={ADJUSTMENT_LIMITS[def.key].step}
        defaultValue={ADJUSTMENT_LIMITS[def.key].default}
        oninput={v => handleSliderInput(def.key, v)}
        oncommit={handleSliderCommit}
    />
{/snippet}

{#snippet nudgeButton(v: Nudge)}
    <button
        type="button"
        class="border-border text-fg-secondary hover:border-border-focus hover:text-fg-primary h-7 border px-2.5 text-[12px] transition-colors"
        onclick={() => nudge(v.key, v.delta)}
        title={t(v.title)}
        aria-label={t(v.title)}>{t(v.label)}</button
    >
{/snippet}

<section class="border-border flex flex-col gap-[18px] border-b px-4 py-[18px]">
    <div class="flex flex-wrap items-center gap-1.5">
        {#each MAIN_NUDGES as v}
            {@render nudgeButton(v)}
        {/each}
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary h-7 px-2.5 text-[12px] transition-colors"
            onclick={resetAll}
            title={t('Reset all adjustments and the curve')}
        >
            {t('Reset')}
        </button>
    </div>

    <div class="flex flex-col gap-3">
        {#each mainSliderDefs as def (def.key)}
            {@render slider(def)}
        {/each}
    </div>

    <div class="flex flex-col">
        <button
            type="button"
            class="text-fg-primary flex w-full items-center gap-2 text-start text-[12.5px] font-medium"
            aria-expanded={fineTuneOpen}
            aria-controls="fine-tune-content"
            onclick={() => (fineTuneOpen = !fineTuneOpen)}
        >
            <svg
                class="text-fg-secondary h-3 w-3 shrink-0 transition-transform duration-150 {fineTuneOpen
                    ? 'rotate-90'
                    : 'rtl:rotate-180'}"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"><path d="M9 6l6 6-6 6"></path></svg
            >
            <span class="flex-1">{t('Fine-tune')}</span>
            {#if fineChangedCount > 0}
                <span class="text-accent text-[11px] font-normal"
                    >{tn(
                        '{count} changed',
                        '{count} changed',
                        fineChangedCount
                    )}</span
                >
            {/if}
        </button>
        <!-- The content stays mounted while closed, so the curve keeps its state. -->
        <div
            id="fine-tune-content"
            class="flex flex-col gap-3.5 pt-3.5"
            hidden={!fineTuneOpen}
        >
            <div class="flex flex-col gap-3">
                {#each fineSliderDefs as def (def.key)}
                    {@render slider(def)}
                {/each}
            </div>
            <CurvesEditor
                bind:points={curvePoints}
                histogram={paletteHistogram}
                onchange={handleCurveChange}
                height={120}
                label={t('Curve')}
                compact
            />
            <div class="flex flex-wrap items-center gap-1.5">
                {#each FINE_NUDGES as v}
                    {@render nudgeButton(v)}
                {/each}
            </div>
        </div>
    </div>

    <p class="text-fg-secondary text-[12px] leading-normal">
        {#if hasAnySelection()}
            {t('Adjustments affect only the selected colors.')}
        {:else}
            {t('Shift-click colors to adjust them together.')}
        {/if}
        {t('Locked colors stay the same.')}
    </p>
</section>
