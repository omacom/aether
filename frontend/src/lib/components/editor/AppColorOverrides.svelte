<script lang="ts">
    import {
        getThemeColors,
        clearAppOverridesForApp,
        removeAppOverride,
        setAppOverride,
    } from '$lib/stores/theme.svelte';
    import {
        openOverrideColorPicker,
        closeColorPicker,
        getColorPickerOverrideApp,
        getColorPickerOverrideRole,
        getColorDrag,
        setColorDrag,
    } from '$lib/stores/ui.svelte';
    import {bestInk, copyColor} from '$lib/utils/color';
    import {onMount, tick} from 'svelte';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import {appLabel} from '$lib/constants/apps';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import {loadTemplateColors} from '$lib/stores/templateColors.svelte';
    import {getSettings, setNeovimConfig} from '$lib/stores/settings.svelte';
    import {NEOVIM_PRESETS} from '$lib/constants/neovim-presets';
    import {t, splitAt, formatNumber} from '$lib/i18n/i18n.svelte';
    import {followCurrentPlan} from '$lib/components/shared/currentPlan.svelte';
    import {getOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
    import {appList} from '$lib/utils/themeText';

    let selectedApp = $state(getColorPickerOverrideApp());
    let templateColors = $state<Record<string, string[]>>({});
    let loaded = $state(false);
    let colors = $derived(getThemeColors(selectedApp));

    // Short labels for the few ANSI colours that don't fit in a 60px swatch.
    // Anything not listed falls back to the raw role name (truncated by CSS).
    const SHORT_LABELS: Record<string, string> = {
        bright_black: 'br black',
        bright_red: 'br red',
        bright_green: 'br green',
        bright_yellow: 'br yellow',
        bright_blue: 'br blue',
        bright_magenta: 'br magenta',
        bright_cyan: 'br cyan',
        bright_white: 'br white',
        selection_foreground: 'sel fg',
        selection_background: 'sel bg',
        bright_fg: 'br fg',
    };

    let overrides = $derived(getNativeAppOverrides());
    let appOverrides = $derived(
        selectedApp ? overrides[selectedApp] || {} : {}
    );

    // Neovim presets work even when the template has no editable colors.
    let apps = $derived(Object.keys({neovim: [], ...templateColors}).sort());
    const schemes = [...NEOVIM_PRESETS].sort((a, b) =>
        a.name.localeCompare(b.name)
    );
    let config = $derived(getSettings().selectedNeovimConfig);
    let scheme = $derived(schemes.find(preset => preset.config === config));
    let schemeField = $state<HTMLSelectElement>();
    let resetButton = $state<HTMLButtonElement>();

    function chooseScheme(name: string) {
        const preset = schemes.find(s => s.name === name);
        setNeovimConfig(preset?.config ?? '');
    }

    let totalOverrideCount = $derived(
        Object.values(overrides).reduce(
            (sum, o) => sum + Object.keys(o).length,
            0
        )
    );
    let appOverrideCount = $derived(Object.keys(appOverrides).length);

    let plan = followCurrentPlan(
        () =>
            !!getOmarchyCapabilities().themeToml &&
            (!!config || totalOverrideCount > 0)
    );
    // Why a theme is written as colors.toml (C20), or what a theme.toml loses.
    // Chromium colors fit theme.toml, so they are never the reason.
    let formatReason = $derived.by(() => {
        const current = plan();
        if (!current) return '';
        const {format, reason, ignoredPicks} = current;
        if (format !== 'colors.toml')
            return ignoredPicks.length
                ? t('Omarchy will ignore these app colors: {apps}.', {
                      apps: appList(ignoredPicks),
                  })
                : '';
        if (reason === 'neovim')
            return t(
                'This theme is written as colors.toml because of its Neovim colorscheme.'
            );
        if (reason !== 'app-picks') return '';
        const picked = Object.keys(overrides).filter(
            app => app !== 'chromium' && Object.keys(overrides[app]).length > 0
        );
        return picked.length
            ? t(
                  'This theme is written as colors.toml because of its app colors for {apps}.',
                  {apps: appList(picked)}
              )
            : '';
    });
    let appColors = $derived(templateColors[selectedApp] || []);

    onMount(async () => {
        templateColors = await loadTemplateColors();
        if (!apps.includes(selectedApp)) selectedApp = apps[0];
        loaded = true;
    });

    function selectApp(app: string) {
        if (app !== selectedApp && getColorPickerOverrideApp())
            closeColorPicker();
        selectedApp = app;
    }

    // `Show setting` of a refused [browser] color.
    export function showApp(app: string) {
        selectApp(app);
    }

    export async function focusNeovim() {
        selectApp('neovim');
        await tick();
        const target = appOverrideCount ? resetButton : schemeField;
        target?.focus({preventScroll: true});
        target?.scrollIntoView?.({block: 'center'});
    }

    function getRoleLabel(role: string): string {
        return SHORT_LABELS[role] || role.replace(/_/g, ' ');
    }

    function swatchLabel(role: string, hex: string, custom: boolean): string {
        const params = {
            app: appLabel(selectedApp),
            role: role.replace(/_/g, ' '),
            hex,
        };
        return custom
            ? t('{app} {role} {hex}, custom', params)
            : `${params.app} ${params.role} ${hex}`;
    }

    function swatchTitle(role: string, hex: string, custom: boolean): string {
        const state = custom
            ? t('{role} · override {hex}', {role, hex: appOverrides[role]})
            : t('{role} · computed {hex}', {role, hex});
        return `${state}\n${t(
            'Click edit · Right-click for menu · Drag palette color to override'
        )}`;
    }

    let neovimHint = $derived(
        splitAt(
            t(
                'Your Neovim colors take priority. Choose {action} to use a colorscheme.'
            ),
            '{action}'
        )
    );

    let dragOverRole = $state('');

    $effect(() => {
        if (!getColorDrag()) dragOverRole = '';
    });

    function onButtonMouseEnter(role: string) {
        if (getColorDrag()) dragOverRole = role;
    }

    function onButtonMouseUp(e: MouseEvent, role: string) {
        const drag = getColorDrag();
        if (!drag || e.button !== 0) return;
        setColorDrag(null);
        setAppOverride(selectedApp, role, drag.color, true);
        dragOverRole = '';
    }

    let menu = $state({open: false, x: 0, y: 0, role: ''});

    function openMenu(e: MouseEvent, role: string) {
        e.preventDefault();
        menu = {open: true, x: e.clientX, y: e.clientY, role};
    }

    let menuItems = $derived.by(() => {
        const role = menu.role;
        if (!role) return [];
        const isOverridden = !!appOverrides[role];
        return [
            {
                kind: 'item' as const,
                label: t('Edit override…'),
                onSelect: () => openOverrideColorPicker(selectedApp, role),
                kbd: 'Click',
            },
            {
                kind: 'item' as const,
                label: t('Copy hex'),
                onSelect: () => copyColor(colors[role]),
            },
            ...(isOverridden
                ? [
                      {kind: 'divider' as const},
                      {
                          kind: 'item' as const,
                          label: t('Reset to computed'),
                          onSelect: () => removeAppOverride(selectedApp, role),
                          danger: true,
                      },
                  ]
                : []),
        ];
    });
</script>

<section class="bg-bg-secondary border-border border">
    <div
        class="border-border flex flex-wrap items-center gap-2 border-b px-3.5 py-3"
    >
        <h3 class="text-fg-primary text-[13px] font-semibold">
            {t('App color overrides')}
        </h3>
        {#if totalOverrideCount > 0}
            <span
                class="bg-accent-muted text-accent px-[5px] py-px font-mono text-[10px] font-semibold"
                title={t('Active overrides across all apps')}
                >{formatNumber(totalOverrideCount)}</span
            >
        {/if}
        <span class="flex-1"></span>
        {#if appOverrideCount > 0}
            <button
                bind:this={resetButton}
                class="text-destructive text-[11.5px] hover:underline"
                onclick={() => clearAppOverridesForApp(selectedApp)}
                title={t('Reset all overrides for {app}', {
                    app: appLabel(selectedApp),
                })}
            >
                {t('Reset {app}', {app: appLabel(selectedApp)})}
            </button>
        {/if}
    </div>

    <div class="flex flex-col gap-3 px-3.5 pb-3.5 pt-3">
        <p class="text-fg-secondary text-[12px]">
            {t(
                'Choose an app. Click a color or drag a palette color onto it to change only this app.'
            )}
        </p>
        {#if formatReason}
            <p class="text-fg-secondary -mt-1.5 text-[12px]" role="status">
                {formatReason}
            </p>
        {/if}
        <div class="flex flex-wrap gap-1">
            {#each apps as app}
                {@const count = overrides[app]
                    ? Object.keys(overrides[app]).length
                    : 0}
                {@const active = selectedApp === app}
                <button
                    type="button"
                    class="flex h-6 items-center gap-[5px] border px-[9px] text-[11.5px] transition-colors {active
                        ? 'bg-accent-muted border-accent text-accent'
                        : count > 0
                          ? 'border-accent/45 text-fg-secondary hover:border-border-focus'
                          : 'border-border text-fg-secondary hover:border-border-focus'}"
                    onclick={() => selectApp(app)}
                    aria-pressed={active}
                >
                    {appLabel(app)}
                    {#if count > 0}
                        <span
                            class="text-accent font-mono text-[9.5px] font-semibold"
                            >{formatNumber(count)}</span
                        >
                    {/if}
                </button>
            {/each}
        </div>

        {#if selectedApp === 'neovim'}
            <div class="flex flex-col gap-1.5">
                <label class="flex flex-wrap items-center gap-x-4 gap-y-1.5">
                    <span class="text-fg-primary text-[12.5px] font-medium"
                        >{t('Neovim colorscheme')}</span
                    >
                    <span class="relative min-w-0 flex-[1_1_210px]">
                        <select
                            bind:this={schemeField}
                            class="!bg-bg-primary !border-border-input text-fg-primary focus:!border-accent h-8 w-full truncate border pe-8 ps-2.5 text-[12px] disabled:opacity-60"
                            aria-describedby="neovim-scheme-hint"
                            disabled={appOverrideCount > 0}
                            value={scheme?.name ?? (config ? 'custom' : '')}
                            onchange={e => chooseScheme(e.currentTarget.value)}
                        >
                            <option value="">{t('Omarchy default')}</option>
                            {#if config && !scheme}
                                <option value="custom" disabled
                                    >{t('Custom configuration')}</option
                                >
                            {/if}
                            {#each schemes as preset (preset.name)}
                                <option value={preset.name}
                                    >{preset.name} · {preset.author}</option
                                >
                            {/each}
                        </select>
                        <svg
                            class="text-fg-secondary pointer-events-none absolute end-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2"
                            viewBox="0 0 16 16"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.5"
                            aria-hidden="true"><path d="m3 6 5 5 5-5" /></svg
                        >
                    </span>
                </label>
                <p
                    id="neovim-scheme-hint"
                    class="text-fg-secondary text-[12px]"
                >
                    {#if appOverrideCount}
                        {neovimHint[0]}<strong
                            class="text-fg-primary font-medium"
                            >{t('Reset {app}', {app: 'Neovim'})}</strong
                        >{neovimHint[1]}
                    {:else}
                        {t(
                            'Aether remembers this choice for each theme you apply. Custom colors below take priority.'
                        )}
                    {/if}
                </p>
            </div>
        {/if}

        <!-- Color swatches for this app's template variables -->
        {#if appColors.length > 0}
            <div
                class="grid gap-[5px] [grid-template-columns:repeat(auto-fill,minmax(68px,1fr))]"
            >
                {#each appColors as role}
                    {@const display = colors[role]}
                    {@const isOverridden = !!appOverrides[role]}
                    {@const active =
                        getColorPickerOverrideApp() === selectedApp &&
                        getColorPickerOverrideRole() === role}
                    <button
                        class="flex h-[38px] cursor-pointer items-end overflow-hidden px-1.5 pb-1 transition-transform duration-100 hover:-translate-y-px {active
                            ? 'outline-fg-primary outline-2 outline-offset-1'
                            : ''}
                        {dragOverRole === role ? 'z-[1] scale-[1.06]' : ''}"
                        style:background-color={display}
                        style:color={bestInk(display)}
                        aria-pressed={active}
                        aria-label={swatchLabel(role, display, isOverridden)}
                        style:box-shadow={isOverridden || dragOverRole === role
                            ? 'inset 0 0 0 2px var(--color-accent)'
                            : 'inset 0 0 0 1px rgba(128,128,128,0.2)'}
                        onclick={() =>
                            openOverrideColorPicker(selectedApp, role)}
                        oncontextmenu={e => openMenu(e, role)}
                        onmouseenter={() => onButtonMouseEnter(role)}
                        onmouseleave={() => (dragOverRole = '')}
                        onmouseup={e => onButtonMouseUp(e, role)}
                        title={swatchTitle(role, display, isOverridden)}
                    >
                        <span
                            class="block w-full select-none truncate text-start text-[10.5px] leading-none"
                            >{getRoleLabel(role)}</span
                        >
                    </button>
                {/each}
            </div>
        {:else if selectedApp && selectedApp !== 'neovim'}
            <p class="text-fg-dimmed text-[11.5px]">
                {t('No color variables in this template.')}
            </p>
        {:else if !loaded}
            <p class="text-fg-dimmed text-[11.5px]">
                {t('Loading templates…')}
            </p>
        {/if}
    </div>
</section>

<ContextMenu
    open={menu.open}
    x={menu.x}
    y={menu.y}
    items={menuItems}
    onclose={() => (menu = {...menu, open: false})}
/>
