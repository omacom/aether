<script lang="ts">
    import {
        getScreen,
        setScreen,
        toggleKeymap,
        type Screen,
    } from '$lib/stores/ui.svelte';
    import ReleaseIndicator from '$lib/components/layout/ReleaseIndicator.svelte';
    import aetherLogo from '../../../assets/aether-logo.png';
    import {t, N_} from '$lib/i18n/i18n.svelte';

    let screen = $derived(getScreen());
    let nav = $state<HTMLElement>();

    // A long label widens the rail. What is fixed beside the rail reads this.
    $effect(() => {
        const rail = nav;
        if (!rail || typeof ResizeObserver === 'undefined') return;
        const observer = new ResizeObserver(() =>
            document.documentElement.style.setProperty(
                '--rail-width',
                `${rail.offsetWidth}px`
            )
        );
        observer.observe(rail);
        return () => observer.disconnect();
    });
    const items: {id: Screen; label: string; icon: string}[] = [
        {
            id: 'editor',
            label: N_('Editor'),
            // Sliders
            icon: '<line x1="4" y1="21" x2="4" y2="14"/><line x1="4" y1="10" x2="4" y2="3"/><line x1="12" y1="21" x2="12" y2="12"/><line x1="12" y1="8" x2="12" y2="3"/><line x1="20" y1="21" x2="20" y2="16"/><line x1="20" y1="12" x2="20" y2="3"/><line x1="1" y1="14" x2="7" y2="14"/><line x1="9" y1="8" x2="15" y2="8"/><line x1="17" y1="16" x2="23" y2="16"/>',
        },
        {
            id: 'wallpapers',
            label: N_('Wallpapers'),
            // Image
            icon: '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-5-5L5 21"/>',
        },
        {
            id: 'library',
            label: N_('Library'),
            // Layers
            icon: '<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>',
        },
    ];
</script>

<nav
    bind:this={nav}
    aria-label={t('Main')}
    class="bg-bg-secondary border-border flex min-w-[68px] shrink-0 flex-col items-center gap-1 border-e pb-3.5 pt-3.5"
    style="--wails-draggable:drag"
>
    <button
        type="button"
        class="mb-3.5 flex h-[30px] w-[30px] items-center justify-center"
        style="--wails-draggable:no-drag"
        onclick={() => setScreen('editor')}
        aria-label="Aether"
        title={t('Editor')}
    >
        <img src={aetherLogo} alt="" class="h-[26px] w-[26px] object-contain" />
    </button>

    {#each items as item}
        {@const current = screen === item.id}
        <button
            type="button"
            class="relative mx-[2.5px] flex h-[52px] min-w-[62px] flex-col items-center justify-center gap-1 self-stretch transition-colors duration-100
                {current
                ? 'bg-accent-muted text-fg-primary'
                : 'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'}"
            style="--wails-draggable:no-drag"
            onclick={() => setScreen(item.id)}
            aria-current={current ? 'page' : undefined}
        >
            {#if current}
                <span
                    class="bg-accent absolute inset-y-0 start-0 w-0.5"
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
                class="min-w-min max-w-[62px] break-keep px-0.5 text-center text-[10.5px] leading-[1.3] tracking-tight {current
                    ? 'font-semibold'
                    : 'font-medium'}">{t(item.label)}</span
            >
        </button>
    {/each}

    <div class="min-h-4 flex-1"></div>

    <div
        class="flex flex-col items-center gap-1"
        style="--wails-draggable:no-drag"
    >
        <ReleaseIndicator variant="rail" />
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-10 w-11 items-center justify-center transition-colors"
            onclick={toggleKeymap}
            aria-label={t('Keyboard shortcuts')}
            title={t('Keyboard shortcuts ({shortcut} or {alternative})', {
                shortcut: 'Ctrl+K',
                alternative: '?',
            })}
        >
            <span class="font-mono text-[13px] font-semibold leading-none"
                >?</span
            >
        </button>
        <button
            type="button"
            class="relative flex h-10 w-11 items-center justify-center transition-colors
                {screen === 'settings'
                ? 'bg-accent-muted text-fg-primary'
                : 'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary'}"
            onclick={() => setScreen('settings')}
            aria-label={t('Settings')}
            aria-current={screen === 'settings' ? 'page' : undefined}
            title={t('Settings')}
        >
            {#if screen === 'settings'}
                <span
                    class="bg-accent absolute inset-y-0 start-0 w-0.5"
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
        </button>
    </div>
</nav>
