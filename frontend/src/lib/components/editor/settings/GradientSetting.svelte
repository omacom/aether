<script lang="ts">
    import {tick, untrack} from 'svelte';
    import {
        beginSettingGesture,
        clearSetting,
        endSettingGesture,
        getLookAvailability,
        getSettingState,
        getShownMode,
        hasTwoPalettes,
        setSetting,
    } from '$lib/stores/themeDocument.svelte';
    import {
        getExtendedColors,
        getLightMode,
        getNativeColors,
        getPalette,
    } from '$lib/stores/theme.svelte';
    import {
        cssColor,
        formatGradient,
        gradientPalette,
        parseGradient,
        settingId,
        type Gradient,
        type GradientDescriptor,
    } from '$lib/constants/theme-settings';
    import {SWATCH_NAMES} from '$lib/constants/colors';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';
    import {t, N_} from '$lib/i18n/i18n.svelte';
    import {formatList} from '$lib/utils/themeText';
    import SettingRow from './SettingRow.svelte';
    import {announce} from './announce.svelte';
    import {settingStatus} from './status';

    let {
        setting,
        open,
        ontoggle,
        marked = false,
    }: {
        setting: GradientDescriptor;
        open: boolean;
        ontoggle: (open: boolean) => void;
        marked?: boolean;
    } = $props();

    // The swatches of the editor, with their names.
    const SWATCHES = [
        {key: 'accent', label: N_('Accent')},
        {key: 'red', label: SWATCH_NAMES[1]},
        {key: 'yellow', label: SWATCH_NAMES[3]},
        {key: 'green', label: SWATCH_NAMES[2]},
        {key: 'cyan', label: SWATCH_NAMES[6]},
        {key: 'blue', label: SWATCH_NAMES[4]},
        {key: 'magenta', label: SWATCH_NAMES[5]},
        {key: 'foreground', label: SWATCH_NAMES[7]},
        {key: 'muted', label: N_('Muted')},
        {key: 'background', label: SWATCH_NAMES[0]},
    ];
    const MAX_COLORS = 10;

    let info = $derived(getSettingState(setting.key));
    let disabled = $derived(
        getLookAvailability() !== 'editable' || info.value?.state === 'locked'
    );
    let label = $derived(t(setting.label));
    let id = $derived(settingId(setting.key));
    let value = $derived(
        typeof info.value?.value === 'string' ? info.value.value : undefined
    );
    let gradient = $derived(parseGradient(value ?? setting.fallback));
    let names = $derived(
        gradientPalette(
            getPalette(),
            getExtendedColors(),
            getLightMode(),
            getNativeColors()
        )
    );
    let strip = $derived.by(() => {
        if (value === undefined) return undefined;
        const colors = gradient.colors.map(
            c => cssColor(c, names) ?? 'transparent'
        );
        if (colors.length < 2) colors.push(colors[0]);
        return `linear-gradient(90deg, ${colors.join(', ')})`;
    });
    let status = $derived(
        settingStatus(setting, info, {
            mode: getShownMode(),
            twoPalettes: hasTwoPalettes(),
        })
    );
    let angle = $derived(gradient.angle ?? 0);

    let selected = $state(0);
    let stop = $derived(Math.min(selected, gradient.colors.length - 1));
    // Typed and not committed, or refused, by color number.
    let drafts = $state<Record<number, string>>({});
    let invalid = $state<Record<number, boolean>>({});
    let trigger = $state<HTMLButtonElement>();
    let editor = $state<HTMLElement>();

    let signature = $derived(JSON.stringify([getShownMode(), value ?? null]));
    $effect(() => {
        const _ = signature;
        const __ = open;
        untrack(() => {
            drafts = {};
            invalid = {};
        });
    });

    $effect(() => {
        if (open && editor) editor.scrollIntoView?.({block: 'nearest'});
    });

    function nameOf(token: string): string {
        const swatch = SWATCHES.find(s => s.key === token);
        return swatch ? t(swatch.label) : token;
    }

    // A name, a palette key or a literal. Null when Omarchy would refuse it.
    function tokenOf(text: string): string | null {
        const typed = text.trim();
        const lower = typed.toLowerCase();
        const swatch = SWATCHES.find(
            s =>
                t(s.label).toLowerCase() === lower ||
                s.label.toLowerCase() === lower
        );
        if (swatch) return swatch.key;
        const key = lower.replaceAll(' ', '_');
        if (Object.hasOwn(names, key)) return key;
        return !/\s/.test(typed) && cssColor(typed, {}) ? typed : null;
    }

    function write(next: Gradient) {
        setSetting(setting.key, formatGradient(next));
    }

    function setColor(index: number, token: string) {
        const colors = [...gradient.colors];
        colors[index] = token;
        write({...gradient, colors});
    }

    function commit(index: number) {
        if (!(index in drafts)) return;
        const token = tokenOf(drafts[index]);
        if (token === null) {
            invalid[index] = true;
            return;
        }
        delete drafts[index];
        delete invalid[index];
        setColor(index, token);
    }

    async function add() {
        if (gradient.colors.length >= MAX_COLORS) return;
        const colors = [...gradient.colors, 'cyan'];
        write({...gradient, colors});
        selected = colors.length - 1;
    }

    async function remove(index: number) {
        write({
            ...gradient,
            colors: gradient.colors.filter((_, i) => i !== index),
        });
        selected = Math.max(0, index - 1);
        await tick();
        editor
            ?.querySelectorAll<HTMLElement>('[data-swatch]')
            [selected]?.focus();
    }

    function clear() {
        if (!info.value) return;
        clearSetting(setting.key);
        announce(t('{setting} cleared', {setting: label}));
    }

    function stripKeydown(e: KeyboardEvent) {
        if (e.ctrlKey || e.altKey || e.metaKey || disabled) return;
        if (e.key !== 'Delete' && e.key !== 'Backspace') return;
        e.preventDefault();
        clear();
    }

    function rowKeydown(e: KeyboardEvent) {
        if (e.key !== 'Escape' || !open) return;
        e.stopPropagation();
        ontoggle(false);
        trigger?.focus();
    }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div onkeydown={rowKeydown}>
    <SettingRow
        {id}
        {label}
        {status}
        clearable={!disabled && !!info.value}
        onclear={() => {
            clear();
            trigger?.focus();
        }}
    >
        <button
            bind:this={trigger}
            type="button"
            class="text-fg-secondary h-[26px] min-w-0 flex-1 border text-[11.5px] focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-default disabled:opacity-50 {marked
                ? 'border-destructive'
                : 'border-border-input'} {value === undefined
                ? 'enabled:hover:bg-bg-hover enabled:hover:text-fg-primary border-dashed'
                : ''}"
            style:background={strip}
            dir={value === undefined ? undefined : 'ltr'}
            aria-label={t('{setting}: {value}', {
                setting: label,
                value:
                    value === undefined
                        ? t('Not set')
                        : formatList(gradient.colors.map(nameOf)),
            })}
            aria-expanded={open && !disabled}
            aria-controls="{id}-editor"
            aria-describedby="{id}-status"
            data-marked={marked || undefined}
            data-control
            {disabled}
            onclick={() => ontoggle(!open)}
            onkeydown={stripKeydown}
        >
            {value === undefined ? t('Choose colors') : ''}
        </button>
        {#snippet below()}
            {#if open && !disabled}
                <div
                    bind:this={editor}
                    id="{id}-editor"
                    class="editor border-border bg-bg-surface text-fg-secondary mb-1 mt-2 border p-2.5 text-[12px]"
                    role="group"
                    aria-label={label}
                >
                    {#each gradient.colors as color, i (i)}
                        <div class="mb-1.5 flex items-center gap-2">
                            <button
                                type="button"
                                class="h-7 w-7 shrink-0 border-2 focus-visible:outline-2 focus-visible:outline-offset-2 {i ===
                                stop
                                    ? 'border-fg-primary'
                                    : 'border-border'}"
                                style:background-color={cssColor(color, names)}
                                aria-label={t('Color {n}', {n: i + 1})}
                                aria-pressed={i === stop}
                                data-swatch
                                onclick={() => (selected = i)}
                            ></button>
                            <input
                                type="text"
                                dir="ltr"
                                spellcheck="false"
                                autocomplete="off"
                                class="bg-bg-primary text-fg-primary h-7 min-w-0 flex-1 border px-2 font-mono text-[12px] {invalid[
                                    i
                                ]
                                    ? 'border-destructive'
                                    : 'border-border-input'}"
                                value={drafts[i] ?? nameOf(color)}
                                aria-label={t('Color {n}', {n: i + 1})}
                                aria-invalid={invalid[i] || undefined}
                                aria-describedby={invalid[i]
                                    ? `${id}-error-${i}`
                                    : undefined}
                                onfocus={e => {
                                    selected = i;
                                    e.currentTarget.select();
                                }}
                                oninput={e =>
                                    (drafts[i] = e.currentTarget.value)}
                                onkeydown={e => {
                                    if (e.key === 'Enter') commit(i);
                                }}
                                onblur={() => commit(i)}
                            />
                            <button
                                type="button"
                                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[26px] w-[26px] shrink-0 items-center justify-center {gradient
                                    .colors.length > 1
                                    ? ''
                                    : 'invisible'}"
                                aria-label={t('Remove color {n}', {n: i + 1})}
                                title={t('Remove color {n}', {n: i + 1})}
                                onclick={() => remove(i)}
                            >
                                <CloseIcon size="h-3 w-3" />
                            </button>
                        </div>
                        {#if invalid[i]}
                            <p
                                id="{id}-error-{i}"
                                class="text-fg-primary mb-1.5 flex items-center gap-1.5 text-[11.5px]"
                            >
                                <span
                                    class="bg-warning h-1.5 w-1.5 shrink-0"
                                    aria-hidden="true"
                                ></span>
                                {t('Enter a color like #7aa2f7')}
                            </p>
                        {/if}
                    {/each}

                    <button
                        type="button"
                        class="text-accent min-h-6 font-medium underline underline-offset-2 disabled:cursor-default disabled:opacity-50"
                        disabled={gradient.colors.length >= MAX_COLORS}
                        onclick={add}>{t('Add color')}</button
                    >

                    <div class="mb-2.5 mt-1 grid grid-cols-10 gap-1" dir="ltr">
                        {#each SWATCHES as swatch (swatch.key)}
                            <button
                                type="button"
                                class="border-border h-6 min-w-0 border {gradient
                                    .colors[stop] === swatch.key
                                    ? 'outline-fg-primary outline outline-2 outline-offset-1'
                                    : ''} focus-visible:!outline-accent focus-visible:!outline focus-visible:!outline-2 focus-visible:!outline-offset-1"
                                style:background-color={names[swatch.key]}
                                aria-label={t(swatch.label)}
                                title={t(swatch.label)}
                                aria-pressed={gradient.colors[stop] ===
                                    swatch.key}
                                onclick={() => setColor(stop, swatch.key)}
                            ></button>
                        {/each}
                    </div>

                    <div class="flex items-center gap-2.5">
                        <span>{t('Angle')}</span>
                        <div class="flex min-w-0 flex-1" dir="ltr">
                            <input
                                type="range"
                                class="focus-visible:!outline-accent w-full focus-visible:!outline focus-visible:!outline-1 focus-visible:!outline-offset-4 disabled:opacity-40"
                                min="0"
                                max="360"
                                value={Math.max(0, Math.min(360, angle))}
                                disabled={gradient.colors.length < 2}
                                aria-label={t('Angle')}
                                aria-valuetext="{angle}°"
                                onpointerdown={beginSettingGesture}
                                onpointerup={endSettingGesture}
                                onpointercancel={endSettingGesture}
                                onchange={endSettingGesture}
                                onkeydown={e => {
                                    if (!e.repeat) beginSettingGesture();
                                }}
                                onkeyup={endSettingGesture}
                                onblur={endSettingGesture}
                                oninput={e =>
                                    write({
                                        ...gradient,
                                        angle: Number(e.currentTarget.value),
                                    })}
                            />
                        </div>
                        <span class="w-9 font-mono" dir="ltr">{angle}°</span>
                    </div>
                </div>
            {/if}
        {/snippet}
    </SettingRow>
</div>

<style>
    .editor {
        animation: appear 120ms cubic-bezier(0.2, 0.8, 0.2, 1);
    }
    @keyframes appear {
        from {
            opacity: 0;
            transform: translateY(-4px);
        }
    }
    @media (prefers-reduced-motion: reduce) {
        .editor {
            animation: none;
        }
    }
</style>
