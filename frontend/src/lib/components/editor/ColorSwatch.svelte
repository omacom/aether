<script lang="ts">
    import {
        setLockedColor,
        toggleColorSelection,
    } from '$lib/stores/theme.svelte';
    import {copyColor, contrastRatio, contrastLevel} from '$lib/utils/color';
    import {setEyedropperActive, setColorDrag} from '$lib/stores/ui.svelte';
    import {onActivate} from '$lib/utils/keyboard';
    import LockIcon from '$lib/components/shared/LockIcon.svelte';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';

    let {
        color,
        index,
        label,
        name,
        role = '',
        contrastAgainst = '',
        locked,
        selected,
        active = false,
        focused = false,
        onclick,
    }: {
        color: string;
        index: number;
        // Long name for the title.
        label: string;
        // Short name for the `aria-label`, for example `Blue`.
        name: string;
        // Short code on the swatch, for example `BL`.
        role?: string;
        contrastAgainst?: string;
        locked: boolean;
        selected: boolean;
        // The inspector edits this swatch.
        active?: boolean;
        focused?: boolean;
        onclick: () => void;
    } = $props();

    let menu = $state({open: false, x: 0, y: 0});

    function handleContextMenu(e: MouseEvent) {
        e.preventDefault();
        menu = {open: true, x: e.clientX, y: e.clientY};
    }

    let menuItems = $derived([
        {
            kind: 'item' as const,
            label: 'Edit color…',
            onSelect: onclick,
            kbd: 'Click',
        },
        {
            kind: 'item' as const,
            label: 'Copy hex',
            onSelect: () => copyColor(color),
            kbd: 'Ctrl+Click',
        },
        {kind: 'divider' as const},
        {
            kind: 'item' as const,
            label: locked ? 'Unlock' : 'Lock',
            onSelect: () => setLockedColor(index, !locked),
        },
        {
            kind: 'item' as const,
            label: selected ? 'Deselect' : 'Add to selection',
            onSelect: () => toggleColorSelection(index),
            kbd: 'Shift+Click',
        },
        {kind: 'divider' as const},
        {
            kind: 'item' as const,
            label: 'Pick from wallpaper',
            disabled: locked,
            onSelect: () => {
                onclick();
                setEyedropperActive(true);
            },
        },
    ]);

    let ratio = $derived(
        contrastAgainst ? contrastRatio(color, contrastAgainst) : 0
    );
    let level = $derived(contrastAgainst ? contrastLevel(ratio) : 'fail');
    // Skip the badge for the background slot itself (BG vs BG = 1:1, useless).
    let showBadge = $derived(
        !!contrastAgainst &&
            color.toLowerCase() !== contrastAgainst.toLowerCase()
    );

    function toggleLock(event: MouseEvent) {
        event.stopPropagation();
        toggleLockBare();
    }

    function toggleLockBare() {
        setLockedColor(index, !locked);
    }

    function handleClick(event: MouseEvent) {
        if (didDrag) {
            didDrag = false;
            return;
        }
        if (event.ctrlKey || event.metaKey) {
            event.preventDefault();
            copyColor(color);
            return;
        }
        if (event.shiftKey) {
            event.preventDefault();
            toggleColorSelection(index);
            return;
        }
        onclick();
    }

    // Ink for the code, the lock and the marker: the one with the higher
    // contrast against the color.
    let ink = $derived(
        contrastRatio(color, '#0a0a10') >= contrastRatio(color, '#ffffff')
            ? '#0a0a10'
            : '#ffffff'
    );
    let ring = $derived(
        active
            ? '0 0 0 2px var(--color-bg-primary), 0 0 0 4px var(--color-fg-primary)'
            : selected
              ? 'inset 0 0 0 2px var(--color-accent)'
              : 'inset 0 0 0 1px rgba(128,128,128,0.18)'
    );
    // The `main` contrast badge flags a failing ratio with a red `!`. The
    // marker shows in the same case.
    let lowContrast = $derived(showBadge && level === 'fail');
    let ariaLabel = $derived(
        `${name} ${color.toUpperCase()}${locked ? ', locked' : ''}${
            lowContrast ? ', low contrast' : ''
        }`
    );

    let isDragging = $state(false);
    let didDrag = $state(false);
    let pendingDrag: {startX: number; startY: number; color: string} | null =
        null;

    function onMouseDown(e: MouseEvent) {
        if (e.button !== 0) return;
        clearDrag();
        didDrag = false;
        if (e.ctrlKey || e.metaKey || e.shiftKey) return;
        if (
            (e.target as Element).closest('[role="button"]') !== e.currentTarget
        )
            return;
        pendingDrag = {startX: e.clientX, startY: e.clientY, color};
        window.addEventListener('mousemove', onDragMove);
        window.addEventListener('mouseup', onDragUp);
        window.addEventListener('blur', clearDrag);
        window.addEventListener('keydown', onDragKeydown);
    }

    function onDragMove(e: MouseEvent) {
        if (!(e.buttons & 1)) {
            clearDrag();
            return;
        }
        if (!pendingDrag) return;
        if (isDragging) {
            e.preventDefault();
            setColorDrag({
                color: pendingDrag.color,
                x: e.clientX,
                y: e.clientY,
            });
            return;
        }
        const dx = e.clientX - pendingDrag.startX;
        const dy = e.clientY - pendingDrag.startY;
        if (Math.hypot(dx, dy) >= 4) {
            didDrag = true;
            isDragging = true;
            e.preventDefault();
            setColorDrag({
                color: pendingDrag.color,
                x: e.clientX,
                y: e.clientY,
            });
        }
    }

    function onDragKeydown(e: KeyboardEvent) {
        if (e.key === 'Escape') {
            e.preventDefault();
            clearDrag();
        }
    }

    function onDragUp(e: MouseEvent) {
        if (e.button === 0) clearDrag();
    }

    function clearDrag() {
        window.removeEventListener('mousemove', onDragMove);
        window.removeEventListener('mouseup', onDragUp);
        window.removeEventListener('blur', clearDrag);
        window.removeEventListener('keydown', onDragKeydown);
        if (pendingDrag || isDragging) setColorDrag(null);
        pendingDrag = null;
        isDragging = false;
    }

    $effect(() => {
        const _ = color;
        return clearDrag;
    });
