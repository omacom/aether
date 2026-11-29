<script lang="ts">
    import {
        getWallpaperSource,
        setWallpaperSource,
        type WallpaperSource,
    } from '$lib/stores/ui.svelte';

    // The sources of the Wallpapers screen. `All` joins them in a later milestone.
    const SOURCES: {id: WallpaperSource; label: string}[] = [
        {id: 'wallhaven', label: 'Wallhaven'},
        {id: 'github', label: 'GitHub'},
        {id: 'local', label: 'Local'},
        {id: 'favorites', label: 'Favorites'},
    ];

    let source = $derived(getWallpaperSource());
</script>

<div
    class="border-border flex shrink-0 gap-[2px] border p-[2px]"
    role="group"
    aria-label="Source"
>
    {#each SOURCES as opt}
        <button
            type="button"
            class="flex h-[28px] items-center justify-center px-3 text-[12px] font-medium transition-colors duration-100
                {source === opt.id
                ? 'bg-bg-elevated text-fg-primary'
                : 'text-fg-secondary hover:text-fg-primary'}"
            aria-pressed={source === opt.id}
            onclick={() => setWallpaperSource(opt.id)}>{opt.label}</button
        >
    {/each}
</div>
