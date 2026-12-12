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
    import {onMount} from 'svelte';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import {appLabel} from '$lib/constants/apps';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import {loadTemplateColors} from '$lib/stores/templateColors.svelte';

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

    let apps = $derived(Object.keys(templateColors).sort());

    let totalOverrideCount = $derived(
        Object.values(overrides).reduce(
            (sum, o) => sum + Object.keys(o).length,
            0
        )
    );
    let appOverrideCount = $derived(Object.keys(appOverrides).length);
    let appColors = $derived(templateColors[selectedApp] || []);

    onMount(async () => {
        templateColors = await loadTemplateColors();
        if (!templateColors[selectedApp]) selectedApp = apps[0] ?? '';
        loaded = true;
    });

    function getRoleLabel(role: string): string {
        return SHORT_LABELS[role] || role.replace(/_/g, ' ');
    }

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
                label: 'Edit override…',
                onSelect: () => openOverrideColorPicker(selectedApp, role),
                kbd: 'Click',
            },
            {
                kind: 'item' as const,
                label: 'Copy hex',
                onSelect: () => copyColor(colors[role]),
            },
            ...(isOverridden
                ? [
                      {kind: 'divider' as const},
                      {
                          kind: 'item' as const,
                          label: 'Reset to computed',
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
            App color overrides
        </h3>
        {#if totalOverrideCount > 0}
            <span
                class="bg-accent-muted text-accent px-[5px] py-px font-mono text-[10px] font-semibold"
                title="Active overrides across all apps"
                >{totalOverrideCount}</span
            >
        {/if}
        <span class="flex-1"></span>
        {#if appOverrideCount > 0}
            <button
                class="text-destructive text-[11.5px] hover:underline"
                onclick={() => clearAppOverridesForApp(selectedApp)}
                title="Reset all overrides for {appLabel(selectedApp)}"
            >
                Reset {appLabel(selectedApp)}
            </button>
        {/if}
    </div>

    <div class="flex flex-col gap-3 px-3.5 pb-3.5 pt-3">
        {#if apps.length}
            <p class="text-fg-secondary text-[12px]">
                Choose an app. Click a color or drag a palette color onto it to
                change only this app.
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
                    onclick={() => {
                        if (app !== selectedApp && getColorPickerOverrideApp())
                            closeColorPicker();
                        selectedApp = app;
                    }}
                    aria-pressed={active}
                >
                    {appLabel(app)}
                    {#if count > 0}
                        <span
                            class="text-accent font-mono text-[9.5px] font-semibold"
                            >{count}</span
                        >
                    {/if}
                </button>
            {/each}
        </div>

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
                        aria-label="{appLabel(selectedApp)} {role.replace(
                            /_/g,
                            ' '
                        )} {display}{isOverridden ? ', custom' : ''}"
                        style:box-shadow={isOverridden || dragOverRole === role
                            ? 'inset 0 0 0 2px var(--color-accent)'
                            : 'inset 0 0 0 1px rgba(128,128,128,0.2)'}
                        onclick={() =>
                            openOverrideColorPicker(selectedApp, role)}
                        oncontextmenu={e => openMenu(e, role)}
                        onmouseenter={() => onButtonMouseEnter(role)}
                        onmouseleave={() => (dragOverRole = '')}
                        onmouseup={e => onButtonMouseUp(e, role)}
                        title="{role}{isOverridden
                            ? ` · override ${appOverrides[role]}`
                            : ` · computed ${display}`}\nClick edit · Right-click for menu · Drag palette color to override"
                    >
                        <span
                            class="block w-full select-none truncate text-left text-[10.5px] leading-none"
                            >{getRoleLabel(role)}</span
                        >
                    </button>
                {/each}
            </div>
        {:else if selectedApp}
            <p class="text-fg-dimmed text-[11.5px]">
                No color variables in this template.
            </p>
        {:else if loaded}
            <p class="text-fg-secondary text-[12px]">
                No app templates are available.
            </p>
        {:else}
            <p class="text-fg-dimmed text-[11.5px]">Loading templates…</p>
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
