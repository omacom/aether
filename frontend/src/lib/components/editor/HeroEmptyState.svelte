<script lang="ts">
    import {onMount} from 'svelte';
    import {
        showToast,
        setScreen,
        setWallpaperSource,
        setLibraryTab,
        dismissOnboarding,
        openCommandPalette,
        toggleKeymap,
    } from '$lib/stores/ui.svelte';
    import {
        setWallpaperPath,
        setPalette,
        setLightMode,
        getIsExtracting,
    } from '$lib/stores/theme.svelte';
    import {extractColors} from '$lib/actions/themeActions';
    import {
        getLocalWallpapers,
        getLocalLoaded,
        loadLocalWallpapers,
    } from '$lib/stores/local.svelte';
    import {PRESET_THEMES} from '$lib/constants/colors';
    import LazyImage from '$lib/components/shared/LazyImage.svelte';
    import Kbd from '$lib/components/shared/Kbd.svelte';
    import aetherLogo from '../../../assets/aether-logo.png';

    const STARTER_PRESETS = [
        {name: 'Tokyo Night', light: false},
        {name: 'Catppuccin Mocha', light: false},
        {name: 'Gruvbox Dark', light: false},
        {name: 'Catppuccin Latte', light: true},
    ] as const;

    const STEPS = [
        {
            title: 'Pick a wallpaper',
            body: 'Drop a file, pick one above, or browse Wallpapers.',
        },
        {
            title: 'Refine and preview',
            body: 'Edit colors in the inspector and check the Omarchy preview.',
        },
        {
            title: 'Apply to Omarchy',
            body: '',
        },
    ] as const;

    let isBrowsing = $state(false);
    let busyPath = $state('');
    let extracting = $derived(getIsExtracting());

    // Put bundled Aether wallpapers first so first launch always offers clean
    // dark and light examples, then fill up to 4 slots from the local folder.
    let starterWallpapers = $derived.by(() => {
        const list = getLocalWallpapers();
        if (list.length === 0) return [];
        const isBundled = (wp: {name: string; path: string}) =>
            /^aether-/i.test(wp.name) || /[\\/]Aether[\\/]/i.test(wp.path);
        const sorted = [...list].sort(
            (a, b) => Number(isBundled(b)) - Number(isBundled(a))
        );
        return sorted.slice(0, 4);
    });

    onMount(() => {
        if (!getLocalLoaded()) {
            void loadLocalWallpapers();
        }
    });

    function handleSkip() {
        dismissOnboarding();
    }

    async function startFromWallpaper(path: string) {
        if (!path || extracting || busyPath) return;
        busyPath = path;
        try {
            setWallpaperPath(path);
            dismissOnboarding();
            await extractColors();
        } finally {
            busyPath = '';
        }
    }

    function startFromPreset(name: string, light: boolean) {
        const colors = PRESET_THEMES[name];
        if (!colors) return;
        setLightMode(light);
        setPalette(colors);
        dismissOnboarding();
        showToast(`Loaded ${name} preset`);
    }

    async function handleBrowse() {
        if (isBrowsing || extracting) return;
        isBrowsing = true;
        try {
            const {OpenFileDialog} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const path = await OpenFileDialog();
            if (path) {
                setWallpaperPath(path);
                dismissOnboarding();
                await extractColors();
            }
        } catch {
            showToast('Could not open that image file');
        } finally {
            isBrowsing = false;
        }
    }

    function openWallpapers() {
        setWallpaperSource('all');
        setScreen('wallpapers');
    }

    function openLibrary() {
        setLibraryTab('system');
        setScreen('library');
    }
</script>

<section
    class="@container flex min-h-full items-start justify-center px-6 py-7 min-[1190px]:items-center"
    aria-labelledby="onboarding-heading"
    data-onboarding
