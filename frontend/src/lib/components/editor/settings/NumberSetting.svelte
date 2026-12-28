<script lang="ts">
    import {untrack} from 'svelte';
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
        settingId,
        shownNumber,
        type NumberDescriptor,
    } from '$lib/constants/theme-settings';
    import {t} from '$lib/i18n/i18n.svelte';
    import SettingRow from './SettingRow.svelte';
    import {announce} from './announce.svelte';
    import {settingStatus, type Status} from './status';

    let {
        setting,
        note,
        marked = false,
    }: {setting: NumberDescriptor; note?: string; marked?: boolean} = $props();

    let info = $derived(getSettingState(setting.key));
    let disabled = $derived(
        getLookAvailability() !== 'editable' || info.value?.state === 'locked'
    );
    let number = $derived(shownNumber(setting, info.value));
    let mixed = $derived(Array.isArray(info.value?.value));
    let label = $derived(t(setting.label));
    let id = $derived(settingId(setting.key));
    let position = $derived(
        Math.max(
            setting.min,
            Math.min(number ?? setting.fallback, setting.soft)
        )
    );
    let fill = $derived(
        ((position - setting.min) / (setting.soft - setting.min)) * 100
    );
    let valueText = $derived(
        number !== null
            ? `${number} ${setting.unit}`
            : mixed
              ? `${(info.value!.value as number[]).join(' ')} ${setting.unit}`
              : t('Not set')
    );

    let slider = $state<HTMLInputElement>();
    // What the user typed and has not committed.
    let draft = $state<string | null>(null);
    let invalid = $state(false);

    // A value from elsewhere (slider, undo, the other palette) replaces what
    // was typed.
    let signature = $derived(
        JSON.stringify([getShownMode(), info.value ?? null])
    );
    $effect(() => {
        const _ = signature;
        untrack(() => {
            draft = null;
            invalid = false;
        });
    });

    let status = $derived.by((): Status => {
        if (invalid) {
            return {
                warn: true,
                parts: [
                    {
                        before: t('Enter {min} to {max}', {
                            // ASCII digits, the only ones the field takes.
                            min: String(setting.min),
                            max: String(setting.max),
                        }),
                    },
                ],
            };
        }
        return settingStatus(setting, info, {
            mode: getShownMode(),
            twoPalettes: hasTwoPalettes(),
            note,
        });
    });

    function write(shown: number) {
        setSetting(setting.key, shown / setting.scale);
    }

    function clear() {
        draft = null;
        invalid = false;
        if (!info.value) return;
        clearSetting(setting.key);
        announce(t('{setting} cleared', {setting: label}));
    }

    function clearByButton() {
        clear();
        // The button goes away, so the focus moves to the unset control.
        slider?.focus();
    }

    function step(key: string, from: number): number | null {
        const by: Record<string, number> = {
            ArrowUp: 1,
            ArrowRight: 1,
            ArrowDown: -1,
            ArrowLeft: -1,
            PageUp: 10,
            PageDown: -10,
        };
        if (key === 'Home') return setting.min;
        if (key === 'End') return setting.soft;
        if (!(key in by)) return null;
        return Math.max(setting.min, Math.min(setting.max, from + by[key]));
    }

    function sliderKeydown(e: KeyboardEvent) {
        if (e.ctrlKey || e.altKey || e.metaKey || disabled) return;
        if (e.key === 'Delete' || e.key === 'Backspace') {
            e.preventDefault();
            clear();
            return;
        }
        const next = step(e.key, number ?? setting.fallback);
        if (next === null) return;
        e.preventDefault();
        // A held key is one undo step, like a drag.
        if (!e.repeat) beginSettingGesture();
        write(next);
    }

    let dragging = false;
    function pointerDown(e: PointerEvent) {
        if (e.button !== 0 || disabled) return;
        dragging = true;
        beginSettingGesture();
        const end = (up: Event) => {
            window.removeEventListener('pointerup', end);
            window.removeEventListener('pointercancel', end);
            // A click where the hidden thumb waits changes no input value.
            if (up.type === 'pointerup' && number === null && slider)
                write(Number(slider.value));
            dragging = false;
            endSettingGesture();
        };
        window.addEventListener('pointerup', end);
        window.addEventListener('pointercancel', end);
    }

    function commit() {
        if (draft === null) return;
        const text = draft.trim().replace(/\s*%$/, '');
        if (text === '') {
            clear();
            return;
        }
        const next = Number(text);
        if (/^\d+$/.test(text) && next >= setting.min && next <= setting.max) {
            draft = null;
            invalid = false;
            write(next);
        } else invalid = true;
    }

    function fieldKeydown(e: KeyboardEvent) {
        if (e.key === 'Enter') commit();
        else if (e.key === 'Escape') {
            if (draft === null) return;
            e.stopPropagation();
            draft = null;
            invalid = false;
        } else if (
            ['ArrowUp', 'ArrowDown', 'PageUp', 'PageDown'].includes(e.key)
        ) {
            e.preventDefault();
            const next = step(e.key, number ?? setting.fallback)!;
            draft = null;
            invalid = false;
            write(next);
        }
    }
