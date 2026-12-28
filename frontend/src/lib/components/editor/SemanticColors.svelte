<script lang="ts">
    import {THEME_COLOR_GROUPS, SHADE_KEYS} from '$lib/constants/colors';
    import {
        getThemeColors,
        getNativeColors,
        getExtendedColors,
        getSelectedExtColors,
        getWallpaperPath,
        toggleExtColorSelection,
        clearExtendedColor,
        clearExtendedColors,
    } from '$lib/stores/theme.svelte';
    import {
        getColorPickerExtKey,
        getColorPickerNativeKey,
        openExtendedColorPicker,
        openNativeColorPicker,
        setEyedropperActive,
    } from '$lib/stores/ui.svelte';
    import {bestInk, copyColor, isValidHex} from '$lib/utils/color';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import {t, tn} from '$lib/i18n/i18n.svelte';

    let colors = $derived(getThemeColors());
    let native = $derived(getNativeColors());
    let nativeKeys = $derived(Object.keys(native).sort());
    let selected = $derived(getSelectedExtColors());
    let pinned = $derived(SHADE_KEYS.filter(key => getExtendedColors()[key]));
    let menu = $state({open: false, x: 0, y: 0, key: ''});

    function handleClick(e: MouseEvent, key: string) {
        if (e.ctrlKey) copyColor(colors[key]);
        else if (e.shiftKey && !SHADE_KEYS.includes(key))
            toggleExtColorSelection(key);
        else openExtendedColorPicker(key);
    }

    function openMenu(e: MouseEvent, key: string) {
        e.preventDefault();
        menu = {open: true, x: e.clientX, y: e.clientY, key};
    }

    let menuItems = $derived.by(() => {
        const {key} = menu;
        if (!key) return [];
        const items = [
            {
                kind: 'item' as const,
                label: t('Edit color…'),
                onSelect: () => openExtendedColorPicker(key),
                kbd: 'Click',
            },
            {
                kind: 'item' as const,
                label: t('Copy hex'),
                onSelect: () => copyColor(colors[key]),
                kbd: 'Ctrl+Click',
            },
            {
                kind: 'item' as const,
                label: t('Pick from wallpaper'),
                disabled: !getWallpaperPath(),
                onSelect: () => {
                    openExtendedColorPicker(key);
                    setEyedropperActive(true);
                },
            },
        ];
        if (!SHADE_KEYS.includes(key)) {
            items.push({
                kind: 'item' as const,
                label: selected[key] ? t('Deselect') : t('Add to selection'),
                onSelect: () => toggleExtColorSelection(key),
                kbd: 'Shift+Click',
            });
        }
        if (pinned.includes(key)) {
            return [
                ...items,
                {
                    kind: 'item' as const,
                    label: t('Reset to auto'),
                    onSelect: () => clearExtendedColor(key),
                },
            ];
        }
        return items;
    });

    type ShadeState = 'pinned' | 'automatic' | '';

    function roleLabel(name: string, hex: string, state: ShadeState): string {
        const params = {name, hex};
        if (state === 'pinned') return t('{name} {hex}, pinned', params);
        if (state === 'automatic') return t('{name} {hex}, automatic', params);
        return `${name} ${hex}`;
    }

    function roleTitle(name: string, hex: string, state: ShadeState): string {
        const params = {name, hex};
        const first =
            state === 'pinned'
                ? t('{name} · {hex} · pinned', params)
                : state === 'automatic'
                  ? t('{name} · {hex} · automatic', params)
                  : `${name} · ${hex}`;
        return `${first}\n${t(
            'Click to edit · Ctrl+click to copy · Right-click for options'
        )}`;
    }
</script>

<section
    class="@container flex flex-col gap-3"
    aria-labelledby="theme-colors-heading"
