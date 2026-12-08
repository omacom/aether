<script lang="ts">
    import {untrack} from 'svelte';
    import {endGesture, getColors, getLockedKeys, setColor, toggleLocked} from '$lib/stores/editor.svelte';
    import {COLOR_MODELS, getColorModel, getSelectedKey, setColorModel, type ColorModel} from '$lib/stores/ui.svelte';
    import {keyLabel} from '$lib/constants/palette-keys';
    import {
        contrastGrade,
        contrastRatio,
        hexToOKLCH,
        oklchToHexGamutSafe,
        relativeLuminance,
        SURFACE_KEYS,
    } from '$lib/utils/oklab-shift';
    import {contrastInk, copyColor, hexToHsl, hexToRgb, hslToHex, isValidHex, rgbToHex} from '$lib/utils/color';
    import {clamp} from '$lib/utils/math';
    import ChannelSlider from './ChannelSlider.svelte';
    import ShadeGrid from './ShadeGrid.svelte';
    import LockIcon from '$lib/components/shared/LockIcon.svelte';
    import Segmented from '$lib/components/shared/Segmented.svelte';

    const MODEL_LABELS: Record<ColorModel, string> = {oklch: 'OKLCH', hsl: 'HSL', rgb: 'RGB'};
    const MODEL_OPTIONS = COLOR_MODELS.map(value => ({value, label: MODEL_LABELS[value]}));
    const GRADE_CHIP: Record<string, string> = {
        AAA: 'bg-success text-success-fg',
        AA: 'bg-success text-success-fg',
        'AA-L': 'bg-warning text-warning-fg',
        fail: 'bg-destructive text-destructive-fg',
    };

    let key = $derived(getSelectedKey());
    let colors = $derived(getColors());
    let current = $derived(colors[key] ?? '#000000');
    let locked = $derived(!!getLockedKeys()[key]);
    let model = $derived(getColorModel());

    let hexInput = $state('');
    let hexValid = $derived(isValidHex(hexInput));
    $effect(() => {
        hexInput = current;
    });

    let hsl = $state(untrack(() => hexToHsl(current)));
    let oklch = $state(untrack(() => hexToOKLCH(current)));
    let rgb = $derived(hexToRgb(current));
    let authored = {key: '', hex: '', model: '' as ColorModel | ''};

    $effect(() => {
        const hex = current;
        const own = authored.key === key && authored.hex === hex;
        if (!own || authored.model !== 'hsl') hsl = hexToHsl(hex);
        if (!own || authored.model !== 'oklch') oklch = hexToOKLCH(hex);
    });

    function apply(hex: string, m: ColorModel | '' = '') {
        if (locked) return;
        authored = {key, hex: hex.toLowerCase(), model: m};
        setColor(key, hex);
    }

    function onHex(value: string) {
        hexInput = value;
        const v = value.startsWith('#') ? value : `#${value}`;
        if (isValidHex(v)) apply(v);
    }

    function setRgb(ch: 'r' | 'g' | 'b', v: number) {
        const c = {...rgb, [ch]: Math.round(clamp(v, 0, 255))};
        apply(rgbToHex(c.r, c.g, c.b), 'rgb');
    }

    function setHsl(ch: 'h' | 's' | 'l', v: number) {
        hsl = {...hsl, [ch]: v};
        apply(hslToHex(hsl.h, hsl.s, hsl.l), 'hsl');
    }

    function setOklch(ch: 'L' | 'C' | 'H', v: number) {
        oklch = {...oklch, [ch]: v};
        apply(oklchToHexGamutSafe(oklch), 'oklch');
    }

    const parse = (raw: string) => {
        const n = Number(raw.replace(/[°%]/g, '').trim().replace(',', '.'));
        return raw.trim() && Number.isFinite(n) ? n : null;
    };

    const commitWith = (fn: (v: number) => void, max: number, scale = 1) => (raw: string) => {
        const n = parse(raw);
        if (n !== null) fn(clamp(n * scale, 0, max));
        endGesture();
    };

    function ramp(fn: (t: number) => string, steps = 12): string {
        return `linear-gradient(to right, ${Array.from({length: steps + 1}, (_, i) => fn(i / steps)).join(', ')})`;
    }

    let onSurface = $derived((SURFACE_KEYS as readonly string[]).includes(key));
    let anchorKey = $derived(onSurface ? 'foreground' : 'background');
    let anchor = $derived(colors[anchorKey] ?? (onSurface ? '#ffffff' : '#000000'));
    let ratio = $derived(contrastRatio(current, anchor));
    let grade = $derived(contrastGrade(ratio));
    let luminance = $derived(relativeLuminance(current) * 100);
