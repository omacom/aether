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
        loadPreset,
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
    import PaletteStrip from '$lib/components/shared/PaletteStrip.svelte';
    import Kbd from '$lib/components/shared/Kbd.svelte';
    import aetherLogo from '../../../assets/aether-logo.png';
    import {t, N_} from '$lib/i18n/i18n.svelte';

    const STARTER_PRESETS = [
        'Tokyo Night',
        'Catppuccin Mocha',
        'Gruvbox Dark',
        'Catppuccin Latte',
    ] as const;

    const STEPS = [
        {
            title: N_('Choose a starting point'),
            body: N_('Extract colors from an image or load a preset.'),
        },
        {
            title: N_('Refine and preview'),
            body: N_('Select a color to edit it. Check the result in Preview.'),
        },
        {
            title: N_('Apply to Omarchy'),
            body: '',
        },
    ] as const;

    // The footer sentence wraps 2 shortcut buttons. A translation can put
    // the placeholders in any order.
    let footerParts = $derived(
        t('Press {commands} for commands or {shortcuts} for shortcuts.')
            .split(/(\{commands\}|\{shortcuts\})/)
            .map(part => part.trim())
            .filter(Boolean)
    );

    let isBrowsing = $state(false);
    let busyPath = $state('');
    let extracting = $derived(getIsExtracting());

    // Put bundled Aether wallpapers first so first launch always offers clean
    // dark and light examples, then fill up to 4 slots from the local folder.
    let starterWallpapers = $derived.by(() => {
        const list = getLocalWallpapers();
        if (list.length === 0) return [];
        // The scanner returns names relative to the wallpaper folder.
        const isBundled = (wp: {name: string; path: string}) =>
            /(^|[\\/])aether-/i.test(wp.name) ||
            /[\\/]Aether[\\/]/i.test(wp.path);
        const sorted = [...list].sort(
            (a, b) => Number(isBundled(b)) - Number(isBundled(a))
        );
        const seen = new Set<string>();
        return sorted
            .map(wp => ({...wp, name: wp.name.split(/[\\/]/).pop() || wp.name}))
            .filter(wp => {
                const variant = wp.name
                    .match(/^aether-(dark|light)(?:-\d+k)?\./i)?.[1]
                    ?.toLowerCase();
                if (!variant) return true;
                if (seen.has(variant)) return false;
                seen.add(variant);
                return true;
            })
            .slice(0, 4);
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

    function startFromPreset(name: string) {
        const colors = PRESET_THEMES[name];
        if (!colors) return;
        loadPreset(colors);
        dismissOnboarding();
        showToast(t('Loaded {name} preset', {name}));
    }

    async function handleBrowse() {
        if (isBrowsing || extracting) return;
        isBrowsing = true;
        try {
            const {OpenFileDialog} = await import(
                '../../../../bindings/aether/app'
            );
            const path = await OpenFileDialog();
            if (path) {
                setWallpaperPath(path);
                dismissOnboarding();
                await extractColors();
            }
        } catch {
            showToast(t('Could not open that image file'));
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
    class="@container flex min-h-full items-center justify-center px-6 py-7"
    aria-labelledby="onboarding-heading"
    data-onboarding
>
    <div class="flex w-full max-w-[720px] flex-col gap-6">
        <header class="flex items-start justify-between gap-4">
            <div class="flex min-w-0 items-start gap-3">
                <img
                    src={aetherLogo}
                    alt=""
                    class="mt-0.5 h-7 w-7 shrink-0 object-contain"
                />
                <div class="min-w-0">
                    <h1
                        id="onboarding-heading"
                        class="text-fg-primary text-[22px] font-semibold leading-[1.25] tracking-[-0.015em]"
                    >
                        {t('Create an Omarchy theme')}
                    </h1>
                    <p
                        class="text-fg-secondary mt-1 text-[12.5px] leading-[1.5]"
                    >
                        {t(
                            'Start with a wallpaper or a preset. Choose Skip to edit the default palette.'
                        )}
                    </p>
                </div>
            </div>
            <button
                type="button"
                class="border-border text-fg-secondary hover:border-border-focus hover:bg-bg-hover hover:text-fg-primary h-8 shrink-0 border px-3.5 text-[12px] font-medium transition-colors"
                onclick={handleSkip}
                title={t('Skip onboarding and open the editor')}
                data-skip-onboarding
            >
                {t('Skip')}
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
                    {isBrowsing ? t('Opening…') : t('Choose image…')}
                </button>
                <button
                    type="button"
                    class="border-border text-fg-primary hover:border-border-focus hover:bg-bg-hover h-8 border px-3.5 text-[12px] font-medium transition-colors"
                    onclick={openWallpapers}
                >
                    {t('Browse Wallpapers')}
                </button>
                <button
                    type="button"
                    class="border-border text-fg-primary hover:border-border-focus hover:bg-bg-hover h-8 border px-3.5 text-[12px] font-medium transition-colors"
                    onclick={openLibrary}
                >
                    {t('Open Library')}
                </button>
            </div>
            <span class="text-fg-secondary text-[11.5px]">
                {t('or drop a file here')}
            </span>
        </div>

        {#if starterWallpapers.length > 0}
            <div class="flex flex-col gap-2">
                <div class="flex items-baseline justify-between gap-2">
                    <h3 class="text-fg-primary text-[12.5px] font-semibold">
                        {t('Start with a wallpaper')}
                    </h3>
                    <span class="text-fg-secondary text-[11.5px]">
                        {t('Extracts 16 colors at once')}
                    </span>
                </div>
                <div
                    class="grid grid-cols-2 gap-2 {starterWallpapers.length ===
                    4
                        ? '@[460px]:grid-cols-4'
                        : starterWallpapers.length === 3
                          ? '@[460px]:grid-cols-3'
                          : ''}"
                    data-starter-wallpapers
                >
                    {#each starterWallpapers as wp (wp.path)}
                        <button
                            type="button"
                            class="border-border hover:border-accent group relative aspect-[16/10] max-h-[148px] w-full overflow-hidden border bg-black text-start transition-colors disabled:opacity-60"
                            onclick={() => void startFromWallpaper(wp.path)}
                            disabled={extracting || !!busyPath}
                            title={t('Use {name} and extract palette', {
                                name: wp.name,
                            })}
                            data-starter-wallpaper={wp.name}
                        >
                            <LazyImage path={wp.path} alt={wp.name} />
                            <span
                                dir={busyPath === wp.path ? undefined : 'ltr'}
                                class="pointer-events-none absolute inset-x-0 bottom-0 truncate bg-[linear-gradient(to_top,rgba(0,0,0,0.86)_0%,rgba(0,0,0,0.48)_65%,rgba(0,0,0,0)_100%)] px-2 pb-1.5 pt-5 font-mono text-[10.5px] font-medium text-white"
                            >
                                {busyPath === wp.path
                                    ? t('Extracting…')
                                    : wp.name}
                            </span>
                        </button>
                    {/each}
                </div>
            </div>
        {/if}

        <div class="flex flex-col gap-2">
            <h3 class="text-fg-primary text-[12.5px] font-semibold">
                {t('Or start from a palette')}
            </h3>
            <div
                class="@[540px]:grid-cols-4 grid grid-cols-2 gap-2"
                data-starter-presets
            >
                {#each STARTER_PRESETS as preset (preset)}
                    <button
                        type="button"
                        class="border-border bg-bg-secondary hover:border-border-focus hover:bg-bg-hover flex flex-col gap-2 border p-2 text-start transition-colors"
                        onclick={() => startFromPreset(preset)}
                        data-starter-preset={preset}
                    >
                        <PaletteStrip
                            colors={PRESET_THEMES[preset]}
                            class="border-border h-6 w-full border"
                        />
                        <span
                            class="text-fg-primary truncate text-[11.5px] font-medium"
                        >
                            {preset}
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
                            {t(step.title)}
                        </span>
                    </div>
                    <p class="text-fg-secondary text-[12px] leading-[1.45]">
                        {#if i === 2}
                            {t(
                                'Choose Apply theme to save a theme folder and update your desktop.'
                            )}
                        {:else}
                            {t(step.body)}
                        {/if}
                    </p>
                </li>
            {/each}
        </ol>

        <footer
            class="border-border text-fg-secondary flex flex-wrap items-center justify-between gap-2 border-t pt-3.5 text-[11.5px]"
        >
            <div class="flex flex-wrap items-center gap-1.5">
                {#each footerParts as part}
                    {#if part === '{commands}'}
                        <button
                            type="button"
                            class="hover:text-fg-primary transition-colors"
                            onclick={openCommandPalette}
                        >
                            <Kbd class="text-[10px]">Ctrl P</Kbd>
                        </button>
                    {:else if part === '{shortcuts}'}
                        <button
                            type="button"
                            class="hover:text-fg-primary transition-colors"
                            onclick={toggleKeymap}
                        >
                            <Kbd class="text-[10px]">?</Kbd>
                        </button>
                    {:else}
                        <span>{part}</span>
                    {/if}
                {/each}
            </div>
        </footer>
    </div>
</section>
