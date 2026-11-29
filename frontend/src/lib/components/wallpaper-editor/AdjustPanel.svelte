<script lang="ts">
    import ExpandableSection from '$lib/components/shared/ExpandableSection.svelte';
    import CurvesEditor from './CurvesEditor.svelte';
    import SliderRow from './SliderRow.svelte';
    import {
        DEFAULT_FILTERS,
        hasPaletteGrade,
        buildPaletteLUT,
        autoLevelsCurve,
        autoContrastCurve,
        autoWhiteBalance,
        computeChannelHistograms,
        type Filters,
        type CurveChannel,
    } from '$lib/utils/canvas-filters';
    import {getPalette} from '$lib/stores/theme.svelte';
    import {isLightColor} from '$lib/utils/color';
    import {showToast} from '$lib/stores/ui.svelte';

    const MAX_PALETTE_STOPS = 4;

    type SliderDef = {
        key: keyof Filters;
        label: string;
        min: number;
        max: number;
    };

    let {
        filters = $bindable(),
        histogram = [] as number[],
        imgEl = null as HTMLImageElement | null,
        channel = $bindable<CurveChannel>('rgb'),
    }: {
        filters: Filters;
        histogram?: number[];
        imgEl?: HTMLImageElement | null;
        channel?: CurveChannel;
    } = $props();

    const CHANNELS: {id: CurveChannel; label: string; key: keyof Filters}[] = [
        {id: 'rgb', label: 'RGB', key: 'curvePoints'},
        {id: 'r', label: 'R', key: 'curvePointsR'},
        {id: 'g', label: 'G', key: 'curvePointsG'},
        {id: 'b', label: 'B', key: 'curvePointsB'},
    ];
    let curveKey = $derived(
        CHANNELS.find(c => c.id === channel)?.key ?? 'curvePoints'
    ) as 'curvePoints' | 'curvePointsR' | 'curvePointsG' | 'curvePointsB';

    const defaults = DEFAULT_FILTERS as unknown as Record<string, number>;
    const values = () => filters as unknown as Record<string, number>;

    function update(key: string, value: number) {
        filters = {...filters, [key]: value};
    }

    const GROUPS: {id: string; title: string; sliders: SliderDef[]}[] = [
        {
            id: 'light',
            title: 'Light',
            sliders: [
                {key: 'exposure', label: 'Exposure', min: -100, max: 100},
                {key: 'brightness', label: 'Brightness', min: 0, max: 200},
                {key: 'contrast', label: 'Contrast', min: 0, max: 200},
                {key: 'highlights', label: 'Highlights', min: -100, max: 100},
                {key: 'shadows', label: 'Shadows', min: -100, max: 100},
            ],
        },
        {
            id: 'color',
            title: 'Color',
            sliders: [
                {key: 'saturation', label: 'Saturation', min: 0, max: 200},
                {key: 'temperature', label: 'Temperature', min: -100, max: 100},
                {key: 'tint', label: 'Tint', min: -100, max: 100},
                {key: 'hueRotate', label: 'Hue Shift', min: 0, max: 360},
                {key: 'fade', label: 'Fade', min: 0, max: 100},
            ],
        },
        {
            id: 'detail',
            title: 'Detail',
            sliders: [
                {key: 'blur', label: 'Blur', min: 0, max: 100},
                {key: 'sharpen', label: 'Sharpen', min: 0, max: 100},
                {key: 'clarity', label: 'Clarity', min: 0, max: 100},
                {key: 'grain', label: 'Grain', min: 0, max: 10},
                {key: 'vignette', label: 'Vignette', min: 0, max: 100},
                {key: 'noise', label: 'Color Noise', min: 0, max: 100},
            ],
        },
        {
            id: 'effects',
            title: 'Effects',
            sliders: [
                {key: 'sepia', label: 'Sepia', min: 0, max: 100},
                {key: 'posterize', label: 'Posterize', min: 0, max: 10},
                {key: 'pixelate', label: 'Pixelate', min: 0, max: 100},
                {key: 'oilPaint', label: 'Oil Paint', min: 0, max: 10},
                {key: 'invert', label: 'Invert', min: 0, max: 100},
            ],
        },
    ];

    function changedIn(sliders: SliderDef[]): number {
        return sliders.filter(s => values()[s.key] !== defaults[s.key]).length;
    }

    // `Light` and `Color` start open. A group opens when its first slider
    // changes, so a changed slider never hides in a closed group.
    let open = $state<Record<string, boolean>>({
        light: true,
        color: true,
        detail: false,
        effects: false,
        palette: false,
    });
    const lastChanged: Record<string, number> = {};

    $effect(() => {
        for (const group of GROUPS) {
            const n = changedIn(group.sliders);
            if (n > 0 && !(lastChanged[group.id] > 0)) open[group.id] = true;
            lastChanged[group.id] = n;
        }
    });

    // Auto enhance. Each button is one undo step.
    function handleAutoLevels() {
        if (histogram.length !== 256) return;
        const points = autoLevelsCurve(histogram);
        if (points.length === 0) {
            showToast('Image already uses full tonal range');
            return;
        }
        filters = {...filters, curvePoints: points};
        showToast('Auto levels applied');
    }

    function handleAutoContrast() {
        filters = {...filters, curvePoints: autoContrastCurve()};
        showToast('Auto contrast applied');
    }

    function handleAutoWhiteBalance() {
        if (!imgEl) return;
        const {temperature, tint} = autoWhiteBalance(
            computeChannelHistograms(imgEl)
        );
        if (Math.abs(temperature) < 2 && Math.abs(tint) < 2) {
            showToast('White balance already neutral');
            return;
        }
        filters = {...filters, temperature, tint};
        showToast(`Auto WB · temp ${temperature}, tint ${tint}`);
    }

    // Palette grade: the current theme colors become the stops of a ramp.
    let paletteColors = $derived.by(() => {
        const seen = new Set<string>();
        const out: string[] = [];
        for (const c of getPalette()) {
            if (!c || !c.startsWith('#') || c.length < 7) continue;
            const key = c.toLowerCase();
            if (seen.has(key)) continue;
            seen.add(key);
            out.push(c);
        }
        return out;
    });

    function togglePaletteStop(hex: string) {
        const stops = filters.paletteStops;
        const idx = stops.findIndex(s => s.toLowerCase() === hex.toLowerCase());
        let next: string[];
        if (idx >= 0) next = stops.filter((_, i) => i !== idx);
        else if (stops.length >= MAX_PALETTE_STOPS) return;
        else next = [...stops, hex];
        filters = {...filters, paletteStops: next};
    }

    function clearPaletteStops() {
        filters = {
            ...filters,
            paletteStops: [],
            paletteStrength: DEFAULT_FILTERS.paletteStrength,
        };
    }

    function stopIndex(hex: string): number {
        return filters.paletteStops.findIndex(
            s => s.toLowerCase() === hex.toLowerCase()
        );
    }

    // The effective ramp, so the strip shows what the grade does.
    let rampPreviewUrl = $derived.by(() => {
        if (filters.paletteStops.length < 2) return '';
        const lut = buildPaletteLUT(filters.paletteStops);
        if (!lut) return '';
        const canvas = document.createElement('canvas');
        canvas.width = 256;
        canvas.height = 1;
        const ctx = canvas.getContext('2d');
        if (!ctx) return '';
        const img = ctx.createImageData(256, 1);
        for (let i = 0; i < 256; i++) {
            img.data[i * 4] = lut[i * 3];
            img.data[i * 4 + 1] = lut[i * 3 + 1];
            img.data[i * 4 + 2] = lut[i * 3 + 2];
            img.data[i * 4 + 3] = 255;
        }
        ctx.putImageData(img, 0, 0);
        return canvas.toDataURL();
    });

    let paletteGradeActive = $derived(hasPaletteGrade(filters));

    const autoButton =
        'text-fg-secondary hover:text-fg-primary border-border hover:bg-bg-hover h-7 border text-[11px] font-medium transition-colors disabled:opacity-45';
