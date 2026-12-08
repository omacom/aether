<script lang="ts">
    import {getAudit, getColorsPath, getIsWritable} from '$lib/stores/editor.svelte';
    import {getMcpPulse} from '$lib/stores/ui.svelte';

    const PULSE_MS = 1500;

    let audit = $derived(getAudit());
    let path = $derived(getColorsPath());
    let issues = $derived(
        [
            audit.failingContrast.length && `${audit.failingContrast.length} low`,
            audit.closePairs.length && `${audit.closePairs.length} ΔE`,
            audit.bluishKeys.length && `${audit.bluishKeys.length} blue`,
        ].filter(Boolean)
    );

    let now = $state(Date.now());
    let pulse = $derived(getMcpPulse());
    let lit = $derived(pulse > 0 && now - pulse < PULSE_MS);

    $effect(() => {
        if (!pulse) return;
        now = Date.now();
        const t = setTimeout(() => (now = Date.now()), PULSE_MS);
        return () => clearTimeout(t);
    });
</script>

<footer class="bg-bg-secondary border-border text-fg-dimmed flex h-6 shrink-0 items-center gap-3 border-t px-3 text-[11px]">
    <span class="flex min-w-0 items-center gap-1.5" title={path}>
        {#if path && !getIsWritable()}<span class="text-[9.5px] uppercase tracking-wider">ro</span>{/if}
        <span class="truncate font-mono text-[10.5px] [direction:rtl]">{path || '—'}</span>
    </span>
    <span class="flex-1"></span>
    <span class="flex shrink-0 items-center gap-1.5" data-part="audit-status">
        <span class="h-1.5 w-1.5 {audit.pass ? 'bg-success' : audit.failingContrast.length ? 'bg-destructive' : 'bg-warning'}"></span>
        <span class="text-fg-secondary">{issues.length ? issues.join(' · ') : 'Pass'}</span>
    </span>
    <span
        class="border px-1 font-mono text-[9.5px] font-semibold tracking-wider transition-colors {lit
            ? 'border-accent text-accent'
            : 'border-border text-fg-dimmed'}"
        title="MCP sync">MCP</span
    >
</footer>