</script>

{#snippet eyebrow(text: string)}
    <span class="text-fg-dimmed text-[10px] font-semibold uppercase tracking-[0.14em]">{text}</span>
{/snippet}

<aside class="bg-bg-secondary border-border flex w-[284px] shrink-0 flex-col gap-4 overflow-y-auto border-l p-4" aria-label="Color inspector">
    <header class="flex items-start gap-2">
        <div class="min-w-0 flex-1">
            <div class="text-fg-primary truncate text-[13px] font-semibold" data-part="inspector-title">{keyLabel(key)}</div>
            <div class="text-fg-dimmed truncate font-mono text-[10.5px]">{key}</div>
        </div>
        <button
            type="button"
            class="border-border flex h-7 w-7 shrink-0 items-center justify-center border transition-colors {locked
                ? 'text-accent bg-accent-muted'
                : 'text-fg-dimmed hover:text-fg-primary hover:bg-bg-hover'}"
            onclick={() => toggleLocked(key)}
            aria-pressed={locked}
            aria-label={locked ? 'Unlock' : 'Lock'}
            title={locked ? 'Unlock' : 'Lock'}
        >
            <LockIcon {locked} size="h-3.5 w-3.5" />
        </button>
    </header>

    <div class="border-border relative h-20 shrink-0 border" style:background-color={current}>
        <span class="absolute bottom-2 left-2.5 text-[20px] font-semibold leading-none" style:color={contrastInk(current)} aria-hidden="true">Aa</span>
    </div>

    <div class="flex gap-1">
        <input
            type="text"
            class="text-fg-primary bg-bg-primary h-8 min-w-0 flex-1 border px-2.5 font-mono text-[12.5px] font-medium uppercase outline-none disabled:opacity-50 {hexValid
                ? 'border-border focus:border-accent'
                : 'border-destructive'}"
            value={hexInput}
            oninput={e => onHex(e.currentTarget.value)}
            onblur={() => (hexInput = current)}
            maxlength={7}
            spellcheck={false}
            disabled={locked}
            aria-label="Hex"
            aria-invalid={!hexValid}
            data-color-hex-input
        />
        <button
            type="button"
            class="border-border text-fg-dimmed hover:text-fg-primary hover:bg-bg-hover flex h-8 w-8 shrink-0 items-center justify-center border"
            onclick={() => copyColor(current)}
            title="Copy hex"
            aria-label="Copy hex"
        >
            <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
                ><path d="M9 9h13v13H9z M5 15H2V2h13v3"></path></svg
            >
        </button>
    </div>

    <section class="flex flex-col gap-2.5">
        <div class="flex items-center justify-between">
            {@render eyebrow(MODEL_LABELS[model])}
            <Segmented options={MODEL_OPTIONS} value={model} onchange={setColorModel} size="sm" mono label="Color model" />
        </div>
        {#if model === 'oklch'}
            <ChannelSlider
                label="L"
                value={oklch.L * 100}
                max={100}
                step={0.1}
                display="{(oklch.L * 100).toFixed(1)}%"
                gradient={ramp(t => oklchToHexGamutSafe({...oklch, L: t}))}
                disabled={locked}
                onchange={v => setOklch('L', v / 100)}
                oncommit={commitWith(v => setOklch('L', v), 1, 0.01)}
            />
            <ChannelSlider
                label="C"
                value={oklch.C}
                max={0.37}
                step={0.001}
                display={oklch.C.toFixed(3)}
                gradient={ramp(t => oklchToHexGamutSafe({...oklch, C: t * 0.37}))}
                disabled={locked}
                onchange={v => setOklch('C', v)}
                oncommit={commitWith(v => setOklch('C', v), 0.37)}
            />
            <ChannelSlider
                label="H"
                value={oklch.H}
                max={360}
                step={1}
                display="{Math.round(oklch.H)}°"
                gradient={ramp(t => oklchToHexGamutSafe({...oklch, H: t * 360}))}
                disabled={locked}
                onchange={v => setOklch('H', v)}
                oncommit={commitWith(v => setOklch('H', v), 360)}
            />
        {:else if model === 'hsl'}
            <ChannelSlider
                label="H"
                value={hsl.h}
                max={360}
                display="{Math.round(hsl.h)}°"
                gradient={ramp(t => hslToHex(t * 360, hsl.s, hsl.l))}
                disabled={locked}
                onchange={v => setHsl('h', v)}
                oncommit={commitWith(v => setHsl('h', v), 360)}
            />
            <ChannelSlider
                label="S"
                value={hsl.s}
                max={100}
                display="{Math.round(hsl.s)}%"
                gradient={ramp(t => hslToHex(hsl.h, t * 100, hsl.l), 4)}
                disabled={locked}
                onchange={v => setHsl('s', v)}
                oncommit={commitWith(v => setHsl('s', v), 100)}
            />
            <ChannelSlider
                label="L"
                value={hsl.l}
                max={100}
                display="{Math.round(hsl.l)}%"
                gradient={ramp(t => hslToHex(hsl.h, hsl.s, t * 100), 4)}
                disabled={locked}
                onchange={v => setHsl('l', v)}
                oncommit={commitWith(v => setHsl('l', v), 100)}
            />
        {:else}
            {#each ['r', 'g', 'b'] as const as ch (ch)}
                <ChannelSlider
                    label={ch.toUpperCase()}
                    value={rgb[ch]}
                    max={255}
                    display={String(rgb[ch])}
                    gradient="linear-gradient(to right, {rgbToHex(ch === 'r' ? 0 : rgb.r, ch === 'g' ? 0 : rgb.g, ch === 'b' ? 0 : rgb.b)}, {rgbToHex(
                        ch === 'r' ? 255 : rgb.r,
                        ch === 'g' ? 255 : rgb.g,
                        ch === 'b' ? 255 : rgb.b
                    )})"
                    disabled={locked}
                    onchange={v => setRgb(ch, v)}
                    oncommit={commitWith(v => setRgb(ch, v), 255)}
                />
            {/each}
        {/if}
    </section>

    <section class="flex flex-col gap-1.5" data-inspector-contrast>
        {@render eyebrow('Contrast')}
        <div class="border-border flex items-center gap-2.5 border px-2.5 py-2">
            <span
                class="flex h-8 w-10 shrink-0 items-center justify-center text-[16px] font-semibold"
                style:background-color={anchor}
                style:color={current}
                title="on {anchorKey}"
                aria-hidden="true">Aa</span
            >
            <span class="flex flex-1 flex-col leading-tight">
                <span class="text-fg-primary font-mono text-[13px] tabular-nums" data-contrast-ratio>{ratio.toFixed(2)}:1</span>
                <span class="text-fg-dimmed font-mono text-[10px] tabular-nums">Y {luminance.toFixed(1)}% · {anchorKey === 'foreground' ? 'on FG' : 'on BG'}</span>
            </span>
            <span class="px-1.5 py-0.5 text-[10.5px] font-semibold {GRADE_CHIP[grade]}" data-contrast-level>{grade}</span>
        </div>
    </section>

    <section class="flex flex-col gap-1.5">
        {@render eyebrow('Shades')}
        <ShadeGrid hue={hsl.h} saturation={hsl.s} lightness={hsl.l} disabled={locked} onselect={c => apply(c)} />
    </section>
</aside>
