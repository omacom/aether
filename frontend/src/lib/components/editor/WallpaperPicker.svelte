<script lang="ts">
    import {changeWallpaper} from '$lib/actions/themeActions';
    import {setScreen} from '$lib/stores/ui.svelte';
</script>

<div
    class="bg-bg-surface border-border-focus flex flex-wrap items-center gap-2 border border-dashed px-4 py-3"
>
    <div class="min-w-[168px] flex-1">
        <h2 class="text-fg-primary text-[13px] font-semibold">
            Add a wallpaper
        </h2>
        <p class="text-fg-secondary mt-0.5 text-[11.5px]">
            Drop an image or keep this palette without a wallpaper.
        </p>
    </div>
    <button
        class="border-border-focus text-fg-primary hover:bg-bg-hover h-8 border px-3 text-[12px] font-medium transition-colors"
        onclick={changeWallpaper}>Choose image…</button
    >
    <button
        class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 border px-3.5 text-[12px] font-medium transition-colors"
        onclick={() => setScreen('wallpapers')}>Browse Wallpapers</button
    >
</div>
