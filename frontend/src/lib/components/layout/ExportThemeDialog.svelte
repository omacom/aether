<script lang="ts">
    import type {main} from '../../../../wailsjs/go/models';
    import {
        getPalette,
        getWallpaperPath,
        getWallpaperBlur,
        getLightMode,
        getAdditionalImages,
        getExtendedColors,
        getNativeColors,
        getIconTheme,
        getAppOverrides,
    } from '$lib/stores/theme.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import Modal from '$lib/components/shared/Modal.svelte';
    import DialogHeader from '$lib/components/shared/DialogHeader.svelte';
    import DialogFooter from '$lib/components/shared/DialogFooter.svelte';
    import {
        getOmarchyAvailable,
        initOmarchyCapabilities,
    } from '$lib/stores/omarchy.svelte';

    // The Export theme dialog. The Editor top bar opens it from the
    // More actions menu.
    let {open, onclose}: {open: boolean; onclose: () => void} = $props();

    let exportName = $state('');
    let installToOmarchy = $state(false);
    let isOmarchy = $derived(getOmarchyAvailable());
    let exportNameInput = $state<HTMLInputElement | null>(null);

    initOmarchyCapabilities();

    $effect(() => {
        if (open) exportNameInput?.focus();
    });

    const exportAppGroups = [
        {
            label: 'Editor themes',
            apps: [
                {key: 'vscode', name: 'VS Code'},
                {key: 'zed', name: 'Zed'},
                {key: 'neovim', name: 'Neovim'},
            ],
        },
        {
            label: 'Terminals',
            apps: [
                {key: 'alacritty', name: 'Alacritty'},
                {key: 'foot', name: 'Foot'},
                {key: 'ghostty', name: 'Ghostty'},
                {key: 'kitty', name: 'Kitty'},
                {key: 'warp', name: 'Warp'},
            ],
        },
        {
            label: 'Desktop',
            apps: [
                {key: 'hyprland', name: 'Hyprland'},
                {key: 'hyprlock', name: 'Hyprlock'},
                {key: 'icons', name: 'Icons'},
                {key: 'mako', name: 'Mako'},
                {key: 'swayosd', name: 'SwayOSD'},
                {key: 'walker', name: 'Walker'},
                {key: 'waybar', name: 'Waybar'},
                {key: 'wofi', name: 'Wofi'},
            ],
        },
        {
            label: 'Apps',
            apps: [
                {key: 'btop', name: 'Btop'},
                {key: 'chromium', name: 'Chromium'},
                {key: 'vencord', name: 'Vencord'},
                {key: 'colors', name: 'Colors (.toml)'},
            ],
        },
    ] as const;

    function createDefaultExportApps(): Record<string, boolean> {
        const apps: Record<string, boolean> = {};
        for (const group of exportAppGroups) {
            for (const app of group.apps) {
                apps[app.key] = true;
            }
        }
        return apps;
    }

    let exportApps = $state<Record<string, boolean>>(createDefaultExportApps());
    let exportAppCount = $derived(
        exportAppGroups.reduce((sum, group) => sum + group.apps.length, 0)
    );
    let exportSelectedCount = $derived(
        Object.values(exportApps).filter(Boolean).length
    );

    function setAllExportApps(enabled: boolean) {
        for (const key of Object.keys(exportApps)) exportApps[key] = enabled;
    }

    async function handleExport() {
        if (!exportName.trim()) return;
        try {
            await initOmarchyCapabilities();
            const {ExportTheme} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const nativeExport = getOmarchyAvailable();
            const includedApps = Object.entries(exportApps)
                .filter(([, enabled]) => enabled)
                .map(([key]) => key);
            const path = await ExportTheme({
                name: exportName.trim(),
                includedApps,
                palette: getPalette(),
                wallpaperPath: getWallpaperPath(),
                wallpaperBlur: getWallpaperBlur(),
                lightMode: getLightMode(),
                additionalImages: getAdditionalImages(),
                extendedColors: getExtendedColors(),
                nativeColors: getNativeColors(),
                iconTheme: {...getIconTheme()},
                installToOmarchy,
                appOverrides: nativeExport
                    ? getNativeAppOverrides()
                    : getAppOverrides(),
            } as unknown as main.ExportThemeRequest);
            // Path ends with .../omarchy-{slug}-theme — pull the slug so the
            // user can see what name actually went into Omarchy's menu.
            const slug =
                path.match(/omarchy-(.+)-theme$/)?.[1] ?? exportName.trim();
            showToast(
                installToOmarchy
                    ? `Installed as Omarchy theme: ${slug}`
                    : `Exported to ${path}`
            );
            onclose();
            exportName = '';
            installToOmarchy = false;
        } catch (e: any) {
            showToast(e?.message || 'Export failed');
        }
    }
