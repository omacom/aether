<script lang="ts">
    import {
        getColorPickerIndex,
        getColorPickerExtKey,
        getColorPickerNativeKey,
        getColorPickerOverrideApp,
        getColorPickerOverrideRole,
        closeColorPicker,
        getEyedropperActive,
        setEyedropperActive,
        getColorPickerModel,
        setColorPickerModel,
        COLOR_MODELS,
        type ColorModel,
    } from '$lib/stores/ui.svelte';
    import {
        getPalette,
        getWallpaperPath,
        getThemeColors,
        getNativeColors,
        getLockedColors,
        setLockedColor,
        getExtendedColors,
        clearExtendedColor,
        getAppOverrides,
        removeAppOverride,
    } from '$lib/stores/theme.svelte';
    import {
        SWATCH_NAMES,
        SHADE_KEYS,
        EXTENDED_COLOR_LABELS,
    } from '$lib/constants/colors';
    import {applyInspectorColor} from '$lib/actions/colorActions';
    import {appLabel} from '$lib/constants/apps';
    import {onDestroy, untrack} from 'svelte';
    import {
        hexToRgb,
        rgbToHex,
        hexToHsl,
        hslToHex,
        hexToOklch,
        oklchToHex,
        isValidHex,
        contrastRatio,
        contrastLevel,
        copyColor,
        bestInk,
    } from '$lib/utils/color';
    import {
        getRecentColors,
        pushRecentColor,
    } from '$lib/stores/recentColors.svelte';
    import ShadeGrid from './ShadeGrid.svelte';
    import ChannelSlider from './ChannelSlider.svelte';
    import LockIcon from '$lib/components/shared/LockIcon.svelte';
    import ExpandableSection from '$lib/components/shared/ExpandableSection.svelte';
    import Segmented from '$lib/components/shared/Segmented.svelte';
    import {clamp} from '$lib/utils/math';

    const ROLE_LABELS: Record<string, string> = {
        background: 'Background',
        foreground: 'Foreground',
        bg: 'Background',
        fg: 'Foreground',
        black: 'Black',
        red: 'Red',
        green: 'Green',
        yellow: 'Yellow',
        blue: 'Blue',
        magenta: 'Magenta',
        cyan: 'Cyan',
        white: 'White',
        bright_black: 'Bright Black',
        bright_red: 'Bright Red',
        bright_green: 'Bright Green',
        bright_yellow: 'Bright Yellow',
        bright_blue: 'Bright Blue',
        bright_magenta: 'Bright Magenta',
        bright_cyan: 'Bright Cyan',
        bright_white: 'Bright White',
        ...EXTENDED_COLOR_LABELS,
    };

    let idx = $derived(getColorPickerIndex());
    let extKey = $derived(getColorPickerExtKey());
    let nativeKey = $derived(getColorPickerNativeKey());
    let isShade = $derived(SHADE_KEYS.includes(extKey));
    let isPinned = $derived(isShade && !!getExtendedColors()[extKey]);
    let overrideApp = $derived(getColorPickerOverrideApp());
    let overrideRole = $derived(getColorPickerOverrideRole());
    let isExtended = $derived(extKey !== '');
    let isOverride = $derived(overrideApp !== '' && overrideRole !== '');

    let overrideValue = $derived(
        isOverride ? getAppOverrides()[overrideApp]?.[overrideRole] || '' : ''
    );

    let colors = $derived(getThemeColors(overrideApp));
    let currentColor = $derived(
        nativeKey
            ? getNativeColors()[nativeKey]
            : isOverride || isExtended
              ? colors[overrideRole || extKey]
              : getPalette()[idx]
    );

    let isAnsi = $derived(idx >= 0);
    let locked = $derived(isAnsi ? getLockedColors()[idx] || false : false);

    let title = $derived(
        nativeKey
            ? nativeKey.replace(/[_-]/g, ' ')
            : isOverride
              ? ROLE_LABELS[overrideRole] || overrideRole
              : isExtended
                ? EXTENDED_COLOR_LABELS[extKey] || extKey
                : SWATCH_NAMES[idx] || ''
    );
    // The mono label under the name: `colorN` for a palette slot.
    let subtitle = $derived(
        nativeKey
            ? `Imported · ${nativeKey}`
            : isOverride
              ? `${appLabel(overrideApp)} override · ${overrideValue ? 'custom' : 'computed'}`
              : isExtended
                ? `${extKey}${isShade ? (isPinned ? ' · pinned' : ' · automatic') : ''}`
                : `color${idx}`
    );

    let eyedropperActive = $derived(getEyedropperActive());
    let hasWallpaper = $derived(!!getWallpaperPath());

    let hexInput = $state('');
    let isValid = $derived(isValidHex(hexInput));
    let rgb = $derived(hexToRgb(currentColor));

    function applyColor(hex: string) {
        if (locked) return;
        hexInput = hex;
        applyInspectorColor(hex);
    }

    function handleHexInput(value: string) {
        const hex = value.trim();
        hexInput = /^[0-9a-f]{6}$/i.test(hex) ? `#${hex}` : hex;
        if (isValidHex(hexInput)) applyColor(hexInput);
    }

    function handleRgbChange(channel: 'r' | 'g' | 'b', value: number) {
        const c = hexToRgb(currentColor);
        c[channel] = value;
        applyColor(rgbToHex(c.r, c.g, c.b));
    }

    let hsl = $state(untrack(() => hexToHsl(currentColor)));
    let oklch = $state(untrack(() => hexToOklch(currentColor)));
    let syncedTarget = '';
    let authoredHex = '';
    let authoredModel: ColorModel | null = null;
    let colorTarget = $derived(
        nativeKey
            ? `native:${nativeKey}`
            : isOverride
              ? `override:${overrideApp}:${overrideRole}`
              : isExtended
                ? `extended:${extKey}`
                : `ansi:${idx}`
    );

    // Preserve the user's model coordinates while converting through the
    // palette's hex storage. This keeps neutral hues and slider positions from
    // snapping after every quantized RGB update.
    $effect(() => {
        const target = colorTarget;
        const hex = currentColor;
        hexInput = hex;
        const authoredUpdate = target === syncedTarget && hex === authoredHex;
        if (!authoredUpdate || authoredModel !== 'hsl') {
            hsl = hexToHsl(hex);
        }
        if (!authoredUpdate || authoredModel !== 'oklch') {
            oklch = hexToOklch(hex);
        }
        syncedTarget = target;
        authoredHex = hex;
    });

    function applyModelColor(hex: string, model: ColorModel) {
        authoredHex = hex;
        authoredModel = model;
        applyColor(hex);
    }

    function handleHslChange(channel: 'h' | 's' | 'l', value: number) {
        hsl = {...hsl, [channel]: value};
        applyModelColor(hslToHex(hsl.h, hsl.s, hsl.l), 'hsl');
    }

    const HARMONY: {label: string; delta: number; title: string}[] = [
        {label: 'An−', delta: -30, title: 'Analogous −30°'},
        {label: 'Tri+', delta: 120, title: 'Triad +120°'},
        {label: 'Comp', delta: 180, title: 'Complement +180°'},
        {label: 'Tri−', delta: 240, title: 'Triad +240° (−120°)'},
        {label: 'An+', delta: 30, title: 'Analogous +30°'},
    ];

    const MODEL_LABELS: Record<ColorModel, string> = {
        rgb: 'RGB',
        hsl: 'HSL',
        oklch: 'OKLCH',
    };
    const MODEL_OPTIONS = COLOR_MODELS.map(id => ({
        value: id,
        label: MODEL_LABELS[id],
    }));
    let activeModel = $derived(getColorPickerModel());

    function parseEditedNumber(raw: string): number | null {
        const normalized = raw.replace(/[°%]/g, '').trim().replace(',', '.');
        if (!normalized) return null;
        const n = Number(normalized);
        return Number.isFinite(n) ? n : null;
    }

    function makeCommitHandler<C extends string>(
        channel: C,
        handle: (c: C, value: number) => void,
        max: number,
        transform: (n: number) => number = n => n
    ): (raw: string) => void {
        return raw => {
            const n = parseEditedNumber(raw);
            if (n === null) return;
            handle(channel, clamp(transform(n), 0, max));
        };
    }

    let harmonyColors = $derived(
        HARMONY.map(h => ({
            ...h,
            hex: hslToHex(hsl.h + h.delta, hsl.s, hsl.l),
        }))
    );

    // Debounce so a slider drag records only the value the user settles on,
    // not every intermediate hex produced during the gesture.
    const RECENT_RECORD_DELAY_MS = 600;
    let recordTimer: ReturnType<typeof setTimeout> | null = null;
    $effect(() => {
        const hex = currentColor;
        if (!isValidHex(hex)) return;
        if (recordTimer) clearTimeout(recordTimer);
        recordTimer = setTimeout(
            () => pushRecentColor(hex),
            RECENT_RECORD_DELAY_MS
        );
    });
    onDestroy(() => {
        if (recordTimer) clearTimeout(recordTimer);
    });

    let contrast = $derived.by(() => {
        const key = overrideRole || extKey;
        if (key === 'selection_foreground')
            return {
                anchor: colors.selection,
                label: 'selection fill',
                fill: false,
            };
        if (key === 'selection' || key === 'selection_background')
            return {
                anchor: colors.selection_foreground,
                label: 'selected text',
                fill: true,
            };
        if (
            idx === 0 ||
            key === 'background' ||
            key === 'bg' ||
            key.endsWith('_bg')
        )
            return {
                anchor: colors.foreground,
                label: 'foreground color',
                fill: true,
            };
        return {
            anchor: colors.background,
            label: 'background color',
            fill: false,
        };
    });
    let ratio = $derived(contrastRatio(currentColor, contrast.anchor));
    let level = $derived(contrastLevel(ratio));

    const LEVEL_CHIP: Record<ReturnType<typeof contrastLevel>, string> = {
        AAA: 'bg-success text-success-fg',
        AA: 'bg-success text-success-fg',
        'AA-L': 'bg-warning text-warning-fg',
        fail: 'bg-destructive text-destructive-fg',
    };

    function toggleLock() {
        if (isAnsi) setLockedColor(idx, !locked);
    }

    function handleResetOverride() {
        if (isOverride) {
            removeAppOverride(overrideApp, overrideRole);
            closeColorPicker();
        }
    }

    const RGB_CHANNELS = ['r', 'g', 'b'] as const;
    const RGB_LABELS = {r: 'R', g: 'G', b: 'B'};

    function channelGradient(channel: 'r' | 'g' | 'b'): string {
        const lo = {...rgb, [channel]: 0};
        const hi = {...rgb, [channel]: 255};
        return `linear-gradient(to right, ${rgbToHex(lo.r, lo.g, lo.b)}, ${rgbToHex(hi.r, hi.g, hi.b)})`;
    }

    const HSL_CHANNELS = ['h', 's', 'l'] as const;
    const HSL_LABELS = {h: 'H', s: 'S', l: 'L'};
    const HSL_MAX = {h: 360, s: 100, l: 100};
    const HSL_SUFFIX = {h: '°', s: '%', l: '%'};
    const HUE_RAINBOW =
        'linear-gradient(to right, #ff0000, #ffff00, #00ff00, #00ffff, #0000ff, #ff00ff, #ff0000)';

    function hslChannelGradient(channel: 'h' | 's' | 'l'): string {
        if (channel === 'h') return HUE_RAINBOW;
        if (channel === 's') {
            return `linear-gradient(to right, ${hslToHex(hsl.h, 0, hsl.l)}, ${hslToHex(hsl.h, 100, hsl.l)})`;
        }
        return `linear-gradient(to right, #000, ${hslToHex(hsl.h, hsl.s, 50)}, #fff)`;
    }

    type OklchChannel = 'l' | 'c' | 'h';

    const OKLCH_CHANNELS: readonly OklchChannel[] = ['l', 'c', 'h'] as const;
    const OKLCH_LABELS: Record<OklchChannel, string> = {l: 'L', c: 'C', h: 'H'};
    const OKLCH_STEP: Record<OklchChannel, number> = {l: 0.1, c: 0.001, h: 1};
    const OKLCH_MAX: Record<OklchChannel, number> = {l: 100, c: 0.4, h: 360};
    const OKLCH_FROM_SLIDER: Record<OklchChannel, number> = {
        l: 1 / 100,
        c: 1,
        h: 1,
    };

    let oklchSlider = $derived<Record<OklchChannel, number>>({
        l: oklch.l / OKLCH_FROM_SLIDER.l,
        c: oklch.c / OKLCH_FROM_SLIDER.c,
        h: oklch.h / OKLCH_FROM_SLIDER.h,
    });

    function handleOklchChange(channel: OklchChannel, sliderValue: number) {
        oklch = {
            ...oklch,
            [channel]: sliderValue * OKLCH_FROM_SLIDER[channel],
        };
        applyModelColor(oklchToHex(oklch.l, oklch.c, oklch.h), 'oklch');
    }

    function oklchChannelGradient(channel: OklchChannel): string {
        const steps = 12;
        const stops: string[] = [];
        for (let i = 0; i <= steps; i++) {
            const t = i / steps;
            if (channel === 'l') stops.push(oklchToHex(t, oklch.c, oklch.h));
            else if (channel === 'c')
                stops.push(oklchToHex(oklch.l, t * OKLCH_MAX.c, oklch.h));
            else stops.push(oklchToHex(oklch.l, oklch.c, t * 360));
        }
        return `linear-gradient(to right, ${stops.join(', ')})`;
    }

    function formatOklch(channel: OklchChannel): string {
        if (channel === 'l') return `${Number((oklch.l * 100).toFixed(1))}%`;
        if (channel === 'c') return oklch.c.toFixed(3);
        return `${Math.round(oklch.h)}°`;
    }

    let recents = $derived(getRecentColors());
    let moreOpen = $state(false);