</script>

<SettingRow
    {id}
    {label}
    {status}
    clearable={!disabled && (!!info.value || invalid)}
    onclear={clearByButton}
>
    <div class="flex min-w-0 flex-1" dir="ltr">
        <input
            bind:this={slider}
            type="range"
            class="setting-slider"
            class:unset={number === null}
            style:--fill="{fill}%"
            min={setting.min}
            max={setting.soft}
            step="1"
            value={position}
            {disabled}
            aria-label={label}
            aria-valuetext={valueText}
            aria-describedby="{id}-status"
            data-control
            oninput={e => {
                // A drag writes each step. Other input is one step by itself.
                if (!dragging) endSettingGesture();
                write(Number(e.currentTarget.value));
            }}
            onpointerdown={pointerDown}
            onkeydown={sliderKeydown}
            onkeyup={endSettingGesture}
            onblur={endSettingGesture}
        />
    </div>
    <input
        type="text"
        inputmode="numeric"
        dir="ltr"
        class="bg-bg-primary text-fg-primary placeholder:!text-fg-secondary h-7 w-[58px] shrink-0 border px-1.5 text-end font-mono text-[12px] tabular-nums disabled:opacity-60 {invalid ||
        marked
            ? 'border-destructive'
            : 'border-border-input'}"
        value={draft ?? number ?? ''}
        placeholder={mixed ? '···' : '—'}
        {disabled}
        aria-label={label}
        aria-invalid={invalid || marked || undefined}
        aria-describedby="{id}-status"
        data-field
        onfocus={e => e.currentTarget.select()}
        oninput={e => (draft = e.currentTarget.value)}
        onkeydown={fieldKeydown}
        onblur={commit}
    />
    <span
        class="text-fg-secondary w-4 shrink-0 text-[11px]"
        aria-hidden="true"
        dir="ltr">{setting.unit}</span
    >
</SettingRow>

<style>
    .setting-slider[type='range'] {
        -webkit-appearance: none;
        appearance: none;
        width: 100%;
        height: 24px;
        margin: 0;
        background: none;
        cursor: pointer;
    }
    .setting-slider[type='range']::-webkit-slider-runnable-track {
        height: 4px;
        background: linear-gradient(
            to right,
            var(--color-accent) var(--fill),
            var(--color-bg-elevated) var(--fill)
        );
    }
    .setting-slider[type='range']::-webkit-slider-thumb {
        -webkit-appearance: none;
        width: 12px;
        height: 16px;
        margin-top: -6px;
        background: var(--color-fg-primary);
        box-shadow: 0 0 0 2px var(--color-bg-secondary);
        cursor: pointer;
    }
    /* Not set: a dashed track and no thumb, so no value looks chosen. */
    .setting-slider.unset[type='range']::-webkit-slider-runnable-track {
        background: repeating-linear-gradient(
            to right,
            var(--color-border-input) 0 4px,
            transparent 4px 8px
        );
    }
    .setting-slider.unset[type='range']::-webkit-slider-thumb {
        opacity: 0;
    }
    .setting-slider.unset[type='range']:focus-visible::-webkit-slider-thumb {
        opacity: 0.5;
    }
    .setting-slider[type='range']:focus-visible {
        outline: 1px solid var(--color-accent);
        outline-offset: 1px;
    }
    .setting-slider[type='range']:disabled {
        cursor: default;
        opacity: 0.45;
    }
</style>
