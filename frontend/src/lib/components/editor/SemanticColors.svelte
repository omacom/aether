<script lang="ts">
    import {
        getAudit,
        getColors,
        getLockedKeys,
        toggleLocked,
    } from '$lib/stores/editor.svelte';
    import {
        getActiveGroup,
        getSelectedKey,
        setActiveGroup,
        setSelectedKey,
    } from '$lib/stores/ui.svelte';
    import {GROUP_LABELS, keyLabel} from '$lib/constants/palette-keys';
    import {
        SURFACE_KEYS,
        TEXT_KEYS,
        UI_KEYS,
        contrastRatio,
        type GroupName,
    } from '$lib/utils/oklab-shift';
    import {contrastInk, copyColor} from '$lib/utils/color';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import LockIcon from '$lib/components/shared/LockIcon.svelte';

    const ANSI_ROWS: (string | null)[][] = [
        ['red', 'orange', 'yellow', 'green', 'cyan', 'blue', 'magenta', 'brown'],
        ['bright_red', null, 'bright_yellow', 'bright_green', 'bright_cyan', 'bright_blue', 'bright_magenta', null],
    ];

    let colors = $derived(getColors());
    let locked = $derived(getLockedKeys());
    let selected = $derived(getSelectedKey());
    let group = $derived(getActiveGroup());
    let failing = $derived(new Set(getAudit().failingContrast.map(c => c.key)));
    let bg = $derived(colors.background ?? '#000000');

    let menu = $state<{key: string; x: number; y: number} | null>(null);

    function handleClick(e: MouseEvent, key: string) {
        if (e.ctrlKey || e.metaKey) {
            if (colors[key]) copyColor(colors[key]);
            return;
        }
        setSelectedKey(key);
    }

    function openMenu(e: MouseEvent, key: string) {
        e.preventDefault();
        menu = {key, x: e.clientX, y: e.clientY};
    }

    let menuItems = $derived(
        menu
            ? [
                  {kind: 'item' as const, label: 'Edit', onSelect: () => setSelectedKey(menu!.key)},
                  {kind: 'item' as const, label: 'Copy hex', kbd: 'Ctrl+Click', onSelect: () => copyColor(colors[menu!.key])},
                  {kind: 'divider' as const},
                  {
                      kind: 'item' as const,
                      label: locked[menu.key] ? 'Unlock' : 'Lock',
                      onSelect: () => toggleLocked(menu!.key),
                  },
              ]
            : []
    );
</script>

{#snippet marks(key: string)}
    {#if locked[key]}
        <span
            class="bg-bg-primary text-fg-primary absolute right-0 top-0 flex h-3.5 w-3.5 items-center justify-center"
            data-part="lock"
            aria-label="Locked"><LockIcon locked size="h-2.5 w-2.5" strokeWidth={2.5} /></span
        >
    {/if}
    {#if failing.has(key)}
        <span
            class="bg-warning absolute bottom-1 right-1 h-1.5 w-1.5 shadow-[0_0_0_1px_var(--color-bg-primary)]"
            data-part="low-contrast"
            title="Low contrast"
        ></span>
    {/if}
{/snippet}

{#snippet header(g: GroupName)}
    <button
        type="button"
        class="text-[10px] font-semibold uppercase tracking-[0.14em] transition-colors {group === g
            ? 'text-accent'
            : 'text-fg-dimmed hover:text-fg-primary'}"
        onclick={() => setActiveGroup(g)}
        data-group-label={g}>{GROUP_LABELS[g]}</button
    >
{/snippet}

{#snippet tileButton(key: string, cls: string, inner: import('svelte').Snippet)}
    <button
        type="button"
        class="relative min-w-0 text-left {cls} {selected === key
            ? 'outline-accent z-[1] outline-2 outline-offset-1'
            : 'outline-border outline outline-1 -outline-offset-1 hover:outline-border-focus'}"
        data-key={key}
        aria-pressed={selected === key}
        title="{key} {colors[key] ?? ''}"
        onclick={e => handleClick(e, key)}
        oncontextmenu={e => openMenu(e, key)}
    >
        {@render inner()}
        {@render marks(key)}
    </button>
{/snippet}

<section class="flex flex-col gap-4" aria-label="Palette">
    <div class="flex flex-col gap-1.5">
        {@render header('surfaces')}
        <div class="grid grid-cols-4 gap-0">
            {#each SURFACE_KEYS as key (key)}
                {#snippet inner()}
                    <span class="flex h-14 flex-col justify-end p-1.5" style:background-color={colors[key]} style:color={contrastInk(colors[key] ?? '#000')}>
                        <span class="text-[10.5px] font-medium leading-tight">{keyLabel(key)}</span>
                        <span class="font-mono text-[9.5px] opacity-70">{colors[key]}</span>
                    </span>
                {/snippet}
                {@render tileButton(key, '', inner)}
            {/each}
        </div>
    </div>

    <div class="flex flex-col gap-1.5">
        {@render header('text')}
        <div class="grid grid-cols-5 gap-1">
            {#each TEXT_KEYS as key (key)}
                {@const ratio = colors[key] ? contrastRatio(colors[key], bg) : 0}
                {#snippet inner()}
                    <span class="flex h-14 flex-col justify-between p-1.5" style:background-color={bg}>
                        <span class="text-[18px] font-semibold leading-none" style:color={colors[key]}>Aa</span>
                        <span class="flex items-center justify-between gap-1">
                            <span class="truncate text-[10px]" style:color={colors[key]}>{keyLabel(key)}</span>
                            <span
                                class="shrink-0 px-1 font-mono text-[9.5px] tabular-nums {failing.has(key)
                                    ? 'bg-warning text-warning-fg'
                                    : 'bg-bg-elevated text-fg-secondary'}"
                                data-part="ratio">{ratio.toFixed(1)}</span
                            >
                        </span>
                    </span>
                {/snippet}
                {@render tileButton(key, '', inner)}
            {/each}
        </div>
    </div>

    <div class="flex flex-col gap-1.5">
        {@render header('ui')}
        <div class="grid grid-cols-4 gap-1">
            {#each UI_KEYS as key (key)}
                {#snippet inner()}
                    <span class="flex h-11 items-stretch">
                        <span class="w-1/2" style:background-color={colors[key]}></span>
                        <span class="flex w-1/2 flex-col justify-center px-1.5" style:background-color={bg}>
                            <span class="truncate text-[10.5px]" style:color={colors.foreground}>{keyLabel(key)}</span>
                            <span class="font-mono text-[9.5px]" style:color={colors.muted}>{colors[key] ?? '—'}</span>
                        </span>
                    </span>
                {/snippet}
                {@render tileButton(key, '', inner)}
            {/each}
        </div>
    </div>

    <div class="flex flex-col gap-1.5">
        {@render header('ansi')}
        <div class="grid grid-cols-8 gap-1">
            {#each ANSI_ROWS as row, r (r)}
                {#each row as key, c (c)}
                    {#if key}
                        {#snippet inner()}
                            <span class="block h-9" style:background-color={colors[key]}></span>
                        {/snippet}
                        {@render tileButton(key, '', inner)}
                    {:else}
                        <span class="h-9" aria-hidden="true"></span>
                    {/if}
                {/each}
            {/each}
        </div>
    </div>
</section>

<ContextMenu open={menu !== null} x={menu?.x ?? 0} y={menu?.y ?? 0} items={menuItems} onclose={() => (menu = null)} />