</script>

<!-- Keyboard handling lives on the parent ColorPaletteGrid (roving tabindex). -->
<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div
    class="focus-visible:outline-accent group relative h-[62px] w-full transition-transform duration-[120ms] focus:outline-none focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-offset-2
    {locked
        ? 'cursor-default'
        : 'cursor-pointer hover:z-[2] hover:-translate-y-0.5'}
    {active ? 'z-[1]' : ''}
    {isDragging ? 'opacity-60' : ''}"
    style:background-color={color}
    style:box-shadow={ring}
    style:color={ink}
    role="button"
    tabindex={focused ? 0 : -1}
    aria-label={ariaLabel}
    aria-pressed={active || selected}
    data-swatch-idx={index}
    onclick={handleClick}
    onmousedown={onMouseDown}
    oncontextmenu={handleContextMenu}
    title={`${label}${role ? ` · ${role}` : ''}\n${color}${
        showBadge ? `\nContrast vs BG: ${ratio.toFixed(2)}:1 (${level})` : ''
    }\nClick edit · Ctrl+click copy · Shift+click select · Right-click for menu\nDrag to copy into a template override\n← → ↑ ↓ navigate · Enter open · L lock · C copy`}
>
    {#if lowContrast}
        <span
            class="pointer-events-none absolute right-1.5 top-1.5 h-2 w-2"
            style:background-color={ink}
            title="Low contrast on background"
            aria-hidden="true"
        ></span>
    {/if}

    <span
        class="absolute left-1 top-1 z-10 flex h-5 w-5 cursor-pointer items-center justify-center
      {locked
            ? 'opacity-90 hover:opacity-100'
            : 'opacity-0 transition-opacity hover:!opacity-100 group-hover:opacity-40'}"
        onclick={toggleLock}
        onkeydown={onActivate(toggleLockBare)}
        role="button"
        tabindex="0"
        title={locked ? 'Unlock color' : 'Lock color'}
        aria-label={locked ? 'Unlock color' : 'Lock color'}
    >
        <LockIcon {locked} size="h-2.5 w-2.5" strokeWidth={2.2} />
    </span>

    {#if role}
        <span
            class="pointer-events-none absolute bottom-1.5 left-[7px] select-none font-mono text-[10.5px] font-medium leading-none"
        >
            {role}
        </span>
    {/if}
</div>

<ContextMenu
    open={menu.open}
    x={menu.x}
    y={menu.y}
    items={menuItems}
    onclose={() => (menu = {...menu, open: false})}
/>
