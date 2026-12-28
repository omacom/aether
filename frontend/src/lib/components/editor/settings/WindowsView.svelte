<script lang="ts">
    import {tick, untrack} from 'svelte';
    import DesktopSample from '../previews/DesktopSample.svelte';
    import NumberSetting from './NumberSetting.svelte';
    import ToggleSetting from './ToggleSetting.svelte';
    import GradientSetting from './GradientSetting.svelte';
    import {
        getLookAvailability,
        getSettingState,
        getTerminalBlur,
        hasTwoPalettes,
        resolvedLook,
        themeHasWindowFrame,
    } from '$lib/stores/themeDocument.svelte';
    import {getSettingTarget, setSettingTarget} from '$lib/stores/ui.svelte';
    import {
        SETTING_GROUPS,
        drawnLook,
        settingId,
        type SettingDescriptor,
    } from '$lib/constants/theme-settings';
    import type {LookKey} from '$lib/types/themeToml';
    import {t} from '$lib/i18n/i18n.svelte';

    let {stacked = false}: {stacked?: boolean} = $props();

    let look = $derived(resolvedLook());
    let terminalBlur = $derived(getTerminalBlur());
    let capped = $derived(drawnLook(look, terminalBlur).capped);
    let readonly = $derived(getLookAvailability() !== 'editable');
    // One border color editor at a time.
    let openKey = $state<LookKey | null>(null);
    // The control that `Show setting` of a dialog points at.
    let marked = $state<string | null>(null);
    let list = $state<HTMLElement>();

    $effect(() => {
        const target = getSettingTarget();
        if (!target || !list) return;
        const known = SETTING_GROUPS.some(group =>
            group.settings.some(s => s.key === target.key)
        );
        // A color key belongs to the Colors view.
        if (!known) return;
        untrack(() => {
            marked = target.key;
            setSettingTarget(null);
            void tick().then(() =>
                list
                    ?.querySelector<HTMLElement>(
                        `[data-setting-row="${settingId(target.key)}"] [data-control]`
                    )
                    ?.focus()
            );
        });
    });

    function noteFor(setting: SettingDescriptor): string | undefined {
        const enabled = getSettingState('hyprland.blur.enabled').value;
        const blurOn = enabled ? enabled.value === true : terminalBlur;
        if (setting.key === 'hyprland.blur.size' && enabled?.value === false)
            return t('No effect while blur is off');
        if (setting.key === 'hyprland.blur.enabled') {
            if (!enabled && terminalBlur)
                return t('On because the theme blurs terminals');
            const opacity = getSettingState('terminal.opacity').value?.value;
            if (blurOn && (opacity === undefined || opacity === 1))
                return t('Shows through see-through terminals');
        }
        if (
            setting.key === 'hyprland.border_size' &&
            !getSettingState(setting.key).value &&
            themeHasWindowFrame()
        )
            return t('The theme draws its own window frame');
        return undefined;
    }
</script>

<div
    class="h-full min-h-0 min-w-0 flex-1 {stacked
        ? 'flex flex-col'
        : 'grid grid-cols-[minmax(0,1fr)_clamp(348px,36%,440px)] grid-rows-[minmax(0,1fr)]'}"
>
    <section
        class="flex min-h-0 min-w-0 flex-col gap-2 {stacked
            ? 'h-[42%] shrink-0 px-3 py-2.5'
            : 'p-4'}"
        aria-label={t('Preview')}
    >
        <div class="min-h-0 flex-1">
            <DesktopSample {look} {terminalBlur} fill />
        </div>
        {#if capped}
            <p class="text-fg-secondary text-[11.5px]">
                {t('The preview draws large values smaller.')}
            </p>
        {/if}
    </section>

    <section
        bind:this={list}
        class="bg-bg-secondary border-border min-h-0 min-w-0 overflow-y-auto pb-6 [scroll-padding:40px] {stacked
            ? 'flex-1 border-t'
            : 'border-s'}"
        aria-label={t('Window settings')}
        onfocusout={() => (marked = null)}
        oninput={() => (marked = null)}
    >
        <div class="px-4 pb-1 pt-3 text-[12px]">
            {#if readonly}
                <p
                    class="border-warning text-fg-primary flex gap-2.5 border px-3 py-2.5"
                >
                    <svg
                        class="text-warning mt-0.5 h-3.5 w-3.5 shrink-0"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        aria-hidden="true"
                        ><path
                            d="M12 9v4m0 4h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"
                        /></svg
                    >
                    <span
                        >{t(
                            'Changing these needs a newer Omarchy. The theme keeps its values.'
                        )}</span
                    >
                </p>
            {:else}
                <p class="text-fg-secondary">
                    {t('Unset settings follow your desktop.')}
                    {#if hasTwoPalettes()}
                        {t('Changes apply to light and dark unless marked.')}
                    {/if}
                </p>
            {/if}
        </div>

        {#each SETTING_GROUPS as group (group.label)}
            <div class="px-4 pt-2.5">
                <h3
                    class="border-border text-fg-primary border-b pb-0.5 text-[12px] font-semibold"
                >
                    {t(group.label)}
                </h3>
                {#each group.settings as setting (setting.key)}
                    {#if setting.kind === 'number'}
                        <NumberSetting
                            {setting}
                            note={noteFor(setting)}
                            marked={marked === setting.key}
                        />
                    {:else if setting.kind === 'toggle'}
                        <ToggleSetting
                            {setting}
                            note={noteFor(setting)}
                            implied={setting.key === 'hyprland.blur.enabled' &&
                                terminalBlur}
                            marked={marked === setting.key}
                        />
                    {:else}
                        <GradientSetting
                            {setting}
                            open={openKey === setting.key}
                            ontoggle={open =>
                                (openKey = open ? setting.key : null)}
                            marked={marked === setting.key}
                        />
                    {/if}
                {/each}
            </div>
        {/each}
    </section>
</div>
