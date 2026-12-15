<script lang="ts">
    import {
        setLockedColor,
        toggleColorSelection,
        getWallpaperPath,
    } from '$lib/stores/theme.svelte';
    import {copyColor, contrastRatio, contrastLevel} from '$lib/utils/color';
    import {setEyedropperActive, setColorDrag} from '$lib/stores/ui.svelte';
    import {onActivate} from '$lib/utils/keyboard';
    import LockIcon from '$lib/components/shared/LockIcon.svelte';
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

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
        onkeydown,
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
        onkeydown?: (event: KeyboardEvent) => void;
    } = $props();

    let menu = $state({open: false, x: 0, y: 0});

    function handleContextMenu(e: MouseEvent) {
        e.preventDefault();
        menu = {open: true, x: e.clientX, y: e.clientY};
    }

    let menuItems = $derived([
        {
            kind: 'item' as const,
            label: t('Edit color…'),
            onSelect: onclick,
            kbd: 'Click',
        },
        {
            kind: 'item' as const,
            label: t('Copy hex'),
            onSelect: () => copyColor(color),
            kbd: 'Ctrl+Click',
        },
        {kind: 'divider' as const},
        {
            kind: 'item' as const,
            label: locked ? t('Unlock') : t('Lock'),
            onSelect: () => setLockedColor(index, !locked),
        },
        {
            kind: 'item' as const,
            label: selected ? t('Deselect') : t('Add to selection'),
            onSelect: () => toggleColorSelection(index),
            kbd: 'Shift+Click',
        },
        {kind: 'divider' as const},
        {
            kind: 'item' as const,
            label: t('Pick from wallpaper'),
            disabled: locked || !getWallpaperPath(),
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
    let showBadge = $derived(!!contrastAgainst && index !== 0);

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
    let lowContrast = $derived(showBadge && level === 'fail');
    let ariaLabel = $derived.by(() => {
        const params = {name, hex: color.toUpperCase()};
        if (locked && lowContrast)
            return t('{name} {hex}, locked, low contrast', params);
        if (locked) return t('{name} {hex}, locked', params);
        if (lowContrast) return t('{name} {hex}, low contrast', params);
        return `${params.name} ${params.hex}`;
    });
    let title = $derived(
        [
            `${label}${role ? ` · ${role}` : ''}`,
            color,
            !showBadge
                ? ''
                : level === 'fail'
                  ? t('Contrast vs BG: {ratio}:1 (fail)', {
                        ratio: ratio.toFixed(2),
                    })
                  : t('Contrast vs BG: {ratio}:1 ({level})', {
                        ratio: ratio.toFixed(2),
                        level,
                    }),
            t(
                'Click edit · Ctrl+click copy · Shift+click select · Right-click for menu'
            ),
            t('Drag to copy into a template override'),
            t('{arrows} navigate · {enter} open · {lock} lock · {copy} copy', {
                arrows: '← → ↑ ↓',
                enter: 'Enter',
                lock: 'L',
                copy: 'C',
            }),
        ]
            .filter(Boolean)
            .join('\n')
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

<div
    class="@[720px]:h-[58px] group relative h-[52px] w-full cursor-pointer transition-transform duration-[120ms] hover:z-[2] hover:-translate-y-px focus:outline-none focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-offset-[-4px] focus-visible:outline-current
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
    {onkeydown}
    onmousedown={onMouseDown}
    oncontextmenu={handleContextMenu}
    {title}
>
    {#if lowContrast}
        <svg
            class="pointer-events-none absolute right-1 top-1 h-3.5 w-3.5"
            viewBox="0 0 16 16"
            stroke="currentColor"
            stroke-width="1.5"
            fill="none"
            aria-hidden="true"><path d="M8 2 15 14H1z M8 6v4 M8 11.5V13" /></svg
        >
    {/if}

    <span
        class="absolute left-1 top-1 z-10 flex h-5 w-5 cursor-pointer items-center justify-center
      {locked
            ? 'opacity-90 hover:opacity-100'
            : 'opacity-0 transition-opacity hover:!opacity-100 group-hover:opacity-70'}"
        onclick={toggleLock}
        onkeydown={onActivate(toggleLockBare)}
        role="button"
        tabindex="-1"
        title={locked ? t('Unlock color') : t('Lock color')}
        aria-label={locked ? t('Unlock color') : t('Lock color')}
    >
        <LockIcon {locked} size="h-2.5 w-2.5" strokeWidth={2.2} />
    </span>

    {#if role}
        <span
            class="@[452px]:block @[488px]:hidden pointer-events-none absolute bottom-1.5 left-1.5 hidden select-none font-mono text-[10.5px] font-medium leading-none"
        >
            {role}
        </span>
        <span
            class="@[452px]:hidden @[488px]:block @[560px]:text-[11px] pointer-events-none absolute bottom-1.5 left-1.5 select-none font-mono text-[10.5px] font-medium leading-none"
            >{color.toUpperCase()}</span
        >
    {/if}
</div>

<ContextMenu
    open={menu.open}
    x={menu.x}
    y={menu.y}
    items={menuItems}
    onclose={() => (menu = {...menu, open: false})}
/>
