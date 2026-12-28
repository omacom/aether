<script lang="ts">
    import type {Snippet} from 'svelte';

    // A bordered notice inside a dialog. The text carries the meaning, and the
    // icon only marks it.
    let {alert = false, children}: {alert?: boolean; children: Snippet} =
        $props();
</script>

<div
    class="text-fg-primary flex items-start gap-2.5 border p-3 text-[12px] leading-relaxed {alert
        ? 'border-destructive'
        : 'border-warning'}"
    role={alert ? 'alert' : undefined}
>
    <svg
        class="mt-[3px] h-3.5 w-3.5 shrink-0 {alert
            ? 'text-destructive'
            : 'text-warning'}"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
    >
        <path d="M12 3 2 21h20L12 3zM12 10v5M12 18h.01" />
    </svg>
    <div class="min-w-0 flex-1 [overflow-wrap:anywhere]">
        {@render children()}
    </div>
</div>
