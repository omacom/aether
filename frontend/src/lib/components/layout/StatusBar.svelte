<script lang="ts">
    import {onMount} from 'svelte';
    import {
        getPalette,
        getIconTheme,
        getAppOverrides,
    } from '$lib/stores/theme.svelte';
    import {isAppIncluded} from '$lib/stores/settings.svelte';
    import {
        getTargetsVisible,
        toggleTargetsVisible,
    } from '$lib/stores/ui.svelte';
    import {
        getOmarchyAvailable,
        initOmarchyCapabilities,
    } from '$lib/stores/omarchy.svelte';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import {appLabel} from '$lib/constants/apps';
    import {countPassingAA} from '$lib/utils/color';
    import {iconThemeSummary} from '$lib/utils/iconThemeSummary';
    import {loadTargetApps} from '$lib/utils/targetApps';

    initOmarchyCapabilities();

    let isOmarchy = $derived(getOmarchyAvailable());
    let aaCount = $derived(countPassingAA(getPalette()));
    let overrideCount = $derived(
        Object.values(
            isOmarchy ? getNativeAppOverrides() : getAppOverrides()
        ).reduce((sum, o) => sum + Object.keys(o).length, 0)
    );

    // The icon theme list gives the name of an explicit theme. The summary
    // text is the same as in the Adjust tab.
    let iconThemes = $state<{id: string; name: string; origin?: string}[]>([]);
    let iconThemesLoaded = $state(false);
    let iconText = $derived(
        iconThemeSummary(getIconTheme(), iconThemes, iconThemesLoaded).summary
    );

    // The apps that are on in the Targets strip, in strip order.
    let targetApps = $state<string[]>([]);
    let targetsLoaded = $state(false);
    let onApps = $derived(targetApps.filter(app => isAppIncluded(app)));
    // With no app on, the item reads `Targets` alone.
    let targetsText = $derived(
        onApps.length === 0
            ? ''
            : ': ' +
                  onApps.slice(0, 5).map(appLabel).join(', ') +
                  (onApps.length > 5 ? ` +${onApps.length - 5}` : '')
    );
    let targetsVisible = $derived(getTargetsVisible());

    onMount(async () => {
        targetApps = await loadTargetApps();
        targetsLoaded = true;
        try {
            const api = await import('../../../../wailsjs/go/main/App');
            const result = await api.ListInstalledIconThemes();
            iconThemes = Array.isArray(result) ? result : [];
            iconThemesLoaded = true;
        } catch {
            // The summary falls back to the stored theme id.
        }
    });
</script>

<footer
    class="bg-bg-secondary border-border text-fg-secondary flex min-h-[30px] shrink-0 flex-wrap items-center gap-x-4 gap-y-1 border-t px-4 py-1 text-[11.5px] leading-[1.4]"
>
    <span class="flex items-center gap-1.5">
        <span
            class="h-1.5 w-1.5 {aaCount === 7 ? 'bg-success' : 'bg-warning'}"
            aria-hidden="true"
        ></span>
        {aaCount} of 7 text colors pass AA
    </span>
    {#if overrideCount > 0}
        <span title="Active per-app template overrides"
            >{overrideCount} app override{overrideCount === 1 ? '' : 's'}</span
        >
    {/if}
    <span>Icons: {iconText}</span>
    <span class="flex-1"></span>
    {#if !isOmarchy && targetsLoaded}
        <button
            type="button"
            class="hover:text-fg-primary min-w-0 max-w-full truncate transition-colors"
            onclick={toggleTargetsVisible}
            title={targetsVisible
                ? 'Hide the Targets strip'
                : 'Show the Targets strip'}
            aria-pressed={targetsVisible}
        >
            Targets{targetsText}
        </button>
    {/if}
    <span class="font-mono" title="Aether version">v{__APP_VERSION__}</span>
</footer>