>
    <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h2
            id="theme-colors-heading"
            class="text-fg-primary text-[14px] font-semibold"
        >
            {t('Theme colors')}
        </h2>
        <span class="text-fg-secondary text-[12px]"
            >{t('Edit a shade to pin it.')}</span
        >
        {#if pinned.length}
            <button
                class="text-accent ms-auto text-[12px] hover:underline"
                onclick={() => clearExtendedColors(pinned)}
                title={t('Reset all pinned shades to automatic values')}
            >
                {tn(
                    'Reset {count} pinned shade',
                    'Reset {count} pinned shades',
                    pinned.length
                )}
            </button>
        {/if}
    </div>

    <div class="@[456px]:grid-cols-7 grid gap-x-4 gap-y-3">
        {#each THEME_COLOR_GROUPS as group}
            <div
                class="flex min-w-0 flex-col gap-1.5 {group.roles.length === 4
                    ? '@[456px]:col-span-4'
                    : group.roles.length === 3
                      ? '@[456px]:col-span-3'
                      : '@[456px]:col-span-2'}"
                role="group"
                aria-label={t(group.label)}
            >
                <h3 class="text-fg-secondary text-[11.5px] font-medium">
                    {t(group.label)}
                </h3>
                <div class="flex gap-1.5">
                    {#each group.roles as { key, label, name } (key)}
                        {@const hex = colors[key]}
                        {@const active = key === getColorPickerExtKey()}
                        {@const isPinned = pinned.includes(key)}
                        {@const state = isPinned
                            ? 'pinned'
                            : SHADE_KEYS.includes(key)
                              ? 'automatic'
                              : ''}
                        <button
                            class="role-swatch relative flex h-10 min-w-0 flex-1 items-end justify-start px-1.5 pb-1 text-[11px] font-medium transition-transform hover:-translate-y-px"
                            class:active
                            style:background-color={hex}
                            style:color={bestInk(hex)}
                            aria-label={roleLabel(
                                t(name),
                                hex.toUpperCase(),
                                state
                            )}
                            aria-pressed={active || !!selected[key]}
                            data-color-role={key}
                            onclick={e => handleClick(e, key)}
                            oncontextmenu={e => openMenu(e, key)}
                            title={roleTitle(t(name), hex.toUpperCase(), state)}
                        >
                            <span class="truncate">{t(label)}</span>
                            {#if isPinned}
                                <svg
                                    class="absolute end-1 top-1 h-3 w-3"
                                    viewBox="0 0 16 16"
                                    fill="none"
                                    stroke="currentColor"
                                    stroke-width="1.5"
                                    aria-hidden="true"
                                    ><path
                                        d="m6 2 8 8-4 1-2 2-5-5 2-2zM5.5 10.5 2 14"
                                    /></svg
                                >
                            {:else if selected[key]}
                                <svg
                                    class="absolute end-1 top-1 h-3 w-3"
                                    viewBox="0 0 16 16"
                                    fill="none"
                                    stroke="currentColor"
                                    stroke-width="2"
                                    aria-hidden="true"
                                    ><path d="m2 8 4 4 8-8" /></svg
                                >
                            {/if}
                        </button>
                    {/each}
                </div>
            </div>
        {/each}
    </div>

    {#if nativeKeys.length}
        <div class="flex flex-col gap-1.5">
            <h3 class="text-fg-secondary text-[11.5px] font-medium">
                {t('Imported theme values')}
            </h3>
            <div
                class="grid gap-1.5 [grid-template-columns:repeat(auto-fit,minmax(min(100%,210px),1fr))]"
            >
                {#each nativeKeys as key (key)}
                    {@const value = native[key]}
                    {#if isValidHex(value)}
                        <button
                            class="role-swatch flex min-w-0 items-center gap-3 px-2 py-2 text-[11.5px]"
                            class:active={getColorPickerNativeKey() === key}
                            style:background-color={value}
                            style:color={bestInk(value)}
                            aria-pressed={getColorPickerNativeKey() === key}
                            data-color-role={key}
                            title={t('Edit {key} · {hex}', {key, hex: value})}
                            onclick={e =>
                                e.ctrlKey
                                    ? copyColor(value)
                                    : openNativeColorPicker(key)}
                        >
                            <span class="truncate">{key}</span><span
                                class="ms-auto font-mono"
                                dir="ltr">{value.toUpperCase()}</span
                            >
                        </button>
                    {:else}
                        <div
                            class="bg-bg-surface text-fg-secondary col-span-full flex flex-wrap gap-x-3 px-2 py-2 text-[11.5px] [overflow-wrap:anywhere]"
                            title={t('Aether preserves this value on export.')}
                        >
                            <span>{key}</span><code
                                class="select-text"
                                dir="ltr">{value}</code
                            >
                        </div>
                    {/if}
                {/each}
            </div>
        </div>
    {/if}
</section>

<ContextMenu
    open={menu.open}
    x={menu.x}
    y={menu.y}
    items={menuItems}
    onclose={() => (menu.open = false)}
/>

<style>
    .role-swatch {
        box-shadow: inset 0 0 0 1px rgb(128 128 128 / 26%);
    }
    .role-swatch.active {
        box-shadow:
            0 0 0 2px var(--color-bg-primary),
            0 0 0 4px var(--color-fg-primary);
    }
    .role-swatch:focus-visible {
        outline: 2px solid currentColor;
        outline-offset: -3px;
    }
</style>
