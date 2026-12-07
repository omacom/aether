<script lang="ts">
    import {
        getScreen,
        setScreen,
        toggleKeymap,
        type Screen,
    } from '$lib/stores/ui.svelte';
    import ReleaseIndicator from '$lib/components/layout/ReleaseIndicator.svelte';
    import aetherLogo from '../../../assets/aether-logo.png';

    let screen = $derived(getScreen());
    const items: {id: Screen; label: string; icon: string}[] = [
        {
            id: 'editor',
            label: 'Editor',
            // Sliders
            icon: '<line x1="4" y1="21" x2="4" y2="14"/><line x1="4" y1="10" x2="4" y2="3"/><line x1="12" y1="21" x2="12" y2="12"/><line x1="12" y1="8" x2="12" y2="3"/><line x1="20" y1="21" x2="20" y2="16"/><line x1="20" y1="12" x2="20" y2="3"/><line x1="1" y1="14" x2="7" y2="14"/><line x1="9" y1="8" x2="15" y2="8"/><line x1="17" y1="16" x2="23" y2="16"/>',
        },
        {
            id: 'wallpapers',
            label: 'Wallpapers',
            // Image
            icon: '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-5-5L5 21"/>',
        },
        {
            id: 'library',
            label: 'Library',
            // Layers
            icon: '<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>',
        },
    ];
</script>

<nav
    aria-label="Main"
    class="bg-bg-secondary border-border order-last flex h-14 w-full shrink-0 flex-row items-center justify-around gap-1 border-t px-1 py-1 sm:order-first sm:h-auto sm:w-[68px] sm:flex-col sm:justify-start sm:border-r sm:border-t-0 sm:px-0 sm:pb-3.5 sm:pt-3.5"
    style="--wails-draggable:drag"
>
    <button
        type="button"
        class="mb-3.5 hidden h-[30px] w-[30px] items-center justify-center sm:flex"
        style="--wails-draggable:no-drag"
        onclick={() => setScreen('editor')}
        aria-label="Aether"
        title="Editor"
    >
        <img src={aetherLogo} alt="" class="h-[26px] w-[26px] object-contain" />
    </button>

    {#each items as item}
        {@const current = screen === item.id}
        <button
            type="button"
            class="relative flex h-12 flex-1 flex-col items-center justify-center gap-0.5 transition-colors duration-100 sm:h-[52px] sm:w-[60px] sm:flex-initial sm:gap-1
                {current
                ? 'bg-accent-muted text-fg-primary'
                : 'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'}"
            style="--wails-draggable:no-drag"
            onclick={() => setScreen(item.id)}
            aria-current={current ? 'page' : undefined}
        >
            {#if current}
                <span
                    class="bg-accent absolute inset-x-0 top-0 h-0.5 sm:inset-y-0 sm:left-0 sm:right-auto sm:h-auto sm:w-0.5"
                    aria-hidden="true"
                ></span>
            {/if}
            <svg
                class="h-[18px] w-[18px]"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                {@html item.icon}
            </svg>
            <span
                class="text-[10.5px] leading-[1.3] tracking-tight {current
                    ? 'font-semibold'
                    : 'font-medium'}">{item.label}</span
            >
        </button>
    {/each}

    <div class="hidden min-h-4 flex-1 sm:block"></div>

    <div
        class="flex flex-row items-center gap-1 sm:flex-col"
        style="--wails-draggable:no-drag"
    >
        <div class="hidden sm:block">
            <ReleaseIndicator variant="rail" />
        </div>
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary hidden h-10 w-11 items-center justify-center transition-colors sm:flex"
            onclick={toggleKeymap}
            aria-label="Keyboard shortcuts"
            title="Keyboard shortcuts (Ctrl+K or ?)"
        >
            <span class="font-mono text-[13px] font-semibold leading-none"
                >?</span
            >
        </button>
        <button
            type="button"
            class="relative flex h-12 min-w-[60px] flex-col items-center justify-center gap-0.5 transition-colors sm:h-10 sm:w-11 sm:min-w-0
                {screen === 'settings'
                ? 'bg-accent-muted text-fg-primary'
                : 'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'}"
            onclick={() => setScreen('settings')}
            aria-label="Settings"
            aria-current={screen === 'settings' ? 'page' : undefined}
            title="Settings"
        >
            {#if screen === 'settings'}
                <span
                    class="bg-accent absolute inset-x-0 top-0 h-0.5 sm:inset-y-0 sm:left-0 sm:right-auto sm:h-auto sm:w-0.5"
                    aria-hidden="true"
                ></span>
            {/if}
            <svg
                class="h-[18px] w-[18px]"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <path d="M12 2l8.66 5v10L12 22l-8.66-5V7z"></path>
                <circle cx="12" cy="12" r="3"></circle>
            </svg>
            <span
                class="text-[10.5px] leading-[1.3] tracking-tight sm:hidden {screen ===
                'settings'
                    ? 'font-semibold'
                    : 'font-medium'}">Settings</span
            >
        </button>
    </div>
</nav>
