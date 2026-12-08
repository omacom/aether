<script lang="ts">
    import Icon from '$lib/components/shared/Icon.svelte';
    import {fixContrast, getAudit, getBusy, getColors} from '$lib/stores/editor.svelte';
    import {getAuditOpen, setAuditOpen, setSelectedKey} from '$lib/stores/ui.svelte';
    import {keyLabel} from '$lib/constants/palette-keys';

    let audit = $derived(getAudit());
    let colors = $derived(getColors());
    let open = $derived(getAuditOpen());
    let failing = $derived(audit.failingContrast.length);
    let pairs = $derived(audit.closePairs.length);
    let blue = $derived(audit.bluishKeys.length);

    const GRADE_CLASS: Record<string, string> = {
        AAA: 'text-success',
        AA: 'text-success',
        'AA-L': 'text-warning',
        fail: 'text-destructive',
    };
</script>

{#snippet keyChip(key: string, extra = '')}
    <button
        type="button"
        class="hover:bg-bg-hover text-fg-secondary hover:text-fg-primary flex min-w-0 items-center gap-1.5 px-1 py-0.5 text-left text-[11px]"
        onclick={() => setSelectedKey(key)}
        data-audit-key={key}
    >
        <span class="h-2.5 w-2.5 shrink-0 shadow-[inset_0_0_0_1px_rgba(128,128,128,0.35)]" style:background-color={colors[key]}></span>
        <span class="truncate">{keyLabel(key)}</span>
        {#if extra}<span class="text-fg-dimmed ml-auto font-mono text-[10px] tabular-nums">{extra}</span>{/if}
    </button>
{/snippet}

<div class="border-border flex flex-col border" data-part="audit">
    <div class="flex items-center gap-1 p-1">
        <button
            type="button"
            class="hover:bg-bg-hover flex min-w-0 flex-1 items-center gap-1.5 px-1.5 py-1 text-[11px]"
            onclick={() => setAuditOpen(!open)}
            aria-expanded={open}
            title="Audit details"
        >
            <span class="font-mono tabular-nums">FG {audit.foregroundContrast.toFixed(1)}:1</span>
            <span class="font-semibold {GRADE_CLASS[audit.foregroundGrade] ?? 'text-fg-dimmed'}">{audit.foregroundGrade}</span>
            {#if failing === 0}
                <span class="text-success ml-auto" data-part="contrast-status">Pass</span>
            {:else}
                <span class="text-destructive ml-auto" data-part="contrast-status">{failing} low</span>
            {/if}
        </button>
        <button
            type="button"
            class="border-border flex h-6 shrink-0 items-center gap-1 border px-2 text-[11px] font-medium transition-colors disabled:opacity-35 {failing
                ? 'text-fg-primary hover:bg-bg-hover'
                : 'text-fg-dimmed'}"
            disabled={!failing || getBusy()}
            onclick={() => fixContrast()}
            title="Raise contrast on failing keys"><Icon name="contrast" size="h-3 w-3" />Fix</button
        >
    </div>
    <div class="border-border flex items-center gap-1 border-t px-1.5 py-1 font-mono text-[10.5px] tabular-nums">
        <button type="button" class="bg-bg-elevated text-fg-secondary px-1.5" onclick={() => setAuditOpen(!open)} title="Foreground luminance">FG L {audit.foregroundLuminance.toFixed(0)}%</button>
        <button
            type="button"
            class="px-1.5 {pairs ? 'bg-warning text-warning-fg' : 'bg-bg-elevated text-fg-dimmed'}"
            onclick={() => setAuditOpen(!open)}
            title="Close pairs (ΔE < 10)">ΔE {pairs}</button
        >
        <button
            type="button"
            class="px-1.5 {blue ? 'bg-accent-muted text-fg-primary' : 'bg-bg-elevated text-fg-dimmed'}"
            onclick={() => setAuditOpen(!open)}
            title="Bluish keys">Blue {blue}</button
        >
        <span class="flex-1"></span>
        <span class="text-fg-dimmed" aria-hidden="true">{open ? '▴' : '▾'}</span>
    </div>

    {#if open}
        <div class="border-border flex max-h-56 flex-col gap-2 overflow-y-auto border-t p-1.5" data-part="audit-drawer">
            {#if failing}
                <div class="flex flex-col">
                    {#each audit.failingContrast as c (c.key)}
                        {@render keyChip(c.key, `${c.ratio.toFixed(1)}/${c.threshold}`)}
                    {/each}
                </div>
            {/if}
            {#if pairs}
                <div class="flex flex-col">
                    {#each audit.closePairs as p (p.keyA + p.keyB)}
                        <div class="flex items-center gap-1">
                            <div class="min-w-0 flex-1">{@render keyChip(p.keyA)}</div>
                            <div class="min-w-0 flex-1">{@render keyChip(p.keyB)}</div>
                            <span class="text-warning shrink-0 font-mono text-[10px] tabular-nums">{p.deltaE.toFixed(1)}</span>
                        </div>
                    {/each}
                </div>
            {/if}
            {#if blue}
                <div class="grid grid-cols-2">
                    {#each audit.bluishKeys as key (key)}
                        {@render keyChip(key)}
                    {/each}
                </div>
            {/if}
            <div class="flex items-stretch gap-px" data-part="surface-steps">
                {#each audit.surfaceSteps as s (s.from)}
                    <button
                        type="button"
                        class="bg-bg-elevated hover:bg-bg-hover flex flex-1 flex-col items-center py-1 font-mono text-[10px] tabular-nums"
                        onclick={() => setSelectedKey(s.to)}
                        title="{s.from} → {s.to}"
                    >
                        <span class="flex">
                            <span class="h-2 w-3" style:background-color={colors[s.from]}></span>
                            <span class="h-2 w-3" style:background-color={colors[s.to]}></span>
                        </span>
                        <span class={Math.abs(s.deltaL) < 0.012 ? 'text-warning' : 'text-fg-secondary'}>ΔL {s.deltaL > 0 ? '+' : ''}{s.deltaL.toFixed(3)}</span>
                    </button>
                {/each}
            </div>
        </div>
    {/if}
</div>