</script>

{#snippet eyebrow(text: string)}
    <span
        class="text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]"
        >{text}</span
    >
{/snippet}

<div class="flex min-h-0 flex-col gap-5 overflow-y-auto px-4 py-[18px]">
    <div class="flex min-w-0 flex-col gap-5">
        <header class="flex items-start gap-2">
            <div class="min-w-0 flex-1">
                <div
                    class="text-fg-primary truncate text-[14px] font-semibold"
                    {title}
                >
                    {title}
                </div>
                <div
                    class="text-fg-secondary truncate font-mono text-[11px]"
                    title={subtitle}
                >
                    {subtitle}
                </div>
            </div>
            {#if isAnsi}
                <button
                    type="button"
                    class="border-border flex h-[30px] shrink-0 items-center gap-1.5 border px-2 text-[12px] transition-colors {locked
                        ? 'text-accent bg-accent-muted'
                        : 'text-fg-secondary hover:text-fg-primary hover:bg-bg-hover'}"
                    onclick={toggleLock}
                    aria-pressed={locked}
                    title={locked ? 'Unlock color' : 'Lock color'}
                >
                    <LockIcon {locked} size="h-[13px] w-[13px]" />
                    {locked ? 'Locked' : 'Lock'}
                </button>
            {:else if isPinned}
                <button
                    class="border-border hover:bg-bg-hover text-fg-primary h-[30px] shrink-0 border px-2 text-[12px]"
                    onclick={() => clearExtendedColor(extKey)}
                    title="Use the automatic shade">Reset to auto</button
                >
            {:else if overrideValue}
                <button
                    class="border-border hover:bg-bg-hover text-fg-primary h-[30px] shrink-0 border px-2 text-[12px]"
                    onclick={handleResetOverride}
                    title="Use the theme color">Reset override</button
                >
            {/if}
        </header>

        <div
            class="border-border relative h-[clamp(56px,9vh,96px)] shrink-0 border"
            style:background-color={currentColor}
        >
            <span
                class="absolute bottom-2 left-2.5 select-none text-[20px] font-semibold leading-none"
                style:color={bestInk(currentColor)}
                aria-hidden="true">Aa</span
            >
        </div>

        <section class="flex flex-col gap-2">
            {@render eyebrow('Hex')}
            <div class="flex gap-1">
                <input
                    type="text"
                    class="text-fg-primary bg-bg-primary h-[34px] min-w-0 flex-1 border px-2.5 font-mono text-[13px] font-medium uppercase outline-none transition-colors disabled:cursor-not-allowed disabled:opacity-50
                      {isValid
                        ? 'focus:border-accent border-border'
                        : 'border-destructive'}"
                    data-color-hex-input
                    value={hexInput}
                    oninput={e => handleHexInput(e.currentTarget.value)}
                    onkeydown={e => {
                        if (e.key === 'Escape') hexInput = currentColor;
                    }}
                    onblur={() => {
                        if (!isValid) hexInput = currentColor;
                    }}
                    maxlength={7}
                    spellcheck={false}
                    disabled={locked}
                    aria-label="Hex value"
                    aria-invalid={!isValid}
                    aria-describedby={isValid ? undefined : 'hex-input-error'}
                />
                <button
                    type="button"
                    class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-[34px] w-[34px] shrink-0 items-center justify-center border transition-colors"
                    onclick={() => copyColor(currentColor)}
                    title="Copy hex"
                    aria-label="Copy hex"
                >
                    <svg
                        class="h-[14px] w-[14px]"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                    >
                        <path
                            d="M9 9h13v13H9z M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"
                        ></path>
                    </svg>
                </button>
                <button
                    type="button"
                    class="border-border flex h-[34px] w-[34px] shrink-0 items-center justify-center border transition-colors disabled:cursor-not-allowed disabled:opacity-40 {eyedropperActive
                        ? 'text-accent bg-accent-muted'
                        : 'text-fg-secondary hover:text-fg-primary hover:bg-bg-hover'}"
                    onclick={() => setEyedropperActive(!eyedropperActive)}
                    disabled={locked || !hasWallpaper}
                    aria-label="Pick color from wallpaper"
                    aria-pressed={eyedropperActive}
                    title={!hasWallpaper
                        ? 'Choose a wallpaper first'
                        : locked
                          ? 'Unlock this color first'
                          : 'Pick from wallpaper'}
                >
                    <svg
                        class="h-[15px] w-[15px]"
                        viewBox="0 0 24 24"
                        fill="currentColor"
                        aria-hidden="true"
                    >
                        <path
                            d="M20.71 5.63l-2.34-2.34a1 1 0 0 0-1.41 0l-3.12 3.12-1.93-1.93-1.41 1.41 1.42 1.42L3 16.25V21h4.75l8.92-8.92 1.42 1.42 1.41-1.41-1.92-1.92 3.12-3.12a1 1 0 0 0 .01-1.42ZM6.92 19 5 17.08l8.06-8.06 1.92 1.92Z"
                        />
                    </svg>
                </button>
            </div>
            {#if !isValid}
                <p id="hex-input-error" class="text-destructive text-[11px]">
                    Enter a 6-digit hex like #1a2b3c
                </p>
            {/if}
        </section>
    </div>

    <div class="flex min-w-0 flex-col gap-5">
        <section class="flex flex-col gap-2.5">
            <div class="flex items-center justify-between gap-2">
                {@render eyebrow(MODEL_LABELS[activeModel])}
                <Segmented
                    options={MODEL_OPTIONS}
                    value={activeModel}
                    onchange={setColorPickerModel}
                    size="sm"
                    mono
                    label="Color model"
                />
            </div>

            {#if activeModel === 'rgb'}
                {#each RGB_CHANNELS as channel}
                    <ChannelSlider
                        label={RGB_LABELS[channel]}
                        value={rgb[channel]}
                        max={255}
                        display={String(rgb[channel])}
                        gradient={channelGradient(channel)}
                        disabled={locked}
                        onchange={v => handleRgbChange(channel, Math.round(v))}
                        oncommit={makeCommitHandler(
                            channel,
                            handleRgbChange,
                            255,
                            Math.round
                        )}
                    />
                {/each}
            {:else if activeModel === 'hsl'}
                {#each HSL_CHANNELS as channel}
                    <ChannelSlider
                        label={HSL_LABELS[channel]}
                        value={hsl[channel]}
                        max={HSL_MAX[channel]}
                        display={`${Math.round(hsl[channel])}${HSL_SUFFIX[channel]}`}
                        gradient={hslChannelGradient(channel)}
                        disabled={locked}
                        onchange={v => handleHslChange(channel, v)}
                        oncommit={makeCommitHandler(
                            channel,
                            handleHslChange,
                            HSL_MAX[channel],
                            Math.round
                        )}
                    />
                {/each}
            {:else}
                {#each OKLCH_CHANNELS as channel}
                    <ChannelSlider
                        label={OKLCH_LABELS[channel]}
                        value={oklchSlider[channel]}
                        max={OKLCH_MAX[channel]}
                        step={OKLCH_STEP[channel]}
                        display={formatOklch(channel)}
                        gradient={oklchChannelGradient(channel)}
                        disabled={locked}
                        onchange={v => handleOklchChange(channel, v)}
                        oncommit={makeCommitHandler(
                            channel,
                            handleOklchChange,
                            OKLCH_MAX[channel],
                            channel === 'l'
                                ? n => Math.round(n * 10) / 10
                                : channel === 'c'
                                  ? n => Math.round(n * 1000) / 1000
                                  : Math.round
                        )}
                    />
                {/each}
            {/if}
        </section>

        <section class="flex flex-col gap-2" data-inspector-contrast>
            {@render eyebrow('Contrast')}
            <div
                class="border-border flex items-center gap-3 border px-3 py-2.5"
            >
                <span
                    class="flex h-9 w-12 shrink-0 items-center justify-center text-[18px] font-semibold"
                    style:background-color={contrast.fill
                        ? currentColor
                        : contrast.anchor}
                    style:color={contrast.fill ? contrast.anchor : currentColor}
                    aria-hidden="true">Aa</span
                >
                <span
                    class="text-fg-primary flex-1 font-mono text-[14px] tabular-nums"
                    data-contrast-ratio>{ratio.toFixed(1)} : 1</span
                >
                <span
                    class="px-2 py-0.5 text-[11px] font-semibold {LEVEL_CHIP[
                        level
                    ]}"
                    data-contrast-level>{level}</span
                >
            </div>
            <span class="text-fg-secondary text-[11px]"
                >{`${contrast.fill ? 'Contrast with the' : 'On the'} ${contrast.label}`}{level ===
                'AA-L'
                    ? ' · Large text only'
                    : ''}</span
            >
        </section>
    </div>

    <div class="flex min-w-0 flex-col gap-5">
        <section class="flex flex-col gap-2">
            {@render eyebrow('Shades')}
            <ShadeGrid
                hue={hsl.h}
                saturation={hsl.s}
                lightness={hsl.l}
                disabled={locked}
                onselect={c => applyColor(c)}
            />
        </section>

        <ExpandableSection
            title="More color tools"
            variant="group"
            bind:expanded={moreOpen}
        >
            <div class="flex flex-col gap-5 pt-2">
                <section class="flex flex-col gap-2">
                    {@render eyebrow('Harmony')}
                    <div class="grid grid-cols-5 gap-1">
                        {#each harmonyColors as h}
                            <button
                                type="button"
                                class="border-border hover:border-border-focus flex flex-col items-stretch border transition-colors disabled:opacity-40"
                                onclick={() => applyColor(h.hex)}
                                disabled={locked}
                                title="{h.title} · {h.hex}"
                            >
                                <span
                                    class="block h-7 w-full"
                                    style:background-color={h.hex}
                                ></span>
                                <span
                                    class="text-fg-secondary py-[3px] text-center font-mono text-[9.5px] font-medium leading-none"
                                    >{h.label}</span
                                >
                            </button>
                        {/each}
                    </div>
                </section>

                {#if recents.length > 0}
                    <section class="flex flex-col gap-2">
                        {@render eyebrow('Recent')}
                        <div class="grid grid-cols-12 gap-[3px]">
                            {#each recents as hex}
                                <button
                                    type="button"
                                    class="aspect-square shadow-[inset_0_0_0_1px_rgba(128,128,128,0.2)] transition-transform hover:-translate-y-px disabled:opacity-40"
                                    style:background-color={hex}
                                    onclick={() => applyColor(hex)}
                                    disabled={locked}
                                    title={hex}
                                    aria-label="Apply {hex}"
                                ></button>
                            {/each}
                        </div>
                    </section>
                {/if}

                <label
                    class="text-fg-secondary flex items-center justify-between gap-2 text-[12px] {locked
                        ? 'cursor-not-allowed opacity-50'
                        : 'cursor-pointer'}"
                    title={locked
                        ? 'Color is locked'
                        : 'Open the system color picker'}
                >
                    <span>System color picker</span>
                    <input
                        type="color"
                        value={currentColor}
                        oninput={e => applyColor(e.currentTarget.value)}
                        disabled={locked}
                        class="h-6 w-10 cursor-pointer border-0 bg-transparent p-0 disabled:cursor-not-allowed"
                        aria-label="Native color picker"
                    />
                </label>
            </div>
        </ExpandableSection>
    </div>
</div>