>
    <div class="flex w-full max-w-[620px] flex-col gap-6">
        <header class="flex items-start justify-between gap-4">
            <div class="flex min-w-0 items-start gap-3">
                <img
                    src={aetherLogo}
                    alt=""
                    class="mt-0.5 h-7 w-7 shrink-0 object-contain"
                />
                <div class="min-w-0">
                    <h2
                        id="onboarding-heading"
                        class="text-fg-primary text-[18px] font-semibold leading-[1.25] tracking-[-0.015em]"
                    >
                        Build an Omarchy theme from any wallpaper
                    </h2>
                    <p
                        class="text-fg-secondary mt-1 text-[12.5px] leading-[1.5]"
                    >
                        Drop an image on this window, choose a starter below, or
                        skip straight to the editor.
                    </p>
                </div>
            </div>
            <button
                type="button"
                class="border-border text-fg-secondary hover:border-border-focus hover:bg-bg-hover hover:text-fg-primary h-8 shrink-0 border px-3.5 text-[12px] font-medium transition-colors"
                onclick={handleSkip}
                title="Skip onboarding and open the editor"
                data-skip-onboarding
            >
                Skip
            </button>
        </header>

        <div
            class="bg-bg-surface border-border-focus flex flex-wrap items-center justify-between gap-3 border border-dashed px-4 py-3.5"
        >
            <div class="flex flex-wrap items-center gap-2">
                <button
                    type="button"
                    class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
                    onclick={handleBrowse}
                    disabled={isBrowsing || extracting}
                >
                    {isBrowsing ? 'Opening…' : 'Choose image…'}
                </button>
                <button
                    type="button"
                    class="border-border text-fg-primary hover:border-border-focus hover:bg-bg-hover h-8 border px-3.5 text-[12px] font-medium transition-colors"
                    onclick={openWallpapers}
                >
                    Browse Wallpapers
                </button>
                <button
                    type="button"
                    class="border-border text-fg-primary hover:border-border-focus hover:bg-bg-hover h-8 border px-3.5 text-[12px] font-medium transition-colors"
                    onclick={openLibrary}
                >
                    Open Library
                </button>
            </div>
            <span class="text-fg-secondary text-[11.5px]">
                or drop a file here
            </span>
        </div>

        {#if starterWallpapers.length > 0}
            <div class="flex flex-col gap-2">
                <div class="flex items-baseline justify-between gap-2">
                    <h3 class="text-fg-primary text-[12.5px] font-semibold">
                        Start with a wallpaper
                    </h3>
                    <span class="text-fg-secondary text-[11.5px]">
                        Extracts 16 colors at once
                    </span>
                </div>
                <div
                    class="@[460px]:grid-cols-4 grid grid-cols-2 gap-2"
                    data-starter-wallpapers
                >
                    {#each starterWallpapers as wp (wp.path)}
                        <button
                            type="button"
                            class="border-border hover:border-accent group relative aspect-[16/10] w-full overflow-hidden border bg-black text-left transition-colors disabled:opacity-60"
                            onclick={() => void startFromWallpaper(wp.path)}
                            disabled={extracting || !!busyPath}
                            title="Use {wp.name} and extract palette"
                            data-starter-wallpaper={wp.name}
                        >
                            <LazyImage path={wp.path} alt={wp.name} />
                            <span
                                class="pointer-events-none absolute inset-x-0 bottom-0 truncate bg-[linear-gradient(to_top,rgba(0,0,0,0.86)_0%,rgba(0,0,0,0.48)_65%,rgba(0,0,0,0)_100%)] px-2 pb-1.5 pt-5 font-mono text-[10.5px] font-medium text-white"
                            >
                                {busyPath === wp.path ? 'Extracting…' : wp.name}
                            </span>
                        </button>
                    {/each}
                </div>
            </div>
        {/if}

        <div class="flex flex-col gap-2">
            <h3 class="text-fg-primary text-[12.5px] font-semibold">
                Or start from a palette
            </h3>
            <div
                class="@[540px]:grid-cols-4 grid grid-cols-2 gap-2"
                data-starter-presets
            >
                {#each STARTER_PRESETS as preset (preset.name)}
                    {@const colors = PRESET_THEMES[preset.name]}
                    <button
                        type="button"
                        class="border-border bg-bg-secondary hover:border-border-focus hover:bg-bg-hover flex flex-col gap-2 border p-2 text-left transition-colors"
                        onclick={() =>
                            startFromPreset(preset.name, preset.light)}
                        data-starter-preset={preset.name}
                    >
                        <span
                            class="border-border flex h-2.5 w-full border"
                            aria-hidden="true"
                        >
                            {#each colors.slice(0, 8) as color, idx (idx)}
                                <span
                                    class="flex-1"
                                    style:background-color={color}
                                ></span>
                            {/each}
                        </span>
                        <span
                            class="text-fg-primary truncate text-[11.5px] font-medium"
                        >
                            {preset.name}
                        </span>
                    </button>
                {/each}
            </div>
        </div>

        <ol
            class="border-border @[480px]:grid-cols-3 grid grid-cols-1 gap-4 border-t pt-5"
        >
            {#each STEPS as step, i (step.title)}
                <li class="flex flex-col gap-1">
                    <div class="flex items-center gap-2">
                        <span
                            class="border-border text-fg-secondary flex h-5 w-5 shrink-0 items-center justify-center border font-mono text-[10.5px] font-medium"
                        >
                            {i + 1}
                        </span>
                        <span
                            class="text-fg-primary text-[12.5px] font-semibold"
                        >
                            {step.title}
                        </span>
                    </div>
                    <p class="text-fg-secondary text-[12px] leading-[1.45]">
                        {#if i === 2}
                            Click Apply theme or press <Kbd
                                class="text-fg-primary text-[10px]">Ctrl ↵</Kbd
                            > to update your desktop.
                        {:else}
                            {step.body}
                        {/if}
                    </p>
                </li>
            {/each}
        </ol>

        <footer
            class="border-border text-fg-secondary flex flex-wrap items-center justify-between gap-2 border-t pt-3.5 text-[11.5px]"
        >
            <div class="flex flex-wrap items-center gap-1.5">
                <span>Press</span>
                <button
                    type="button"
                    class="hover:text-fg-primary transition-colors"
                    onclick={openCommandPalette}
                >
                    <Kbd class="text-[10px]">Ctrl P</Kbd>
                </button>
                <span>for commands or</span>
                <button
                    type="button"
                    class="hover:text-fg-primary transition-colors"
                    onclick={toggleKeymap}
                >
                    <Kbd class="text-[10px]">?</Kbd>
                </button>
                <span>for shortcuts.</span>
            </div>
        </footer>
    </div>
</section>
