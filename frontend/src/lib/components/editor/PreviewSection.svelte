<script lang="ts">
    import DesktopSample from './previews/DesktopSample.svelte';
    import TerminalSample from './previews/TerminalSample.svelte';
    import NeovimSample from './previews/NeovimSample.svelte';
    import {getPreviewTab, setPreviewTab, showToast, type PreviewTab} from '$lib/stores/ui.svelte';
    import {
        errorText,
        getActiveWallpaper,
        getWallpapers,
        setActiveWallpaper,
    } from '$lib/stores/editor.svelte';
    import {PickWallpaperDialog} from '../../../../wailsjs/go/main/App';

    import Icon from '$lib/components/shared/Icon.svelte';
    import AppLogo from '$lib/components/shared/AppLogo.svelte';

    const TABS: {id: PreviewTab; label: string}[] = [
        {id: 'desktop', label: 'Desktop'},
        {id: 'terminal', label: 'Terminal'},
        {id: 'neovim', label: 'Neovim'},
    ];

    let active = $derived(getPreviewTab());
    let wallpapers = $derived(getWallpapers());
    let current = $derived(getActiveWallpaper());
    let index = $derived(Math.max(0, wallpapers.indexOf(current)));
    let fileName = $derived(current.split('/').pop() ?? '');

    function cycle(step: number) {
        if (!wallpapers.length) return;
        const next = (index + step + wallpapers.length) % wallpapers.length;
        setActiveWallpaper(wallpapers[next]);
    }

    async function pick() {
        try {
            const path = await PickWallpaperDialog();
            if (path) setActiveWallpaper(path);
        } catch (e) {
            showToast(errorText(e));
        }
    }

    function handleKeydown(e: KeyboardEvent) {
        const i = TABS.findIndex(t => t.id === active);
        if (e.key === 'ArrowRight') setPreviewTab(TABS[(i + 1) % TABS.length].id);
        else if (e.key === 'ArrowLeft')
            setPreviewTab(TABS[(i - 1 + TABS.length) % TABS.length].id);
        else return;
        e.preventDefault();
    }
</script>

<section class="flex flex-col gap-2" aria-label="Preview">
    <div class="flex items-center gap-2">
        <!-- svelte-ignore a11y_interactive_supports_focus -->
        <div class="border-border flex border" role="tablist" aria-label="Preview" onkeydown={handleKeydown}>
            {#each TABS as tab (tab.id)}
                {@const selected = active === tab.id}
                <button
                    type="button"
                    role="tab"
                    aria-selected={selected}
                    tabindex={selected ? 0 : -1}
                    class="flex h-6 items-center gap-1.5 px-2.5 text-[11.5px] font-medium transition-colors {selected
                        ? 'bg-bg-elevated text-fg-primary'
                        : 'text-fg-dimmed hover:text-fg-primary'}"
                    onclick={() => setPreviewTab(tab.id)}
                    >{#if tab.id === 'neovim'}<AppLogo app="neovim" size="h-3 w-3" muted={!selected} />{:else}<Icon
                            name={tab.id === 'desktop' ? 'monitor' : 'terminal'}
                            size="h-3 w-3"
                        />{/if}{tab.label}</button
                >
            {/each}
        </div>
        <span class="flex-1"></span>
        {#if wallpapers.length > 0}
            <div class="flex min-w-0 items-center" data-part="wallpaper-switcher">
                <button
                    type="button"
                    class="text-fg-dimmed hover:text-fg-primary flex h-6 w-6 items-center justify-center disabled:opacity-30"
                    onclick={() => cycle(-1)}
                    disabled={wallpapers.length < 2}
                    aria-label="Previous wallpaper">◀</button
                >
                <span
                    class="text-fg-secondary max-w-[180px] truncate font-mono text-[10.5px]"
                    title={current}>{fileName || '—'}</span
                >
                <button
                    type="button"
                    class="text-fg-dimmed hover:text-fg-primary flex h-6 w-6 items-center justify-center disabled:opacity-30"
                    onclick={() => cycle(1)}
                    disabled={wallpapers.length < 2}
                    aria-label="Next wallpaper">▶</button
                >
            </div>
        {/if}
        <button
            type="button"
            class="border-border text-fg-dimmed hover:text-fg-primary hover:bg-bg-hover flex h-6 w-6 items-center justify-center border"
            onclick={pick}
            title="Pick wallpaper"
            aria-label="Pick wallpaper"
        >
            <Icon name="image" />
        </button>
    </div>

    <div role="tabpanel">
        {#if active === 'desktop'}
            <DesktopSample />
        {:else if active === 'terminal'}
            <TerminalSample />
        {:else}
            <NeovimSample />
        {/if}
    </div>
</section>
