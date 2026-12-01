<script lang="ts">
    import {onMount, tick} from 'svelte';
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import SettingsView from '$lib/components/settings/SettingsView.svelte';
    import NeovimThemes from '$lib/components/sidebar/NeovimThemes.svelte';
    import AboutView from '$lib/components/layout/AboutView.svelte';
    import {getSettingsAnchor} from '$lib/stores/ui.svelte';

    let anchor = $derived(getSettingsAnchor());
    let aboutSection = $state<HTMLElement | null>(null);

    async function scrollToAnchor(): Promise<void> {
        await tick();
        if (getSettingsAnchor() === 'about') {
            aboutSection?.scrollIntoView?.({block: 'start'});
        }
    }

    onMount(scrollToAnchor);
    // The About anchor can change while the screen is open.
    $effect(() => {
        if (anchor === 'about') void scrollToAnchor();
    });
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <TopBar title="Settings" />
    <div class="min-h-0 flex-1 overflow-y-auto">
        <div class="mx-auto flex max-w-[720px] flex-col gap-7 p-6">
            <section aria-labelledby="settings-wallpapers">
                <h2
                    id="settings-wallpapers"
                    class="text-fg-primary text-[14px] font-semibold"
                >
                    Wallpapers
                </h2>
                <p class="text-fg-secondary mb-3 mt-0.5 text-[12px]">
                    Choose where Aether finds local wallpapers.
                </p>
                <SettingsView />
            </section>

            <section aria-labelledby="settings-neovim">
                <h2
                    id="settings-neovim"
                    class="text-fg-primary text-[14px] font-semibold"
                >
                    Neovim
                </h2>
                <p class="text-fg-secondary mb-3 mt-0.5 text-[12px]">
                    Choose which Neovim colorscheme Aether writes with the
                    theme.
                </p>
                <div class="border-border bg-bg-secondary border">
                    <NeovimThemes open />
                </div>
            </section>

            <section aria-labelledby="settings-about" bind:this={aboutSection}>
                <h2
                    id="settings-about"
                    class="text-fg-primary text-[14px] font-semibold"
                >
                    About
                </h2>
                <p class="text-fg-secondary mb-3 mt-0.5 text-[12px]">
                    Version, links, and author.
                </p>
                <AboutView />
            </section>
        </div>
    </div>
</div>
