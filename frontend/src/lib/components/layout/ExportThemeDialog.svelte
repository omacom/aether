<script lang="ts">
    import type * as main from '../../../../bindings/aether/models';
    import {
        getPalette,
        getWallpaperPath,
        getWallpaperBlur,
        getLightMode,
        getAdditionalImages,
        getExtendedColors,
        getNativeColors,
    } from '$lib/stores/theme.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {getNativeAppOverrides} from '$lib/actions/themeActions';
    import Modal from '$lib/components/shared/Modal.svelte';
    import DialogHeader from '$lib/components/shared/DialogHeader.svelte';
    import DialogFooter from '$lib/components/shared/DialogFooter.svelte';
    import {initOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    // The Export theme dialog. The Editor top bar opens it from the
    // More actions menu.
    let {open, onclose}: {open: boolean; onclose: () => void} = $props();

    let exportName = $state('');
    let installToOmarchy = $state(false);
    let exportNameInput = $state<HTMLInputElement | null>(null);

    initOmarchyCapabilities();

    $effect(() => {
        if (open) exportNameInput?.focus();
    });

    async function handleExport() {
        if (!exportName.trim()) return;
        try {
            await initOmarchyCapabilities();
            const {ExportTheme} = await import(
                '../../../../bindings/aether/app'
            );
            const path = await ExportTheme({
                name: exportName.trim(),
                palette: getPalette(),
                wallpaperPath: getWallpaperPath(),
                wallpaperBlur: getWallpaperBlur(),
                lightMode: getLightMode(),
                additionalImages: getAdditionalImages(),
                extendedColors: getExtendedColors(),
                nativeColors: getNativeColors(),
                installToOmarchy,
                appOverrides: getNativeAppOverrides(),
            } as unknown as main.ExportThemeRequest);
            // Path ends with .../omarchy-{slug}-theme — pull the slug so the
            // user can see what name actually went into Omarchy's menu.
            const slug =
                path.match(/omarchy-(.+)-theme$/)?.[1] ?? exportName.trim();
            showToast(
                installToOmarchy
                    ? t('Installed as Omarchy theme: {name}', {name: slug})
                    : t('Exported to {path}', {path})
            );
            onclose();
            exportName = '';
            installToOmarchy = false;
        } catch (e: any) {
            showToast(e?.message || t('Export failed'));
        }
    }
</script>

{#snippet checkbox(label: string, checked: boolean, toggle: () => void)}
    <button
        type="button"
        role="checkbox"
        aria-checked={checked}
        class="text-fg-secondary hover:text-fg-primary flex h-[26px] items-center gap-2 text-start text-[12px] transition-colors"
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
    label={t('Export theme')}
    panelClass="flex w-[460px] max-h-[85vh] flex-col"
>
    <DialogHeader title={t('Export theme')} {onclose} />
    <div
        class="flex min-h-0 flex-col gap-[18px] overflow-y-auto px-5 py-[18px]"
    >
        <label class="flex flex-col gap-1.5">
            <span class="text-fg-secondary text-[12px] font-medium"
                >{t('Theme name')}</span
            >
            <input
                bind:this={exportNameInput}
                type="text"
                class="bg-bg-primary border-border text-fg-primary focus:border-accent h-[34px] border px-2.5 text-[13px] outline-none transition-colors"
                placeholder={t('e.g. Midnight Aurora')}
                bind:value={exportName}
            />
        </label>
        <p class="text-fg-dimmed text-[12px] leading-relaxed">
            {t(
                'Exports a native colors.toml theme. Omarchy generates and reloads application themes when it is applied.'
            )}
        </p>
        {@render checkbox(
            t('Install as Omarchy theme'),
            installToOmarchy,
            () => (installToOmarchy = !installToOmarchy)
        )}
    </div>
    <DialogFooter>
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 px-3.5 text-[12px] transition-colors"
            onclick={() => onclose()}>{t('Cancel')}</button
        >
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover h-8 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
            onclick={handleExport}
            disabled={!exportName.trim()}>{t('Export')}</button
        >
    </DialogFooter>
</Modal>
