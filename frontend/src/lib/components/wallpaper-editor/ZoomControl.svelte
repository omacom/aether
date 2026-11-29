<script lang="ts">
    // Zoom group of the Edit image canvas: `−`, `Fit · N%` and `+`. The
    // parent decides the steps. The label reads `N%` above the fit size.
    let {
        percent,
        atFit,
        canZoomIn,
        onzoomin,
        onzoomout,
        onfit,
    }: {
        percent: number;
        atFit: boolean;
        canZoomIn: boolean;
        onzoomin: () => void;
        onzoomout: () => void;
        onfit: () => void;
    } = $props();

    const button =
        'text-overlay-fg flex h-[26px] w-[26px] items-center justify-center text-[14px] transition-colors hover:bg-white/15 disabled:cursor-default disabled:opacity-40 disabled:hover:bg-transparent';
</script>

<div
    class="bg-overlay text-overlay-fg flex items-center border border-white/10"
    role="group"
    aria-label="Zoom"
>
    <button
        type="button"
        class={button}
        onclick={onzoomout}
        disabled={atFit}
        aria-label="Zoom out"
        title="Zoom out">&minus;</button
    >
    <button
        type="button"
        class="text-overlay-fg h-[26px] min-w-[68px] px-2 font-mono text-[11px] tabular-nums transition-colors hover:bg-white/15"
        onclick={onfit}
        title="Fit to the window"
        >{atFit ? `Fit · ${percent}%` : `${percent}%`}</button
    >
    <button
        type="button"
        class={button}
        onclick={onzoomin}
        disabled={!canZoomIn}
        aria-label="Zoom in"
        title="Zoom in">+</button
    >
</div>