</script>

<div class="flex flex-col">
    <section class="border-border border-b px-4 py-3">
        <div class="space-y-2">
            <span class="text-fg-secondary text-[11px] font-medium"
                >Auto enhance</span
            >
            <div class="grid grid-cols-3 gap-1.5">
                <button
                    type="button"
                    class={autoButton}
                    onclick={handleAutoLevels}
                    disabled={histogram.length !== 256}
                    title="Stretch tonal range by setting a curve from 0.5th to 99.5th percentile luminance"
                    >Levels</button
                >
                <button
                    type="button"
                    class={autoButton}
                    onclick={handleAutoContrast}
                    title="Apply a mild S-curve to boost contrast"
                    >Contrast</button
                >
                <button
                    type="button"
                    class={autoButton}
                    onclick={handleAutoWhiteBalance}
                    disabled={!imgEl}
                    title="Auto white balance via gray-world assumption — equalize channel averages"
                    >White Bal.</button
                >
            </div>
        </div>
        <SliderRow
            label="Strength"
            value={filters.strength}
            defaultValue={100}
            min={0}
            max={100}
            raw
            title="Scales all tonal and color adjustments proportionally. 100 = full effect; 0 = no change."
            onchange={v => update('strength', v)}
        />
    </section>

    <section class="border-border border-b px-4 py-3">
        <div class="mb-2 flex items-center justify-between">
            <span
                class="text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]"
                >Curve</span
            >
            <div
                class="border-border flex gap-[2px] border p-[2px]"
                role="group"
                aria-label="Curve channel"
            >
                {#each CHANNELS as item (item.id)}
                    <button
                        type="button"
                        class="chan-btn chan-{item.id} h-[22px] min-w-[28px] px-1.5 font-mono text-[11px] font-semibold transition-colors {channel ===
                        item.id
                            ? 'bg-bg-elevated'
                            : 'hover:bg-bg-hover'}"
                        aria-pressed={channel === item.id}
                        onclick={() => (channel = item.id)}>{item.label}</button
                    >
                {/each}
            </div>
        </div>
        {#key channel}
            <CurvesEditor
                bind:points={filters[curveKey]}
                {histogram}
                {channel}
                onchange={() => {}}
                height={120}
            />
        {/key}
    </section>

    {#each GROUPS as group (group.id)}
        {@const n = changedIn(group.sliders)}
        <ExpandableSection
            title={group.title}
            bind:expanded={open[group.id]}
            suffix={n > 0 ? `${n} changed` : ''}
            suffixAccent
            contentClass="px-4 pb-3"
        >
            {#each group.sliders as s (s.key)}
                <SliderRow
                    label={s.label}
                    value={values()[s.key]}
                    defaultValue={defaults[s.key]}
                    min={s.min}
                    max={s.max}
                    onchange={v => update(s.key, v)}
                />
            {/each}
        </ExpandableSection>
    {/each}

    <ExpandableSection
        title="Palette grade"
        bind:expanded={open.palette}
        suffix={paletteGradeActive ? '1 changed' : ''}
        suffixAccent
        contentClass="px-4 pb-3"
    >
        <div class="space-y-3 pt-1">
            <p class="text-fg-secondary text-[11px] leading-relaxed">
                Click up to {MAX_PALETTE_STOPS} theme colors to build a tone ramp
                (shadows → highlights). Preserves original brightness; only repaints
                hue and saturation.
            </p>

            <div class="grid grid-cols-8 gap-1">
                {#each paletteColors as hex}
                    {@const idx = stopIndex(hex)}
                    {@const picked = idx >= 0}
                    {@const capped =
                        !picked &&
                        filters.paletteStops.length >= MAX_PALETTE_STOPS}
                    <button
                        type="button"
                        class="relative aspect-square border transition-all duration-100
                            {picked
                            ? 'border-accent ring-accent/40 ring-1'
                            : 'border-border hover:border-border-focus'}
                            {capped ? 'opacity-30' : ''}"
                        style="background-color: {hex}"
                        title={picked
                            ? `Stop ${idx + 1} · ${hex} — click to remove`
                            : capped
                              ? `Max ${MAX_PALETTE_STOPS} stops`
                              : `${hex} — click to add as stop`}
                        aria-pressed={picked}
                        aria-label={hex}
                        disabled={capped}
                        onclick={() => togglePaletteStop(hex)}
                    >
                        {#if picked}
                            <span
                                class="absolute inset-0 flex items-center justify-center text-[9px] font-bold tabular-nums"
                                style="color: {isLightColor(hex)
                                    ? '#000'
                                    : '#fff'}">{idx + 1}</span
                            >
                        {/if}
                    </button>
                {/each}
            </div>

            <div class="space-y-1.5">
                <div class="flex items-center justify-between">
                    <span class="text-fg-secondary text-[11px]">
                        {filters.paletteStops.length === 0
                            ? 'No stops selected'
                            : filters.paletteStops.length === 1
                              ? '1 stop — pick one more'
                              : `${filters.paletteStops.length} stops · auto-sorted`}
                    </span>
                    {#if filters.paletteStops.length > 0}
                        <button
                            type="button"
                            class="text-fg-secondary hover:text-fg-primary text-[11px] transition-colors"
                            onclick={clearPaletteStops}>Clear</button
                        >
                    {/if}
                </div>
                {#if filters.paletteStops.length >= 2 && rampPreviewUrl}
                    <img
                        src={rampPreviewUrl}
                        alt="Effective LUT"
                        class="border-border h-6 w-full border"
                        style="image-rendering: pixelated; object-fit: fill;"
                    />
                {:else}
                    <div
                        class="border-border h-6 border"
                        style={filters.paletteStops.length === 1
                            ? `background: ${filters.paletteStops[0]}`
                            : 'background: var(--color-bg-surface)'}
                    ></div>
                {/if}
                <div class="text-fg-secondary flex justify-between text-[10px]">
                    <span>Shadows</span>
                    <span>Midtones</span>
                    <span>Highlights</span>
                </div>
            </div>

            <div>
                <SliderRow
                    label="Strength"
                    value={filters.paletteStrength}
                    defaultValue={DEFAULT_FILTERS.paletteStrength}
                    min={0}
                    max={100}
                    raw
                    disabled={filters.paletteStops.length < 2}
                    onchange={v => update('paletteStrength', v)}
                />
                <p class="text-fg-secondary text-[10px] leading-snug">
                    ≤ 50% reads as a tint · ≥ 60% rebuilds the image in the
                    palette.
                </p>
            </div>
        </div>
    </ExpandableSection>
</div>

<style>
    /* The fixed data colors of CURVE_CHANNEL_COLORS. The selected letter
       uses the primary text color, as the design says. */
    .chan-rgb {
        color: var(--color-fg-secondary);
    }
    .chan-r {
        color: #e0607e;
    }
    .chan-g {
        color: #8fcf9a;
    }
    .chan-b {
        color: #7aa2f7;
    }
    :global(:root.light-mode) .chan-r {
        color: #b4304f;
    }
    :global(:root.light-mode) .chan-g {
        color: #2a7439;
    }
    :global(:root.light-mode) .chan-b {
        color: #1d4ed8;
    }
    /* Doubled class: beats the light-mode letter colors. */
    .chan-btn.chan-btn[aria-pressed='true'] {
        color: var(--color-fg-primary);
    }
</style>