</script>

{#snippet checkbox(label: string, checked: boolean, toggle: () => void)}
    <button
        type="button"
        role="checkbox"
        aria-checked={checked}
        class="text-fg-secondary hover:text-fg-primary flex h-[26px] items-center gap-2 text-left text-[12px] transition-colors"
        onclick={toggle}
    >
        <span
            class="text-accent-fg flex h-3.5 w-3.5 shrink-0 items-center justify-center border transition-colors
                {checked ? 'bg-accent border-accent' : 'border-border-focus'}"
        >
            {#if checked}
                <svg
                    class="h-2.5 w-2.5"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3.5"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"><path d="M20 6 9 17l-5-5"></path></svg
                >
            {/if}
        </span>
        <span class="truncate">{label}</span>
    </button>
{/snippet}

<Modal
    {open}
    {onclose}
    onenter={handleExport}
    bare
    label="Export theme"
    panelClass="flex w-[460px] max-h-[85vh] flex-col"
>
    <DialogHeader title="Export theme" {onclose} />
    <div
        class="flex min-h-0 flex-col gap-[18px] overflow-y-auto px-5 py-[18px]"
    >
        <label class="flex flex-col gap-1.5">
            <span class="text-fg-secondary text-[12px] font-medium"
                >Theme name</span
            >
            <input
                bind:this={exportNameInput}
                type="text"
                class="bg-bg-primary border-border text-fg-primary focus:border-accent h-[34px] border px-2.5 text-[13px] outline-none transition-colors"
                placeholder="e.g. Midnight Aurora"
                bind:value={exportName}
            />
        </label>
        {#if isOmarchy}
            <p class="text-fg-dimmed text-[12px] leading-relaxed">
                Exports a native colors.toml theme. Omarchy generates and
                reloads application themes when it is applied.
            </p>
            {@render checkbox(
                'Install as Omarchy theme',
                installToOmarchy,
                () => (installToOmarchy = !installToOmarchy)
            )}
        {:else}
            <div class="flex flex-col gap-3.5">
                <div class="flex items-baseline justify-between">
                    <span class="text-fg-secondary text-[12px] font-medium"
                        >Include apps</span
                    >
                    <span class="text-fg-dimmed text-[11.5px]">
                        {exportSelectedCount} of {exportAppCount} selected ·
                        <button
                            type="button"
                            class="text-accent hover:text-accent-hover"
                            onclick={() => setAllExportApps(true)}>All</button
                        >
                        ·
                        <button
                            type="button"
                            class="text-accent hover:text-accent-hover"
                            onclick={() => setAllExportApps(false)}>None</button
                        >
                    </span>
                </div>
                {#each exportAppGroups as group}
                    <div>
                        <div
                            class="text-fg-dimmed mb-1.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
                        >
                            {group.label}
                        </div>
                        <div class="grid grid-cols-3 gap-x-2.5 gap-y-0.5">
                            {#each group.apps as app}
                                {@render checkbox(
                                    app.name,
                                    exportApps[app.key],
                                    () =>
                                        (exportApps[app.key] =
                                            !exportApps[app.key])
                                )}
                            {/each}
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
    <DialogFooter>
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 px-3.5 text-[12px] transition-colors"
            onclick={() => onclose()}>Cancel</button
        >
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
            onclick={handleExport}
            disabled={!exportName.trim()}>Export</button
        >
    </DialogFooter>
</Modal>
