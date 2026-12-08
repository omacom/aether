<script lang="ts">
    import {
        bake,
        checkpoint,
        endGesture,
        getShift,
        getShiftedGroups,
        isGroupShifted,
        resetAllShifts,
        resetGroup,
        updateShift,
    } from '$lib/stores/editor.svelte';
    import {getActiveGroup, setActiveGroup} from '$lib/stores/ui.svelte';
    import {GROUP_ORDER, type GroupShift} from '$lib/utils/oklab-shift';
    import {GROUP_LABELS} from '$lib/constants/palette-keys';
    import AdjustmentSlider from './AdjustmentSlider.svelte';
    import DriftPad from './DriftPad.svelte';
    import AuditStrip from './AuditStrip.svelte';
    import WallpaperColors from './WallpaperColors.svelte';
    import Icon, {type IconName} from '$lib/components/shared/Icon.svelte';

    const GROUP_ICONS: Record<string, IconName> = {all: 'layers', surfaces: 'surfaces', text: 'text', ui: 'pointer', ansi: 'terminal'};

    let group = $derived(getActiveGroup());
    let shift = $derived(getShift(group));
    let shifted = $derived(getShiftedGroups());
    let spreadEnabled = $derived(group === 'all' || group === 'surfaces');

    const signed = (v: number, digits = 0, unit = '') =>
        `${v > 0 ? '+' : ''}${v.toFixed(digits)}${unit}`;

    function slide(tag: string, patch: Partial<GroupShift>) {
        checkpoint(`slider:${group}:${tag}`);
        updateShift(group, patch);
    }
</script>

<aside class="bg-bg-secondary border-border flex w-[296px] shrink-0 flex-col gap-3.5 overflow-y-auto border-r p-4" aria-label="Shift studio">
    <div class="grid grid-cols-5 gap-[2px]" role="radiogroup" aria-label="Group">
        {#each GROUP_ORDER as g (g)}
            {@const active = group === g}
            <button
                type="button"
                role="radio"
                aria-checked={active}
                class="relative flex h-10 flex-col items-center justify-center gap-1 border text-[10.5px] font-medium transition-colors {active
                    ? 'border-accent bg-accent-muted text-fg-primary'
                    : 'border-border text-fg-dimmed hover:text-fg-primary'}"
                data-group={g}
                onclick={() => setActiveGroup(g)}
            >
                <Icon name={GROUP_ICONS[g]} />
                {GROUP_LABELS[g]}
                {#if isGroupShifted(g)}
                    <span class="bg-accent absolute right-[3px] top-[3px] h-1 w-1" data-part="shift-dot" aria-label="Shifted"></span>
                {/if}
            </button>
        {/each}
    </div>

    <DriftPad />

    <div class="flex flex-col gap-2.5">
        <AdjustmentSlider
            label="Lightness"
            value={shift.lightness}
            min={-0.3}
            max={0.3}
            step={0.005}
            defaultValue={0}
            format={v => signed(v, 3)}
            oninput={v => slide('l', {lightness: v})}
            oncommit={endGesture}
        />
        <AdjustmentSlider
            label="Chroma"
            value={Math.round(shift.chromaScale * 100)}
            min={-100}
            max={100}
            step={1}
            defaultValue={0}
            format={v => signed(v, 0, '%')}
            oninput={v => slide('c', {chromaScale: v / 100})}
            oncommit={endGesture}
        />
        <AdjustmentSlider
            label="Hue"
            value={Math.round(shift.hueShift)}
            min={-180}
            max={180}
            step={1}
            defaultValue={0}
            format={v => signed(v, 0, '°')}
            oninput={v => slide('h', {hueShift: v})}
            oncommit={endGesture}
        />
        <AdjustmentSlider
            label="Surface spread"
            value={Math.round((shift.surfaceSpread ?? 0) * 100)}
            min={-80}
            max={100}
            step={2}
            defaultValue={0}
            disabled={!spreadEnabled}
            format={v => signed(v, 0, '%')}
            oninput={v => slide('s', {surfaceSpread: v / 100})}
            oncommit={endGesture}
        />
    </div>

    <div class="flex gap-1">
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover flex h-7 flex-1 items-center justify-center gap-1.5 text-[11.5px] font-semibold transition-colors disabled:opacity-35 disabled:hover:bg-[var(--color-accent)]"
            disabled={shifted.length === 0}
            onclick={bake}
            title="Commit shifts into the base palette"><Icon name="bake" size="h-3 w-3" />Bake</button
        >
        <button
            type="button"
            class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 flex-1 items-center justify-center gap-1.5 border text-[11.5px] transition-colors disabled:opacity-35"
            disabled={!isGroupShifted(group)}
            onclick={() => resetGroup(group)}><Icon name="reset" size="h-3 w-3" />Reset</button
        >
        {#if shifted.length > 1}
            <button
                type="button"
                class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 flex-1 items-center justify-center gap-1.5 border text-[11.5px] transition-colors"
                onclick={resetAllShifts}><Icon name="reset" size="h-3 w-3" />Reset all</button
            >
        {/if}
    </div>

    <AuditStrip />

    <WallpaperColors />
</aside>
