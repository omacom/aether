<script lang="ts">
    import {
        clearSetting,
        getLookAvailability,
        getSettingState,
        getShownMode,
        hasTwoPalettes,
        setSetting,
    } from '$lib/stores/themeDocument.svelte';
    import {
        settingId,
        type ToggleDescriptor,
    } from '$lib/constants/theme-settings';
    import {t, N_} from '$lib/i18n/i18n.svelte';
    import SettingRow from './SettingRow.svelte';
    import {announce} from './announce.svelte';
    import {rovingIndex} from './roving';
    import {settingStatus} from './status';

    let {
        setting,
        note,
        implied,
        marked = false,
    }: {
        setting: ToggleDescriptor;
        note?: string;
        // The value in force when the theme sets none.
        implied?: boolean;
        marked?: boolean;
    } = $props();

    const OPTIONS = [
        {value: undefined, label: N_('Not set')},
        {value: false, label: N_('Off')},
        {value: true, label: N_('On')},
    ];

    let info = $derived(getSettingState(setting.key));
    let disabled = $derived(
        getLookAvailability() !== 'editable' || info.value?.state === 'locked'
    );
    let label = $derived(t(setting.label));
    let id = $derived(settingId(setting.key));
    let current = $derived(
        info.value
            ? (info.value.value as boolean | undefined)
            : implied || undefined
    );
    let rejected = $derived(info.value?.state === 'rejected');
    let status = $derived(
        settingStatus(setting, info, {
            mode: getShownMode(),
            twoPalettes: hasTwoPalettes(),
            note,
        })
    );
    let buttons = $state<HTMLButtonElement[]>([]);

    function choose(value: boolean | undefined) {
        if (value !== undefined) {
            setSetting(setting.key, value);
        } else if (info.value) {
            clearSetting(setting.key);
            announce(t('{setting} cleared', {setting: label}));
        }
    }

    function checkedIndex(): number {
        return OPTIONS.findIndex(option => option.value === current);
    }

    function keydown(e: KeyboardEvent) {
        if (e.ctrlKey || e.altKey || e.metaKey) return;
        if (e.key === 'Delete' || e.key === 'Backspace') {
            e.preventDefault();
            choose(undefined);
            buttons[0]?.focus();
            return;
        }
        const next = rovingIndex(e, checkedIndex(), OPTIONS.length);
        if (next < 0) return;
        e.preventDefault();
        buttons[next].focus();
        choose(OPTIONS[next].value);
    }
</script>

<!-- A boolean needs no clear button, except for a value Omarchy ignores. -->
<SettingRow
    {id}
    {label}
    {status}
    clearable={!disabled && rejected}
    onclear={() => {
        choose(undefined);
        buttons[0]?.focus();
    }}
>
    <div
        class="border-border-input flex min-w-0 flex-1 gap-[2px] border p-[2px] {disabled
            ? 'opacity-60'
            : ''}"
        role="radiogroup"
        tabindex="-1"
        aria-label={label}
        aria-describedby="{id}-status"
        aria-invalid={marked || undefined}
        onkeydown={keydown}
    >
        {#each OPTIONS as option, i (i)}
            {@const checked = current === option.value}
            <button
                bind:this={buttons[i]}
                type="button"
                role="radio"
                aria-checked={checked}
                tabindex={checked ? 0 : -1}
                class="min-h-6 min-w-0 grow px-2 text-[11.5px] font-medium [overflow-wrap:anywhere] disabled:cursor-default {checked
                    ? 'bg-bg-elevated text-fg-primary shadow-[inset_0_0_0_1px_var(--color-border-focus)]'
                    : 'text-fg-secondary enabled:hover:text-fg-primary'}"
                {disabled}
                data-control={checked ? '' : undefined}
                onclick={() => choose(option.value)}>{t(option.label)}</button
            >
        {/each}
    </div>
</SettingRow>
